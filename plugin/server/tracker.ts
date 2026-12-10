export type PetState = "idle" | "working" | "waiting" | "done" | "failed";

/** 完成／失敗多久之後改回閒置。 */
const OUTCOME_TTL_MS = 60_000;

/** 依 agent 事件維護彙整狀態：等待確認 > 工作 > 最近一輪的完成／失敗 > 閒置。 */
export class Tracker {
  private running = new Set<string>();
  private pending = new Map<string, Set<string>>();
  private outcome: { state: "done" | "failed"; at: number } | null = null;

  turnStarted(agentId: string) {
    this.running.add(agentId);
    this.outcome = null;
  }

  turnEnded(agentId: string, kind: "completed" | "failed" | "canceled") {
    this.running.delete(agentId);
    this.pending.delete(agentId);
    this.outcome =
      kind === "canceled" ? null : { state: kind === "completed" ? "done" : "failed", at: Date.now() };
  }

  permissionAsked(agentId: string, requestId: string) {
    let set = this.pending.get(agentId);
    if (!set) this.pending.set(agentId, (set = new Set()));
    set.add(requestId);
  }

  permissionResolved(agentId: string, requestId: string) {
    const set = this.pending.get(agentId);
    set?.delete(requestId);
    if (set?.size === 0) this.pending.delete(agentId);
  }

  removeAgent(agentId: string) {
    this.running.delete(agentId);
    this.pending.delete(agentId);
  }

  state(now = Date.now()): PetState {
    if (this.pending.size > 0) return "waiting";
    if (this.running.size > 0) return "working";
    if (this.outcome && now - this.outcome.at < OUTCOME_TTL_MS) return this.outcome.state;
    return "idle";
  }
}
