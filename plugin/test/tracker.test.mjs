import assert from "node:assert/strict";
import test from "node:test";
import { Tracker } from "../server/tracker.ts";

test("three running subagents replace the parent and finish independently", () => {
  const tracker = new Tracker();
  tracker.turnStarted("parent");
  for (const id of ["a", "b", "c"]) tracker.subagent("parent", id, "running");
  assert.equal(tracker.subagent("parent", "a", "running"), false);
  assert.deepEqual(tracker.agentStates(), {
    parent: "idle", "sub:parent:a": "working", "sub:parent:b": "working", "sub:parent:c": "working",
  });
  tracker.permissionAsked("parent", "confirm");
  assert.equal(tracker.agentStates().parent, "waiting");
  tracker.permissionResolved("parent", "confirm");
  tracker.subagent("parent", "a", "completed");
  tracker.subagent("parent", "b", "failed");
  assert.equal(tracker.agentStates().parent, "idle");
  tracker.subagent("parent", "c", "canceled");
  assert.deepEqual(tracker.agentStates(), {
    parent: "working", "sub:parent:a": "done", "sub:parent:b": "failed",
  });
  assert.deepEqual(tracker.agentStates(Date.now() + 60_000), { parent: "working" });
});

test("only tracked parents contribute, including children that outlive a turn", () => {
  const tracker = new Tracker();
  assert.equal(tracker.subagent("background", "id", "running"), false);
  for (const parent of ["p", "q"]) {
    tracker.turnStarted(parent);
    tracker.subagent(parent, "same", "running");
  }
  tracker.turnEnded("p", "completed");
  tracker.removeAgent("q");
  assert.equal(tracker.state(), "working");
  assert.deepEqual(tracker.agentStates(), { p: "idle", "sub:p:same": "working" });
  tracker.closed("p");
  assert.equal(tracker.agentStates()["sub:p:same"], undefined);
  tracker.turnStarted("p");
  tracker.subagent("p", "same", "running");
  tracker.turnEnded("p", "canceled");
  assert.deepEqual(tracker.agentStates(), { p: "idle" });
});
