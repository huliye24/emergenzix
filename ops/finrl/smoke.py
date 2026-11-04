"""Offline FinRL environment and CUDA PPO smoke test."""

from __future__ import annotations

import argparse
import json
import sys
import types

import numpy as np
import pandas as pd
import torch
from stable_baselines3 import A2C, PPO, SAC, TD3

# FinRL's top-level package eagerly imports broker adapters.  Register the
# source directory as a namespace package so this offline validation imports
# only the environment module and never requires or initializes a broker SDK.
finrl_package = types.ModuleType("finrl")
finrl_package.__path__ = ["/opt/finrl/finrl"]
sys.modules["finrl"] = finrl_package

from finrl.meta.env_stock_trading.env_stocktrading import StockTradingEnv  # noqa: E402


def _environment() -> StockTradingEnv:
    steps = 192
    close = 100.0 + np.sin(np.arange(steps) / 8.0) * 2.0 + np.arange(steps) * 0.03
    frame = pd.DataFrame(
        {
            "date": pd.date_range("2026-01-01", periods=steps, freq="15min", tz="UTC"),
            "tic": "SYNTHETIC",
            "close": close,
            "momentum": pd.Series(close).pct_change().fillna(0.0),
        },
        index=np.arange(steps),
    )
    return StockTradingEnv(
        df=frame,
        stock_dim=1,
        hmax=100,
        initial_amount=10_000,
        num_stock_shares=[0],
        buy_cost_pct=[0.001],
        sell_cost_pct=[0.001],
        reward_scaling=1e-4,
        state_space=4,
        action_space=1,
        tech_indicator_list=["momentum"],
        print_verbosity=10_000,
    )


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--mode", choices=("info", "train"), default="info")
    parser.add_argument("--timesteps", type=int, default=256)
    parser.add_argument("--seed", type=int, default=20261104)
    args = parser.parse_args()
    np.random.seed(args.seed)
    torch.manual_seed(args.seed)
    env = _environment()
    observation, _ = env.reset(seed=args.seed)
    observation, reward, terminated, truncated, _ = env.step(
        env.action_space.sample()
    )
    result = {
        "protocol": "finrl-gpu-smoke-v1",
        "finrl_commit": "7e98df461cbc7772f16a545a2f13b521e5d0b8f4",
        "torch_version": torch.__version__,
        "cuda_available": torch.cuda.is_available(),
        "cuda_device": torch.cuda.get_device_name(0) if torch.cuda.is_available() else None,
        "algorithms_imported": [A2C.__name__, PPO.__name__, SAC.__name__, TD3.__name__],
        "action_low": env.action_space.low.tolist(),
        "action_high": env.action_space.high.tolist(),
        "observation_size": int(np.asarray(observation).size),
        "random_step_reward": float(reward),
        "random_step_terminated": bool(terminated or truncated),
        "orders_created": False,
        "paper_order_permission": False,
        "testnet_order_permission": False,
        "live_order_permission": False,
    }
    if args.mode == "train":
        if not torch.cuda.is_available():
            raise RuntimeError("CUDA is required for the FinRL training smoke test")
        vec_env, _ = env.get_sb_env()
        model = PPO(
            "MlpPolicy",
            vec_env,
            device="cuda",
            seed=args.seed,
            n_steps=64,
            batch_size=32,
            n_epochs=2,
            verbose=0,
        )
        model.learn(total_timesteps=args.timesteps)
        result.update(
            {
                "training_algorithm": "PPO",
                "training_device": str(model.device),
                "training_timesteps": args.timesteps,
                "training_completed": True,
            }
        )
    print(json.dumps(result, ensure_ascii=False, indent=2, sort_keys=True))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
