def render_summary(summary: dict) -> str:
    lines = [f"# Test Run {summary['run_id']}", "", f"Suite: {summary['suite']}", ""]
    for item in summary["results"]:
        lines.append(f"- {item['case_id']}: {item['status']} - {item['reason']}")
    return "\n".join(lines) + "\n"
