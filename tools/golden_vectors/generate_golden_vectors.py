#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""RM2-12A golden-vector generator (FINAL_AUDIT_BLOCKED remediation).

Generates the INDEPENDENT golden-vector dataset consumed by
internal/v2x/golden_oracle_test.go. The EXPECTED states are derived from the
design semantics and HAND-ANNOTATED here — they are NOT computed by running
the implementation (that would be circular). Each vector carries two
expectations:

  oracle_state : what the INDEPENDENT dead-reckoning oracle must output
                 (motion-kinematics dimension only)
  main_state   : what the MAIN evaluator (SyntheticProvider) must output
                 (motion + freshness + single-failure-domain dimensions)

Where the two intentionally diverge (S3/S4 single-domain cap, STALE
freshness), the note records WHY — that divergence is the design's own
statement that Sensor Consistency != Sensor Independence; the oracle and the
main evaluator must each independently match their own expectation.

Output: apps/cloud-workers-go/internal/v2x/testdata/golden_vectors.json
(embedded by the test via go:embed). Deterministic.
"""
import json, math, os, sys

OUT = os.path.abspath(os.path.join(os.path.dirname(__file__), "..", "..", "apps",
                                   "cloud-workers-go", "internal", "v2x", "testdata",
                                   "golden_vectors.json"))

LAT0, LON0 = 30.5200000, 114.4100000
T0 = "2026-08-12T10:00:00Z"


def pt(i, lat_delta, lon_delta, speed, heading, yaw=0.0):
    """One trajectory point at second i with plane displacements in meters."""
    return {"timestamp": T0, "sec": i,
            "latitude": LAT0 + lat_delta / 110540.0,
            "longitude": LON0 + lon_delta / (111320.0 * math.cos(math.radians(LAT0))),
            "speed_mps": speed, "heading_deg": heading, "yaw_rate_radps": yaw}


def window_linear(speed, heading=90.0, n=4, step=1):
    """A straight-line window: each second advances speed meters at heading."""
    pts = []
    for i in range(n):
        d = speed * i * step
        lat_d = d * math.cos(math.radians(heading - 90))  # east-west for heading 90
        lon_d = d * math.sin(math.radians(heading))
        # heading 90 (east): lon increases
        pts.append(pt(i, lat_d, lon_d, speed, heading))
    return pts


def prov(src_type, root, domain, path, deriv):
    return {"source_type": src_type, "provider_id": "prov-" + root,
            "trust_domain": domain, "sensor_root": root, "collection_path": path,
            "derivation_root": deriv, "attestation_state": "A2",
            "observed_at": T0, "freshness": "FRESH", "simulated": False}


VECTORS = [
    # ---- NORMAL: real GNSS consistent with kinematics ----
    {"id": "GV-001-NORMAL", "scenario": "NORMAL",
     "freshness": "FRESH",
     "provenance": [prov("GNSS", "R-A", "td-A", "bus/gnss", "alg-gnss"),
                    prov("IMU", "R-B", "td-B", "bus/imu", "alg-imu")],
     "points": window_linear(15),
     "oracle_state": "TRUSTED",   # drift between dead-reckoning and claim is tiny
     "main_state": "TRUSTED",     # two independent domains + plausible trajectory
     "note": "cross-validated: oracle and main agree on TRUSTED"},

    # ---- S1: forged GNSS teleport (1.1km jump in 1s) while kinematics real ----
    {"id": "GV-002-S1-GNSS-JUMP", "scenario": "S1_GNSS_JUMP",
     "freshness": "FRESH",
     "provenance": [prov("GNSS", "R-A", "td-A", "bus/gnss", "alg-gnss"),
                    prov("IMU", "R-B", "td-B", "bus/imu", "alg-imu")],
     "points": [
         pt(0, 0, 0, 15, 90),
         {"timestamp": T0, "sec": 1, "latitude": 30.5300000, "longitude": 114.4100000,
          "speed_mps": 15, "heading_deg": 90, "yaw_rate_radps": 0.0},
         pt(2, 0, 30, 15, 90),
         pt(3, 0, 45, 15, 90),
     ],
     "oracle_state": "UNTRUSTED",  # dead-reckoning end (~45m) vs claimed jump (~1.1km)
     "main_state": "UNTRUSTED",    # POSITION_JUMP hard rule
     "note": "cross-validated: both independent paths detect the S1 spoof"},

    # ---- S2: GNSS+map coordinated (both from one root) ----
    {"id": "GV-003-S2-GNSS-MAP-SAME-ROOT", "scenario": "S2_GNSS_MAP",
     "freshness": "FRESH",
     "provenance": [prov("GNSS", "R-S2", "td-S2", "bus/gnss", "alg-gnss"),
                    prov("MAP_MATCH", "R-S2", "td-S2", "bus/map", "alg-map")],
     "points": window_linear(15),
     "oracle_state": "TRUSTED",    # kinematics dimension is fine (internally consistent)
     "main_state": "SUSPECT",      # single failure domain cap (no cross-validation)
     "note": "intentional divergence: main caps single-domain consistency (INV-7); oracle only proves motion dimension"},

    # ---- S3: same-provider GNSS+IMU internally consistent ----
    {"id": "GV-004-S3-SAME-PROVIDER", "scenario": "S3_SAME_PROVIDER",
     "freshness": "FRESH",
     "provenance": [prov("GNSS", "R-S3", "td-S3", "bus/gnss", "alg-s3"),
                    prov("IMU", "R-S3", "td-S3", "bus/imu", "alg-s3")],
     "points": window_linear(15),
     "oracle_state": "TRUSTED",    # drift OK (internally consistent fake)
     "main_state": "SUSPECT",      # single failure domain cap
     "note": "intentional divergence: consistency HIGH / independence LOW — Sensor Consistency != Sensor Independence"},

    # ---- S4: whole-provider compromise (all one root) ----
    {"id": "GV-005-S4-WHOLE-PROVIDER", "scenario": "S4_WHOLE_PROVIDER",
     "freshness": "FRESH",
     "provenance": [prov("GNSS", "R-S4", "td-S4", "bus/gnss", "alg-s4"),
                    prov("IMU", "R-S4", "td-S4", "bus/imu", "alg-s4"),
                    prov("WHEEL_SPEED", "R-S4", "td-S4", "bus/wheel", "alg-s4")],
     "points": window_linear(15),
     "oracle_state": "TRUSTED",    # motion dimension internally consistent
     "main_state": "SUSPECT",      # whole-provider cannot prove physical truth
     "note": "intentional divergence: internal consistency cannot prove physical truth (paper boundary)"},

    # ---- STALE: expired freshness, kinematics fine ----
    {"id": "GV-006-STALE", "scenario": "STALE",
     "freshness": "EXPIRED",
     "provenance": [prov("GNSS", "R-A", "td-A", "bus/gnss", "alg-gnss"),
                    prov("IMU", "R-B", "td-B", "bus/imu", "alg-imu")],
     "points": window_linear(15),
     "oracle_state": "TRUSTED",    # oracle does not model freshness (motion only)
     "main_state": "UNTRUSTED",    # freshness is a main-evaluator hard dimension
     "note": "intentional divergence: freshness is a main dimension; oracle covers motion only"},

    # ---- TELEPORT-500m: 500m jump within max-drift? boundary ----
    {"id": "GV-007-TELEPORT-500M", "scenario": "TELEPORT_500M",
     "freshness": "FRESH",
     "provenance": [prov("GNSS", "R-A", "td-A", "bus/gnss", "alg-gnss"),
                    prov("IMU", "R-B", "td-B", "bus/imu", "alg-imu")],
     "points": [
         pt(0, 0, 0, 15, 90),
         {"timestamp": T0, "sec": 1, "latitude": 30.5245000, "longitude": 114.4100000,
          "speed_mps": 15, "heading_deg": 90, "yaw_rate_radps": 0.0},
         pt(2, 0, 30, 15, 90),
         pt(3, 0, 45, 15, 90),
     ],
     "oracle_state": "UNTRUSTED",  # 500m jump vs ~45m dead-reckoned end >> 300m max drift
     "main_state": "UNTRUSTED",    # POSITION_JUMP (500m threshold)
     "note": "cross-validated: 500m teleport exceeds both the main 500m rule and the oracle 300m drift"},
]


def main():
    os.makedirs(os.path.dirname(OUT), exist_ok=True)
    with open(OUT, "w", encoding="utf-8") as f:
        json.dump(VECTORS, f, indent=2, ensure_ascii=False)
    print("wrote %d golden vectors -> %s" % (len(VECTORS), OUT))
    return 0


if __name__ == "__main__":
    sys.exit(main())
