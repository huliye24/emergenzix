"use client";

import { useEffect, useMemo, useState } from "react";
import Link from "next/link";

import {
  buildEvolutionPlan,
  EVOLUTION_BUDGETS,
  type EvolutionBudget,
  type EvolutionPlan,
} from "../../lib/evolutionWorkflow";

const STORAGE_KEY = "emergenzix:evolution-plan:v1";

function defaultSeed(): number {
  const now = new Date();
  return Number(
    `${now.getUTCFullYear()}${String(now.getUTCMonth() + 1).padStart(2, "0")}${String(now.getUTCDate()).padStart(2, "0")}`,
  );
}
export default function EvolutionWorkbenchPage() {
  const [budget, setBudget] = useState<EvolutionBudget>(90);
  const [seed, setSeed] = useState(defaultSeed);
  const [savedPlan, setSavedPlan] = useState<EvolutionPlan | null>(null);
  const [message, setMessage] = useState("尚未创建今日计划");

  useEffect(() => {
    const stored = window.localStorage.getItem(STORAGE_KEY);
    if (!stored) return;
    try {
      const parsed = JSON.parse(stored) as EvolutionPlan;
      const verified = buildEvolutionPlan(parsed.budget_minutes, parsed.random_seed);
      setBudget(verified.budget_minutes);
      setSeed(verified.random_seed);
      setSavedPlan(verified);
      setMessage("已恢复本地计划；云端任务尚未启动");
    } catch {
      window.localStorage.removeItem(STORAGE_KEY);
    }
  }, []);

  const preview = useMemo(() => {
    try {
      return buildEvolutionPlan(budget, seed);
    } catch {
      return null;
    }
  }, [budget, seed]);

  function savePlan() {
    if (!preview) {
      setMessage("随机种子必须是正整数");
      return;
    }
    window.localStorage.setItem(STORAGE_KEY, JSON.stringify(preview));
    setSavedPlan(preview);
    setMessage("今日计划已保存在本机；等待接入 GPU 执行器");
  }

  function exportPlan() {
    if (!preview) return;
    const blob = new Blob([`${JSON.stringify(preview, null, 2)}\n`], {
      type: "application/json",
    });
    const link = document.createElement("a");
    link.href = URL.createObjectURL(blob);
    link.download = `${preview.session_id}.json`;
    link.click();
    URL.revokeObjectURL(link.href);
  }

  const plan = preview ?? savedPlan;

  return (
    <main className="evolution-shell">
      <header className="evolution-topbar">
        <Link className="evolution-brand" href="/">
          <span>E</span>
          <strong>emergenzix</strong>
          <small>STRATEGY FACTORY</small>
        </Link>
        <div className="evolution-runtime">
          <i />
          <span><strong>LOCAL CONTROL</strong><small>GPU CLOUD TARGET</small></span>
        </div>
      </header>

      <section className="evolution-hero">
        <div>
          <span className="evolution-kicker">EAMI DAILY EVOLUTION LOOP · V1</span>
          <h1>把策略研究变成<br /><em>每天同一条流程。</em></h1>
          <p>本地网页只负责计划、授权和查看证据。候选策略的模型训练与仿真必须在 GPU 云服务器执行，浏览器不保存 SSH 密钥、API Token 或交易凭据。</p>
        </div>
        <aside className="evolution-boundary">
          <span>执行边界</span>
          <strong>研究 / PAPER</strong>
          <ul>
            <li>初始资金 10,000 USDT</li>
            <li>禁止自动晋级</li>
            <li>禁止 TESTNET / LIVE 订单</li>
          </ul>
        </aside>
      </section>

      <section className="evolution-grid">
        <article className="evolution-control-card">
          <header><span>01 / TODAY</span><h2>今日演化任务</h2></header>
          <div className="evolution-form-grid">
            <label>
              计算预算
              <select value={budget} onChange={(event) => setBudget(Number(event.target.value) as EvolutionBudget)}>
                {EVOLUTION_BUDGETS.map((minutes) => <option key={minutes} value={minutes}>{minutes} 分钟</option>)}
              </select>
            </label>
            <label>
              随机种子
              <input type="number" min="1" step="1" value={seed} onChange={(event) => setSeed(Number(event.target.value))} />
            </label>
            <div><span>执行节点</span><strong>moodify-gpu · A10G</strong></div>
            <div><span>训练路线</span><strong>Qlib + FinRL</strong></div>
          </div>
          <div className="evolution-actions">
            <button type="button" className="button button-primary" onClick={savePlan}>保存今日流程</button>
            <button type="button" className="button button-quiet" onClick={exportPlan} disabled={!preview}>导出任务 JSON</button>
            <button type="button" className="button evolution-run-disabled" disabled title="下一微任务接入受限任务队列与 GPU worker">GPU 执行器待接入</button>
          </div>
          <div className="evolution-message" aria-live="polite"><i />{message}</div>
          {plan ? <code className="evolution-session-id">{plan.session_id}</code> : null}
        </article>

        <aside className="evolution-contract-card">
          <header><span>02 / CONTRACT</span><h2>固定实验合同</h2></header>
          <dl>
            <div><dt>市场</dt><dd>加密货币 · PAPER</dd></div>
            <div><dt>考场</dt><dd>6状态标准考场</dd></div>
            <div><dt>模型</dt><dd>市场状态 / 策略 / 风险</dd></div>
            <div><dt>遗产</dt><dd>策略、失败、报告、检查点</dd></div>
          </dl>
          <p>不以一次实验结束为终点，而以留下可验证证据和下一代候选策略为终点。</p>
        </aside>
      </section>

      <section className="evolution-pipeline" aria-labelledby="pipeline-title">
        <header><span>03 / PIPELINE</span><h2 id="pipeline-title">固定五阶段</h2><small>每一阶段都必须留下不可变记录</small></header>
        <ol>
          {(plan?.stages ?? buildEvolutionPlan(90, defaultSeed()).stages).map((stage, index) => (
            <li key={stage.id}>
              <span className="evolution-step-number">{String(index + 1).padStart(2, "0")}</span>
              <div><strong>{stage.label}</strong><small>{stage.runner}</small><p>{stage.description}</p></div>
              <span className={stage.status === "READY" ? "evolution-status is-ready" : "evolution-status"}>
                {stage.status === "READY" ? "READY" : "WAITING"}
              </span>
            </li>
          ))}
        </ol>
      </section>

      <footer className="evolution-footer">
        <span>LOCAL UI · NO CLOUD CREDENTIALS IN BROWSER</span>
        <span>自动晋级：关闭 · 订单权限：关闭</span>
      </footer>
    </main>
  );
}

