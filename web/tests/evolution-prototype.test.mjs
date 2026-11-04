import assert from "node:assert/strict";
import test from "node:test";

const { EVOLUTION_PROTOTYPE } = await import("../src/lib/evolutionPrototype.ts");

test("prototype labels sample data and separates strategy identity from run evidence", () => {
  assert.equal(EVOLUTION_PROTOTYPE.source, "UI_SAMPLE");
  assert.equal(EVOLUTION_PROTOTYPE.connected, false);
  assert.ok(EVOLUTION_PROTOTYPE.strategies[0].strategyId);
  assert.ok(EVOLUTION_PROTOTYPE.strategies[0].fingerprint);
  assert.ok(EVOLUTION_PROTOTYPE.run.runId);
  assert.equal("runId" in EVOLUTION_PROTOTYPE.strategies[0], false);
});

test("prototype keeps safety decisions manual and execution disabled", () => {
  assert.equal(EVOLUTION_PROTOTYPE.gates.length, 5);
  assert.equal(EVOLUTION_PROTOTYPE.automaticPromotion, false);
  assert.equal(EVOLUTION_PROTOTYPE.orderPermission, false);
  assert.equal(EVOLUTION_PROTOTYPE.eliminationReasons.reduce((sum, item) => sum + item.value, 0), 100);
});
