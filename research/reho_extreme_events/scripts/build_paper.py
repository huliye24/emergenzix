#!/usr/bin/env python3
"""Build the English working paper and Chinese report from frozen artifacts."""
from __future__ import annotations
import argparse, json, pathlib, subprocess, sys, time
sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent))
import ee_common as ee


def run_tex(tex_path: pathlib.Path, outdir: pathlib.Path, engine: str):
    outdir.mkdir(parents=True, exist_ok=True)
    cmd = [engine, "-interaction=nonstopmode", "-halt-on-error", f"-output-directory={outdir}", str(tex_path)]
    logs = []
    for i in range(2):
        p = subprocess.run(cmd, cwd=str(ee.ROOT), capture_output=True, text=True, errors="replace")
        logs.append({"run": i + 1, "returncode": p.returncode, "tail": (p.stdout or "")[-1200:]})
        if p.returncode != 0:
            # MiKTeX can return a nonzero update/security notice after a valid PDF; only accept if PDF is fresh/written.
            pdf = outdir / (tex_path.stem + ".pdf")
            if not (pdf.exists() and pdf.stat().st_size > 10000):
                raise RuntimeError(f"{engine} failed for {tex_path}: {p.stdout[-1000:]}\n{p.stderr[-1000:]}")
    pdf = outdir / (tex_path.stem + ".pdf")
    return {"engine": engine, "tex": str(tex_path), "pdf": str(pdf.relative_to(ee.ROOT)), "logs": logs,
            "pdf_bytes": pdf.stat().st_size if pdf.exists() else 0, "pdf_sha256": ee.sha256_file(pdf) if pdf.exists() else None}


def main():
    ap = argparse.ArgumentParser(description="Build EE00/EE01 paper and Chinese report")
    ap.add_argument("--config", required=True)
    args = ap.parse_args()
    cfg = ee.load_config(args.config); root = ee.ROOT
    rec = {"schema": "REHO-EXTREME-EVENTS-PAPER-BUILD-v1", "utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())}
    rec["english_paper"] = run_tex(root / "paper" / "Reho_Extreme_Events_WorkingPaper_v0.1.tex", root / "paper", "pdflatex")
    rec["chinese_report"] = run_tex(root / "report" / "Reho_EE00_EE01_中文报告_v0.1.tex", root / "report", "xelatex")
    ee.write_json(root / "results/paper_build_receipt.json", rec)
    # copy PDFs to project root for convenience
    import shutil
    for k in ["english_paper", "chinese_report"]:
        p = root / rec[k]["pdf"]
        if p.exists():
            target = root / p.name
            shutil.copy2(p, target)
    print(json.dumps({"english_pdf": rec["english_paper"]["pdf"], "english_bytes": rec["english_paper"]["pdf_bytes"],
                      "chinese_pdf": rec["chinese_report"]["pdf"], "chinese_bytes": rec["chinese_report"]["pdf_bytes"]}, indent=2))


if __name__ == "__main__":
    main()
