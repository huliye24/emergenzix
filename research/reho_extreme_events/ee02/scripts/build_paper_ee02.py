#!/usr/bin/env python3
"""Build the EE02 English paper and Chinese report."""
from __future__ import annotations
import argparse, json, pathlib, subprocess, sys, time, shutil
HERE = pathlib.Path(__file__).resolve(); EE02 = HERE.parents[1]
sys.path.insert(0, str(HERE)); import ee02_common as ee


def run(tex, outdir, engine):
    outdir.mkdir(parents=True, exist_ok=True)
    cmd = [engine, "-interaction=nonstopmode", "-halt-on-error", f"-output-directory={outdir}", str(tex)]
    for _ in range(2):
        p = subprocess.run(cmd, cwd=str(EE02), capture_output=True, text=True, errors="replace")
    pdf = outdir / (tex.stem + ".pdf")
    if not (pdf.exists() and pdf.stat().st_size > 10000):
        raise RuntimeError((p.stdout or "")[-1200:] + (p.stderr or "")[-500:])
    return {"engine": engine, "tex": str(tex.relative_to(EE02)), "pdf": str(pdf.relative_to(EE02)), "pdf_bytes": pdf.stat().st_size,
            "pdf_sha256": ee.sha256_file(pdf), "last_returncode": p.returncode}


def main():
    ap = argparse.ArgumentParser(); ap.add_argument("--config", required=True); args = ap.parse_args()
    rec = {"schema": "REHO-EE02-PAPER-BUILD-v1", "utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())}
    rec["english_paper"] = run(EE02 / "paper/Reho_Extreme_Events_EE02_WorkingPaper_v0.2.tex", EE02 / "paper", "pdflatex")
    rec["chinese_report"] = run(EE02 / "report/Reho_EE02_中文报告_v0.2.tex", EE02 / "report", "xelatex")
    for k in ["english_paper", "chinese_report"]:
        shutil.copy2(EE02 / rec[k]["pdf"], EE02 / pathlib.Path(rec[k]["pdf"]).name)
    (EE02 / "results/paper_build_ee02_receipt.json").write_text(json.dumps(rec, indent=2), encoding="utf-8")
    print(json.dumps({k: {"pdf": rec[k]["pdf"], "bytes": rec[k]["pdf_bytes"]} for k in ["english_paper", "chinese_report"]}, indent=2))


if __name__ == "__main__":
    main()
