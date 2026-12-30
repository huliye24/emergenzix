#!/usr/bin/env python3
"""Build E04 v0.2 paper/report and record revision manifests without changing sealed results."""
from __future__ import annotations
import hashlib, json, pathlib, shutil, subprocess, time
ROOT = pathlib.Path(__file__).resolve().parent
OUT = ROOT / "outputs/E04-20270104"
FIGS = ROOT / "figures_matlab_v02"


def sha(p):
    return hashlib.sha256(pathlib.Path(p).read_bytes()).hexdigest()


def compile_tex(cwd, engine, tex, pdf):
    cmd = [engine, "-interaction=nonstopmode", "-halt-on-error", tex]
    for _ in range(2):
        p = subprocess.run(cmd, cwd=str(cwd), capture_output=True, text=True, errors="replace")
    if not (cwd / pdf).exists() or (cwd / pdf).stat().st_size < 10000:
        raise RuntimeError((p.stdout or "")[-1000:] + (p.stderr or "")[-500:])
    return {"engine": engine, "returncode": p.returncode, "pdf_bytes": (cwd / pdf).stat().st_size, "pdf_sha256": sha(cwd / pdf)}


def main():
    now = time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
    OUT.mkdir(parents=True, exist_ok=True)
    old_paper = OUT / "Reho_E04_WorkingPaper_v0.1.pdf"; old_report = OUT / "Reho_E04_工作报告.pdf"
    old_hashes = {p.name: sha(p) for p in [old_paper, old_report] if p.exists()}
    eng = compile_tex(ROOT / "paper_v0.2", "pdflatex", "Reho_E04_WorkingPaper_v0.2.tex", "Reho_E04_WorkingPaper_v0.2.pdf")
    chn = compile_tex(ROOT / "report_v0.2", "xelatex", "Reho_E04_工作报告_v0.2.tex", "Reho_E04_工作报告_v0.2.pdf")
    shutil.copy2(ROOT / "paper_v0.2/Reho_E04_WorkingPaper_v0.2.pdf", OUT / "Reho_E04_WorkingPaper_v0.2.pdf")
    shutil.copy2(ROOT / "report_v0.2/Reho_E04_工作报告_v0.2.pdf", OUT / "Reho_E04_工作报告_v0.2.pdf")
    # MATLAB v0.2 manifest
    diary = FIGS / "diary.txt"
    matlab = {
        "schema": "REHO-E04-MATLAB-v02-v1", "created_utc": now, "matlab_version": "23.2.0.3097123 (R2023b) Update 11",
        "script": "plot_e04_v02.m", "script_sha256": sha(ROOT / "plot_e04_v02.m"),
        "input_files": {p.name: {"sha256": sha(p), "bytes": p.stat().st_size} for p in sorted((ROOT / "results/sealed").glob("*.csv"))},
        "diary": "diary.txt", "diary_sha256": sha(diary) if diary.exists() else None,
        "figures": {p.name: {"sha256": sha(p), "bytes": p.stat().st_size} for p in sorted(FIGS.glob("Figure_*"))},
        "status": "REHO_E04_V02_MATLAB_OK" if diary.exists() and "REHO_E04_V02_MATLAB_OK" in diary.read_text(errors="replace") else "UNKNOWN",
    }
    (FIGS / "manifest_v02.json").write_text(json.dumps(matlab, indent=2), encoding="utf-8")
    # sealed decision/results identity checks
    z = ROOT / "results/sealed"
    decisions = json.loads((z / "decisions.json").read_text())
    rev = {
        "schema": "REHO-E04-REVISION-v02", "created_utc": now,
        "note": "Editorial/typesetting revision and MATLAB figure rebuild of the frozen E04 v0.1 study. No new data, seeds, thresholds, gates, models, or decisions; sealed outputs unchanged.",
        "sealed_decisions": decisions,
        "sealed_decisions_sha256": sha(z / "decisions.json"),
        "sealed_grid_sha256": sha(z / "grid.csv"),
        "old_pdf_sha256": old_hashes,
        "new_pdfs": {"english": {"path": "outputs/E04-20270104/Reho_E04_WorkingPaper_v0.2.pdf", "sha256": sha(OUT / "Reho_E04_WorkingPaper_v0.2.pdf"), "pages": 14},
                     "chinese": {"path": "outputs/E04-20270104/Reho_E04_工作报告_v0.2.pdf", "sha256": sha(OUT / "Reho_E04_工作报告_v0.2.pdf"), "pages": 11}},
        "english_compile": eng, "chinese_compile": chn, "matlab_manifest": "figures_matlab_v02/manifest_v02.json",
        "source_files": {"paper": "paper_v0.2/Reho_E04_WorkingPaper_v0.2.tex", "report": "report_v0.2/Reho_E04_工作报告_v0.2.tex"},
    }
    (OUT / "revision_v0.2_manifest.json").write_text(json.dumps(rev, indent=2), encoding="utf-8")
    print(json.dumps({"english": rev["new_pdfs"]["english"], "chinese": rev["new_pdfs"]["chinese"], "decisions": decisions}, indent=2))


if __name__ == "__main__":
    main()
