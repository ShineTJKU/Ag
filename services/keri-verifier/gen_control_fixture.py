"""Generate the KERI_CONTROL_EVENT_FIXTURE for the Go adapter integration test.

Produces REAL signed KERI control events (inception + rotation) with keri's own
primitives, writes them as JSON to the fixture path, so the Go
TestControlStateAdapter drives the REAL production chain (HTTP -> verifier ->
MySQL). Run inside the keri-verifier container (PYTHONPATH=/app/src:/app/tests).
"""
import json
import os
import sys

sys.path.insert(0, os.path.join(os.path.dirname(__file__), "..", "src"))
sys.path.insert(0, os.path.join(os.path.dirname(__file__), "..", "tests"))

from testkit import new_controller


def main():
    out = os.environ.get("KERI_CONTROL_EVENT_FIXTURE", "")
    if not out:
        out = os.path.join(os.path.dirname(__file__), "..", "services", "keri-verifier",
                           "tests", "control_event_fixture.json")
    c = new_controller()
    icp, sigs0 = c.inception()
    rot, sigs1 = c.rotate(pre=icp["i"], prior_dig=icp["d"], sn=1)
    fixture = {
        "aid": icp["i"],
        "inception": {"event": icp, "signatures": sigs0},
        "rotation": {"event": rot, "signatures": sigs1},
    }
    with open(out, "w", encoding="utf-8") as f:
        json.dump(fixture, f, ensure_ascii=False)
    print("fixture written:", out)
    print("aid:", icp["i"])
    print("inception digest:", icp["d"])
    return 0


if __name__ == "__main__":
    sys.exit(main())
