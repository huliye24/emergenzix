"use client";

import Link from "next/link";
import { useState } from "react";

import { EVOLUTION_PROTOTYPE, type PrototypeStrategy } from "../../lib/evolutionPrototype";

type Screen = "overview" | "archive";
const NAV_ITEMS: { id: Screen | "training" | "evidence" | "config" | "compute" | "audit"; label: string }[] = [
  { id: "overview", label: "种群总览" }, { id: "archive", label: "策略档案" },
  { id: "training", label: "训练控制台" }, { id: "evidence", label: "证据库" },
  { id: "config", label: "进化配置" }, { id: "compute", label: "算力编排" },
  { id: "audit", label: "审计日志" },
];
const CANDLES = [
  [42,48,39,52],[48,45,43,51],[45,54,44,56],[54,58,51,61],[58,55,52,62],
  [55,63,54,66],[63,69,61,72],[69,66,64,73],[66,76,65,79],[76,82,72,85],
  [82,78,75,87],[78,86,76,89],[86,92,83,95],[92,88,84,96],[88,95,87,99],
  [95,91,89,101],[91,98,90,102],[98,94,91,103],[94,101,93,105],[101,99,95,106],
] as const;

function StrategyChart() {
  const mapY = (value: number) => 210 - ((value - 35) / 75) * 190;
  const equity = "22,282 55,276 88,268 121,260 154,252 187,247 220,239 253,231 286,224 319,217 352,211 385,204 418,198 451,194 484,188 517,184 550,186 583,181 616,183";
  return <svg className="breed-chart" viewBox="0 0 680 320" role="img" aria-label="界面样例：仿真K线与成本后权益曲线">
    {[0,1,2,3].map((line) => <line key={line} x1="18" y1={28 + line * 58} x2="658" y2={28 + line * 58} className="breed-chart-grid" />)}
    {CANDLES.map(([open,close,low,high], index) => { const x=28+index*31; const rising=close>=open; const top=Math.min(mapY(open),mapY(close)); return <g key={x} className={rising?"is-rise":"is-fall"}><line x1={x} y1={mapY(high)} x2={x} y2={mapY(low)} /><rect x={x-5} y={top} width="10" height={Math.max(3,Math.abs(mapY(close)-mapY(open)))} /></g>; })}
    {[3,7,12,16].map((index) => { const x=28+index*31; const y=mapY(CANDLES[index][2])+13; return <polygon key={index} points={`${x-5},${y+7} ${x+5},${y+7} ${x},${y}`} className="breed-entry" />; })}
    <line x1="18" y1="247" x2="658" y2="247" className="breed-chart-grid" /><polyline points={equity} className="breed-equity" />
    <text x="18" y="313">2023-01</text><text x="596" y="313">2024-06</text>
  </svg>;
}

function PopulationOverview({ onOpen }: { onOpen: (strategy: PrototypeStrategy) => void }) {
  return <>
    <div className="breed-sample-banner"><strong>界面样例</strong><span>当前数字只用于确认信息结构，尚未连接研究账本。</span></div>
    <section className="breed-metrics">{EVOLUTION_PROTOTYPE.metrics.map((metric) => <article key={metric.label}><span>{metric.label}</span><strong>{metric.value}</strong></article>)}</section>
    <section className="breed-funnel" aria-label="策略进化漏斗">{EVOLUTION_PROTOTYPE.funnel.map((stage,index) => <div className="breed-funnel-step" key={stage.label}><article className={index===4?"is-terminal":""}><span>{stage.label}</span><strong>{stage.value}</strong><small>{stage.note}</small></article>{index<4?<b>›</b>:null}</div>)}</section>
    <section className="breed-ledger"><header><div><span>POPULATION LEDGER</span><h2>活跃种群账本</h2></div><small>按适应度排序 · 点击策略查看判决书</small></header><div className="breed-table-wrap"><table><thead><tr><th>策略 / 版本</th><th>血统</th><th>适应度</th><th>阶段</th><th>判定</th><th>边际增益</th></tr></thead><tbody>{EVOLUTION_PROTOTYPE.strategies.map((strategy) => <tr key={strategy.strategyId} onClick={()=>onOpen(strategy)} tabIndex={0} onKeyDown={(event)=>event.key==="Enter"&&onOpen(strategy)}><td><strong>{strategy.strategyId}</strong> <small>{strategy.version}</small></td><td>{strategy.lineage}</td><td><strong>{strategy.fitness.toFixed(2)}</strong></td><td>{strategy.stage}</td><td><span className={`breed-verdict is-${strategy.verdict}`}>{strategy.verdict}</span></td><td>{strategy.marginalGain}</td></tr>)}</tbody></table></div></section>
    <section className="breed-deaths"><header><div><span>ELIMINATION ATTRIBUTION</span><h2>淘汰原因不是日志，是下一代输入</h2></div><small>样例归因 · 后端需改为结构化 reason_code</small></header><div>{EVOLUTION_PROTOTYPE.eliminationReasons.map((reason)=><article key={reason.label}><p><span>{reason.label}</span><strong>{reason.value}%</strong></p><div><i style={{width:`${reason.value}%`}} /></div></article>)}</div></section>
  </>;
}

function StrategyArchive({ strategy, onBack }: { strategy: PrototypeStrategy; onBack: () => void }) {
  const passed=EVOLUTION_PROTOTYPE.gates.filter((gate)=>gate.passed).length;
  return <><div className="breed-archive-head"><button type="button" onClick={onBack}>种群总览 /</button><strong>{strategy.strategyId} · {strategy.version}</strong><span className="breed-stage-pill">{strategy.stage}</span><small>指纹 {strategy.fingerprint} · 血统深度 {strategy.generationDepth}</small></div><div className="breed-sample-banner"><strong>界面样例</strong><span>Strategy 身份与 Run 证据分开展示；裁决按钮均未连接后端。</span></div>
    <section className="breed-archive-grid"><article className="breed-run-panel"><header><div><span>{EVOLUTION_PROTOTYPE.run.symbol} · {EVOLUTION_PROTOTYPE.run.timeframe}</span><strong>仿真区间 {EVOLUTION_PROTOTYPE.run.period} · {EVOLUTION_PROTOTYPE.run.bars.toLocaleString()} 根</strong></div><small>{EVOLUTION_PROTOTYPE.run.replays}× 回放</small></header><StrategyChart /><div className="breed-chart-legend"><span><i className="is-rise" />上涨</span><span><i className="is-fall" />下跌</span><span><i className="is-entry" />开仓点</span><span>权益曲线 · 成本后净值</span></div><nav className="breed-run-tabs"><button className="is-active">仿真回放</button><button>参数热力图</button><button>交易明细 {EVOLUTION_PROTOTYPE.run.trades} 笔</button><button>血统树</button><button>原始日志</button></nav><div className="breed-run-identity"><span>Run ID</span><code>{EVOLUTION_PROTOTYPE.run.runId}</code><span>Strategy</span><code>{strategy.strategyId}@{strategy.version}</code></div></article>
    <aside className="breed-gates"><header><span>EVIDENCE GATES</span><h2>证据闸门</h2><p>缺一项即不可晋级 · 不可删改</p></header><div className="breed-gate-list">{EVOLUTION_PROTOTYPE.gates.map((gate)=><article key={gate.label} className={gate.passed?"is-pass":"is-fail"}><i/><div><strong>{gate.label}</strong><small>{gate.detail}</small></div><b>{gate.passed?"通过":"未过"}</b></article>)}</div><div className="breed-gate-result"><span>综合判定</span><strong>{passed} / {EVOLUTION_PROTOTYPE.gates.length} · 需人工裁决</strong></div><div className="breed-judge-actions"><button disabled>送入高级训练</button><button disabled>淘汰归档</button></div><p className="breed-hard-rule">接入后端后仍要求人工操作。触顶 ≠ 可上线。</p></aside></section></>;
}

export default function EvolutionWorkbenchPage() {
  const [screen,setScreen]=useState<Screen>("overview"); const [selected,setSelected]=useState<PrototypeStrategy>(EVOLUTION_PROTOTYPE.strategies[0]); const [notice,setNotice]=useState("");
  function navigate(id:(typeof NAV_ITEMS)[number]["id"]){if(id==="overview"||id==="archive"){setScreen(id);setNotice("");return;}setNotice(`${NAV_ITEMS.find((item)=>item.id===id)?.label}将在后续 UI 微任务中完成。`);}
  function openStrategy(strategy:PrototypeStrategy){setSelected(strategy);setScreen("archive");window.scrollTo({top:0,behavior:"smooth"});}
  return <main className="breed-shell"><header className="breed-topbar"><Link href="/"><strong>Emergenzix</strong><span>进化工作台 · 世代 {EVOLUTION_PROTOTYPE.generation}</span></Link><div><b>界面样例 · 后端未连接</b><span>GPU —</span><span>CPU —</span><span>队列 —</span></div></header><div className="breed-layout"><aside className="breed-sidebar"><nav>{NAV_ITEMS.map((item)=><button type="button" key={item.id} className={screen===item.id?"is-active":""} onClick={()=>navigate(item.id)}>{item.label}{!["overview","archive"].includes(item.id)?<small>后续</small>:null}</button>)}</nav><div><strong>研究 / PAPER</strong><span>自动晋级关闭</span><span>订单权限关闭</span></div></aside><section className="breed-content">{notice?<div className="breed-notice">{notice}</div>:null}{screen==="overview"?<PopulationOverview onOpen={openStrategy}/>:<StrategyArchive strategy={selected} onBack={()=>setScreen("overview")}/>}</section></div></main>;
}
