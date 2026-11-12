import sys
from argparse import Namespace
from pathlib import Path

import pytest

sys.path.insert(0, str(Path(__file__).resolve().parents[2] / "ops"))
from run_deep_market_seed_stability import run  # noqa: E402


def test_rejects_duplicate_seeds_before_output(tmp_path):
    args = Namespace(seeds=[1, 1, 2, 3], trainer=tmp_path / "trainer.py",
                     trainer_sha256="", data_root=tmp_path,
                     collection_sha256="", output_root=tmp_path / "output")
    with pytest.raises(ValueError, match="distinct"):
        run(args)
    assert not args.output_root.exists()
