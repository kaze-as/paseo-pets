export type PetState = "idle" | "working" | "waiting" | "done" | "failed";

/** 完成／失敗動畫多久後回到閒置。 */
const OUTCOME_TTL_MS = 60_000;

interface AgentInfo {
  running: boolean;
  pending: Set<string>;
  outcome: { state: "done" | "failed"; at: number } | null;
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
    if (!a) this.agents.set(agentId, (a = { running: false, pending: new Set(), outcome: null }));
    return a;
  }

  seen(agentId: string) {
    this.get(agentId);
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
    a.outcome = kind === "canceled" ? null : { state: kind === "completed" ? "done" : "failed", at: Date.now() };
    this.last = a.outcome;
  }

  permissionAsked(agentId: string, requestId: string) {
    this.get(agentId).pending.add(requestId);
  }

  permissionResolved(agentId: string, requestId: string) {
    this.agents.get(agentId)?.pending.delete(requestId);
  }

  /** agent 關掉：不再算工作中，小桌寵還留著。 */
  closed(agentId: string) {
    const a = this.agents.get(agentId);
    if (a) {
      a.running = false;
      a.pending.clear();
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
    if (all.some((a) => a.running)) return "working";
    if (this.last && now - this.last.at < OUTCOME_TTL_MS) return this.last.state;
    return "idle";
  }

  /** agent id → 狀態，給每隻小桌寵。 */
  agentStates(now = Date.now()): Record<string, PetState> {
    const out: Record<string, PetState> = {};
    for (const [id, a] of this.agents) out[id] = this.stateOf(a, now);
    return out;
  }
}
