export const EVOLUTION_BUDGETS = [60, 90, 120] as const;

export type EvolutionBudget = (typeof EVOLUTION_BUDGETS)[number];

export type EvolutionStage = {
  id: "GENERATE" | "TRAIN" | "EVALUATE" | "REGISTER" | "REPORT";
  label: string;
  runner: string;
  status: "READY" | "WAITING_FOR_EXECUTOR";
  description: string;
};

export type EvolutionPlan = {
  protocol: "eami-local-evolution-workbench/v1";
  session_id: string;
  budget_minutes: EvolutionBudget;
  random_seed: number;
  execution_target: "GPU_CLOUD";
  gpu_node: "moodify-gpu";
  initial_cash_usdt: 10_000;
  model_tracks: readonly ["QLIB_SEQUENCE", "FINRL_CONTINUOUS_ACTION"];
  arena: "SIX_STATE_STANDARD_ARENA";
  stages: EvolutionStage[];
  automatic_promotion: false;
  paper_order_permission: false;
  testnet_order_permission: false;
  live_order_permission: false;
};

export function buildEvolutionPlan(
  budgetMinutes: number,
  randomSeed: number,
): EvolutionPlan {
  if (!EVOLUTION_BUDGETS.includes(budgetMinutes as EvolutionBudget)) {
    throw new Error("演化预算只能是 60、90 或 120 分钟");
  }
  if (!Number.isSafeInteger(randomSeed) || randomSeed < 1) {
    throw new Error("随机种子必须是正整数");
  }

  return {
    protocol: "eami-local-evolution-workbench/v1",
    session_id: `daily-evolution-${randomSeed}-${budgetMinutes}m`,
    budget_minutes: budgetMinutes as EvolutionBudget,
    random_seed: randomSeed,
    execution_target: "GPU_CLOUD",
    gpu_node: "moodify-gpu",
    initial_cash_usdt: 10_000,
    model_tracks: ["QLIB_SEQUENCE", "FINRL_CONTINUOUS_ACTION"],
    arena: "SIX_STATE_STANDARD_ARENA",
    stages: [
      {
        id: "GENERATE",
        label: "生成候选策略",
        runner: "EAMI Daily Evolution Loop",
        status: "READY",
        description: "从种群选择父系，进行参数变异、组件杂交、缺陷修复和随机探索。",
      },
      {
        id: "TRAIN",
        label: "GPU 训练与仿真",
        runner: "Qlib / FinRL on moodify-gpu",
        status: "WAITING_FOR_EXECUTOR",
        description: "新候选必须由固定数据资产、特征契约和随机种子驱动，不能在浏览器内训练。",
      },
      {
        id: "EVALUATE",
        label: "分层评估",
        runner: "6状态标准考场 + 历史 PAPER 回放",
        status: "WAITING_FOR_EXECUTOR",
        description: "比较收益、回撤、换手、尾部风险、适用状态和失败方式。",
      },
      {
        id: "REGISTER",
        label: "登记与淘汰",
        runner: "Immutable Research Memory",
        status: "WAITING_FOR_EXECUTOR",
        description: "成功、失败和未完成实验都写入账本；任何策略都不得自动晋级。",
      },
      {
        id: "REPORT",
        label: "生成研究报告",
        runner: "Markdown + Telegram Outbox",
        status: "WAITING_FOR_EXECUTOR",
        description: "输出简洁摘要、检查点和下一次可恢复位置，然后自动退出。",
      },
    ],
    automatic_promotion: false,
    paper_order_permission: false,
    testnet_order_permission: false,
    live_order_permission: false,
  };
}
