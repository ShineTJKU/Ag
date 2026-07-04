#!/usr/bin/env bash
set -euo pipefail
PROFILE=${1:-${AEGIS_PROFILE:-local}}
AEGIS_PROFILE="$PROFILE" python -m compileall packages apps scripts aegisdrive_testbench sitecustomize.py
"$(dirname "$0")/aegis-cpp-build.sh"
AEGIS_PROFILE="$PROFILE" python -m aegisdrive_testbench run --suite gateway_http_contract --profile "$PROFILE"
AEGIS_PROFILE="$PROFILE" python -m aegisdrive_testbench run --suite full_acceptance --profile "$PROFILE"
(cd apps/console-web && npm run build)
