#!/usr/bin/env bash
set -e
PROFILE=${2:-${AEGIS_PROFILE:-local}}
AEGIS_PROFILE="$PROFILE" python -m aegisdrive_testbench run --suite deployment --profile "$PROFILE"
"$(dirname "$0")/aegis-cpp-check.sh"
