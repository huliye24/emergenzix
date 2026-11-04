import assert from "node:assert/strict";
import test from "node:test";

const { buildEvolutionPlan } = await import("../src/lib/evolutionWorkflow.ts");

test("evolution plan fixes GPU research boundaries and five stages", () => {
  const plan = buildEvolutionPlan(90, 20261104);
  assert.equal(plan.execution_target, "GPU_CLOUD");
  assert.equal(plan.gpu_node, "moodify-gpu");
  assert.equal(plan.initial_cash_usdt, 10_000);
  assert.deepEqual(plan.stages.map((stage) => stage.id), [
    "GENERATE", "TRAIN", "EVALUATE", "REGISTER", "REPORT",
  ]);
  assert.equal(plan.automatic_promotion, false);
  assert.equal(plan.paper_order_permission, false);
  assert.equal(plan.testnet_order_permission, false);
  assert.equal(plan.live_order_permission, false);
});
test("evolution plan rejects unsafe or ambiguous inputs", () => {
  assert.throws(() => buildEvolutionPlan(45, 20261104), /60、90 或 120/);
  assert.throws(() => buildEvolutionPlan(90, 0), /正整数/);
  assert.throws(() => buildEvolutionPlan(90, 1.5), /正整数/);
});

