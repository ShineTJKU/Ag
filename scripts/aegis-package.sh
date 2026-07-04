#!/usr/bin/env bash
set -e
rm -f AegisDrive_SourceOnly.zip
find . \( -path "./.venv/*" -o -path "./node_modules/*" -o -path "./runtime/*" -o -path "./reports/test-runs/*" -o -path "./reports/acceptance/*" -o -path "./infra/besu/data/*" -o -path "*/__pycache__/*" -o -name "*.pyc" -o -name "*.pyo" -o -name "*.key" -o -name "*.pem" -o -name "*.p12" -o -path "*/dist/*" -o -path "*/build/*" -o -name "*.log" \) -prune -o -type f -print | zip -@ -q AegisDrive_SourceOnly.zip
