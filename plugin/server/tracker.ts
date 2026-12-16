export type PetState = "idle" | "working" | "waiting" | "done" | "failed";

/** 完成／失敗動畫多久後回到閒置。 */
const OUTCOME_TTL_MS = 60_000;

interface AgentInfo {
  running: boolean;
  pending: Set<string>;
  outcome: { state: "done" | "failed"; at: number } | null;
  children: Map<string, { state: "working" | "done" | "failed"; at: number }>;
}

/**
 * 記錄每個 agent 的狀態，歸檔才移除（每個 agent 對應一隻小桌寵）。
 * 彙整狀態給主桌寵：等待確認 > 工作中 > 最近一輪的完成／失敗 > 閒置。
 */
export class Tracker {
  private agents = new Map<string, AgentInfo>();
  private last: { state: "done" | "failed"; at: number } | null = null;

  private get(agentId: string) {
    let a = this.agents.get(agentId);
    if (!a) this.agents.set(agentId, (a = { running: false, pending: new Set(), outcome: null, children: new Map() }));
    return a;
  }

  seen(agentId: string) {
    this.get(agentId);
  }

  // Provider 子代理只有自己的狀態事件，不會觸發獨立的 agent.turn hook。
  subagent(parentId: string, id: string, status: "running" | "completed" | "failed" | "canceled") {
    const children = this.agents.get(parentId)?.children;
    if (!children) return false;
    if (status === "canceled") return children.delete(id);
    const prev = children.get(id);
    const state = status === "running" ? "working" : status === "completed" ? "done" : "failed";
    if (prev?.state === state || (!prev && state !== "working")) return false;
    children.set(id, { state, at: Date.now() });
    return true;
  }

  turnStarted(agentId: string) {
    const a = this.get(agentId);
    a.running = true;
    a.outcome = null;
    this.last = null;
  }

  turnEnded(agentId: string, kind: "completed" | "failed" | "canceled") {
    const a = this.get(agentId);
    a.running = false;
    a.pending.clear();
    if (kind === "canceled") a.children.clear();
    a.outcome = kind === "canceled" ? null : { state: kind === "completed" ? "done" : "failed", at: Date.now() };
    this.last = a.outcome;
  }

  permissionAsked(agentId: string, requestId: string) {
    this.get(agentId).pending.add(requestId);
  }

  permissionResolved(agentId: string, requestId: string) {
    this.agents.get(agentId)?.pending.delete(requestId);
  }

  /** 關掉對話時也清掉子代理。 */
  closed(agentId: string) {
    const a = this.agents.get(agentId);
    if (a) {
      a.running = false;
      a.pending.clear();
      a.children.clear();
    }
  }

  removeAgent(agentId: string) {
    this.agents.delete(agentId);
  }

  private stateOf(a: AgentInfo, now: number): PetState {
    if (a.pending.size > 0) return "waiting";
    if (a.running) return "working";
    if (a.outcome && now - a.outcome.at < OUTCOME_TTL_MS) return a.outcome.state;
    return "idle";
  }

  state(now = Date.now()): PetState {
    const all = [...this.agents.values()];
    if (all.some((a) => a.pending.size > 0)) return "waiting";
    if (all.some((a) => a.running || [...a.children.values()].some(c => c.state === "working"))) return "working";
    if (this.last && now - this.last.at < OUTCOME_TTL_MS) return this.last.state;
    return "idle";
  }

  /** agent id → 狀態，給每隻小桌寵。 */
  agentStates(now = Date.now()): Record<string, PetState> {
    const out: Record<string, PetState> = {};
    for (const [id, a] of this.agents) {
      let delegated = false;
      for (const [childId, child] of a.children) {
        if (child.state === "working") delegated = true;
        else if (now - child.at >= OUTCOME_TTL_MS) {
          a.children.delete(childId);
          continue;
        }
        out[`sub:${id}:${childId}`] = child.state;
      }
      // 分工時只顯示子代理，主對話需要確認時仍保留提醒。
      out[id] = delegated && !a.pending.size ? "idle" : this.stateOf(a, now);
    }
    return out;
  }
}
