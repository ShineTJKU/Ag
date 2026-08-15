# -*- coding: utf-8 -*-
"""Audit replay of the generic 831-case auth/authz matrix. Writes to
final/audit/matrix/round2/ so the acceptance team's round1 evidence is untouched."""
import sys
sys.path.insert(0, r"C:\Users\29170\Desktop\AegisDrive\tools\api-contract-acceptance-v1")
import config
import matrix

config.ROUND = 2
config.EVIDENCE_ROOT = r"C:\Users\29170\Desktop\AegisDrive\evidence\current\AEGISDRIVE-API-FULL-CONTRACT-ACCEPTANCE-V1\20260816-024500\final\audit\matrix"
matrix.main()
