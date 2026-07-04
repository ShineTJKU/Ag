from pathlib import Path
from aegisdrive_reporting.markdown_report import render_summary
from aegisdrive_reporting.json_report import render_json

def write_reports(base_dir: Path, summary: dict, scenarios: dict, chain_receipts: dict, evidence_records: dict, stdout_text: str = "", stderr_text: str = "") -> None:
    base_dir.mkdir(parents=True, exist_ok=True)
    (base_dir / "summary.json").write_text(render_json(summary), encoding="utf-8")
    (base_dir / "summary.md").write_text(render_summary(summary), encoding="utf-8")
    (base_dir / "scenario_results.json").write_text(render_json(scenarios), encoding="utf-8")
    (base_dir / "chain_receipts.json").write_text(render_json(chain_receipts), encoding="utf-8")
    (base_dir / "evidence_records.json").write_text(render_json(evidence_records), encoding="utf-8")
    (base_dir / "raw_stdout.log").write_text(stdout_text, encoding="utf-8")
    (base_dir / "raw_stderr.log").write_text(stderr_text, encoding="utf-8")
