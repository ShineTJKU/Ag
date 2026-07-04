#!/usr/bin/env bash
set -e
PROFILE=${2:-${AEGIS_PROFILE:-local}}
AEGIS_PROFILE="$PROFILE" python -m aegisdrive_testbench run --suite gateway_http_contract --profile "$PROFILE"
AEGIS_PROFILE="$PROFILE" python -m aegisdrive_testbench run --suite full_acceptance --profile "$PROFILE"
