# AegisDrive API Contract Acceptance — environment configuration
# Secrets are read from environment variables; NO test credentials are stored
# in this file (evidence-archive redaction rule §86).
import os
BASE = os.environ.get("ACC_BASE_URL", "http://127.0.0.1:8100")
ADMIN_USER = os.environ.get("ACC_ADMIN_USER", "admin")
ADMIN_PASS = os.environ.get("ACC_ADMIN_PASS", "")

DB_HOST = os.environ.get("ACC_DB_HOST", "127.0.0.1")
DB_PORT = int(os.environ.get("ACC_DB_PORT", "33308"))
DB_USER = os.environ.get("ACC_DB_USER", "root")
DB_PASS = os.environ.get("ACC_DB_PASS", "")
DB_NAME = os.environ.get("ACC_DB_NAME", "aegisdrive_api_accept_v1")

RUN_ID = "20260816-024500"
ROUND = 2

EVIDENCE_ROOT = r"C:\Users\29170\Desktop\AegisDrive\evidence\current\AEGISDRIVE-API-FULL-CONTRACT-ACCEPTANCE-V1\20260816-024500"
INVENTORY_PATH = EVIDENCE_ROOT + r"\route_inventory\API_ROUTE_INVENTORY.json"
