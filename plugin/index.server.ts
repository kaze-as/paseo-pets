import type { PluginServerContext } from "@getpaseo/plugin/server";
import { petExe, startPet } from "./server/launch";
import { Tracker } from "./server/tracker";
import { launchRpc } from "./shared/launch";
import { type Paseo, type PetUsage, toPetUsage } from "./server/usage";

/** 桌寵的本機位址，可用環境變數 PETS_URL 覆寫。 */
const PET_URL = process.env.PETS_URL ?? "http://127.0.0.1:47321";
/** 定期重送，讓桌寵重開後能同步，也讓桌寵知道插件還活著。 */
const RESEND_MS = 30_000;
/** 額度多久向 Paseo 重新讀一次；一輪結束後最快 30 秒就會再讀。 */
const USAGE_MS = 5 * 60_000;
const USAGE_AFTER_TURN_MS = 30_000;

export default function contribute(server: PluginServerContext) {
  const tracker = new Tracker();
  let timer: ReturnType<typeof setTimeout> | undefined;
  let stopped = false;
  // 插件只能在 hook 裡拿到 Paseo API，第一次有 agent 活動後才讀得到額度。
  let paseo: Paseo | undefined;
  let usage: PetUsage[] | undefined;
  let usageAt = 0;

  // 在背景讀額度，讀到就再送一次，不拖慢狀態更新。
  const refreshUsage = async () => {
    if (!paseo || Date.now() - usageAt < USAGE_MS) return;
    usageAt = Date.now();
    try {
      usage = toPetUsage(await paseo.providers.listUsage());
      send();
    } catch {
      // 讀不到就沿用上次的資料。
    }
  };

  // 把目前狀態送給桌寵；桌寵沒開時回 false，不影響 agent。
  const push = async () => {
    try {
      const res = await fetch(`${PET_URL}/state`, {
        method: "POST",
        headers: { "content-type": "application/json" },
        body: JSON.stringify({ state: tracker.state(), usage, agents: tracker.agentStates() }),
        signal: AbortSignal.timeout(2_000),
      });
      return res.ok;
    } catch {
      return false;
    }
  };

  const post = async () => {
    clearTimeout(timer);
    if (stopped) return;
    void refreshUsage();
    await push();
    if (!stopped) timer = setTimeout(send, RESEND_MS);
  };

  // 依序送出，避免較舊的狀態晚到。
  let queue = Promise.resolve();
  function send() {
    queue = queue.then(post);
  }

  let children: ReturnType<Paseo["observeEvents"]> | undefined;
  function connect(api: Paseo) {
    paseo ??= api;
    if (children || stopped) return;
    const stream = api.observeEvents(["agent.provider_subagents.update"]);
    children = stream;
    stream.subscribe({
      snapshot() {},
      update(message) {
        if (stopped || message.type !== "agent.provider_subagents.update") return;
        const event = message.payload;
        if (event.kind === "upsert") {
          const { parentAgentId, id, status } = event.subagent;
          if (tracker.subagent(parentAgentId, id, status)) send();
        } else if (event.kind === "remove") {
          if (tracker.subagent(event.parentAgentId, event.subagentId, "canceled")) send();
        }
      },
    });
    void stream.ready.catch((error) => {
      console.error("無法訂閱子代理狀態", error);
      if (children === stream) children = undefined;
      void stream.release().catch(() => {});
    });
  }

  const offs = [
    server.addHook("agent.turn.before", async ({ agent }, ctx) => {
      connect(ctx.paseo);
      if (agent.background) return;
      tracker.turnStarted(agent.id);
      send();
    }),
    server.addHook("agent.turn.after", async ({ agent, outcome }, ctx) => {
      connect(ctx.paseo);
      if (Date.now() - usageAt > USAGE_AFTER_TURN_MS) usageAt = 0;
      if (agent.background) return;
      tracker.turnEnded(agent.id, outcome.kind);
      send();
    }),
    server.addHook("agent.permission.before", async ({ agent, request }, ctx) => {
      if (agent.background) return;
      connect(ctx.paseo);
      tracker.permissionAsked(agent.id, request.id);
      send();
    }),
    server.addHook("agent.permission.after", async ({ agent, requestId }) => {
      tracker.permissionResolved(agent.id, requestId);
      send();
    }),
    server.addHook("agent.create.after", async ({ agent }, ctx) => {
      connect(ctx.paseo);
      if (agent.background) return;
      tracker.seen(agent.id);
      send();
    }),
    server.addHook("agent.close.after", async ({ agent }) => {
      tracker.closed(agent.id);
      send();
    }),
    server.addHook("agent.archive.after", async ({ agent }) => {
      tracker.removeAgent(agent.id);
      send();
    }),
  ];

  // Paseo 裡按「啟動桌寵」：已經開著就不重開；剛開的等它開始監聽後立刻補送目前狀態。
  server.handle(launchRpc, async (_input, ctx) => {
    connect(ctx.paseo);
    const path = petExe();
    if (await push()) return { status: "running" as const, path };
    if (!startPet(path)) {
      console.error(`找不到 pets.exe：${path}（可用環境變數 PETS_EXE 指定）`);
      return { status: "missing" as const, path };
    }
    void (async () => {
      for (let i = 0; i < 20 && !stopped; i++) {
        await new Promise((r) => setTimeout(r, 500));
        if (await push()) return;
      }
    })();
    return { status: "started" as const, path };
  });

  send();

  return async () => {
    stopped = true;
    clearTimeout(timer);
    for (const off of offs) off();
    await children?.release();
  };
}
