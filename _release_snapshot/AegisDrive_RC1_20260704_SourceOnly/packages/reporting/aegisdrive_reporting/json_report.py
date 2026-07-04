import json

def render_json(summary: dict) -> str:
    return json.dumps(summary, indent=2, ensure_ascii=True)
