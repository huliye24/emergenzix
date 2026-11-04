export type PrototypeVerdict = "存活" | "观察" | "淘汰" | "上限";

export type PrototypeStrategy = {
  strategyId: string;
  version: string;
  lineage: string;
  fitness: number;
  stage: string;
  verdict: PrototypeVerdict;
  marginalGain: string;
  fingerprint: string;
  generationDepth: number;
};

export const EVOLUTION_PROTOTYPE = {
  source: "UI_SAMPLE" as const,
  connected: false,
  generation: "G-142",
  metrics: [
    { label: "活跃种群", value: "1,284" },
    { label: "今日新生", value: "3,760" },
    { label: "初筛通过率", value: "7.4%" },
    { label: "已达参数上限", value: "12" },
  ],
  funnel: [
    { label: "生成", value: "3,760", note: "今日新生" },
    { label: "仿真回放", value: "1,284", note: "存活 34%" },
    { label: "初筛闸门", value: "95", note: "通过 7.4%" },
    { label: "高级训练", value: "34", note: "参数搜索中" },
    { label: "触顶判定", value: "12", note: "仅为研究候选" },
  ],
  strategies: [
    { strategyId: "S-4471", version: "v3", lineage: "B-0912 × C-2231 杂交", fitness: 0.82, stage: "触顶判定", verdict: "上限", marginalGain: "+0.3%/轮", fingerprint: "7f3ac9e2", generationDepth: 4 },
    { strategyId: "S-4468", version: "v2", lineage: "生成器新生 #2291", fitness: 0.74, stage: "高级训练", verdict: "存活", marginalGain: "+2.1%/轮", fingerprint: "26b815ad", generationDepth: 2 },
    { strategyId: "S-4465", version: "v1", lineage: "B-0788 点位变异", fitness: 0.71, stage: "高级训练", verdict: "存活", marginalGain: "+1.4%/轮", fingerprint: "9685e124", generationDepth: 3 },
    { strategyId: "S-4460", version: "v1", lineage: "生成器新生 #2264", fitness: 0.69, stage: "初筛闸门", verdict: "观察", marginalGain: "—", fingerprint: "eb3c0f79", generationDepth: 1 },
    { strategyId: "S-4452", version: "v4", lineage: "S-4401 子代 · 第 4 代", fitness: 0.51, stage: "仿真回放", verdict: "淘汰", marginalGain: "−0.4%/轮", fingerprint: "c41c700e", generationDepth: 4 },
    { strategyId: "S-4447", version: "v2", lineage: "外部导入 · 手工编写", fitness: 0.44, stage: "初筛闸门", verdict: "淘汰", marginalGain: "—", fingerprint: "71d2af30", generationDepth: 0 },
  ] satisfies PrototypeStrategy[],
  eliminationReasons: [
    { label: "样本外衰减", value: 38 },
    { label: "成本吞噬", value: 24 },
    { label: "无边际增益", value: 19 },
    { label: "逻辑不可解释", value: 11 },
    { label: "数据不足", value: 8 },
  ],
  run: {
    runId: "RUN-600X-20261104",
    symbol: "BTCUSDT",
    timeframe: "4h",
    period: "2023-01 → 2024-06",
    bars: 12_480,
    replays: 600,
    trades: 217,
  },
  gates: [
    { label: "数据覆盖与质量", detail: "98.7% · 缺口已标注", passed: true },
    { label: "样本外隔离与泄露检查", detail: "train / valid / test 三段隔离", passed: true },
    { label: "成本敏感度 2× 费率", detail: "仍为正 · +6.1%", passed: true },
    { label: "样本外衰减 < 40%", detail: "实际 51% · Sharpe 1.84 → 0.91", passed: false },
    { label: "失效场景可解释", detail: "5 个注入冲击中 3 个无解释", passed: false },
  ],
  automaticPromotion: false,
  orderPermission: false,
} as const;
