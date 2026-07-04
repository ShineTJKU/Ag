#!/usr/bin/env bash
# AegisDrive QBFT Generate Script (Bash)
# Generates 4 validator + 1 rpc node QBFT config using Besu operator tool.
# Use -Force to overwrite existing config.

set -e

FORCE=false
if [ "$1" = "-Force" ]; then
    FORCE=true
fi

echo "========================================"
echo " AegisDrive QBFT Config Generator"
echo "========================================"

OUTPUT_DIR="infra/besu/qbft-final"
BESU_IMAGE="hyperledger/besu:24.5.2"

# Check Docker
if ! docker --version &>/dev/null; then
    echo "[FAIL] Docker not found"
    exit 1
fi

# Check if we have aegisdrive tag, else pull and tag
LOCAL_AEGIS=$(docker images -q aegisdrive/besu:24.5.2-qbft-final 2>/dev/null || true)
LOCAL_BESU=$(docker images -q "$BESU_IMAGE" 2>/dev/null || true)

if [ -z "$LOCAL_AEGIS" ] && [ -z "$LOCAL_BESU" ]; then
    echo "[INFO] Pulling $BESU_IMAGE..."
    docker pull "$BESU_IMAGE"
fi

if [ -z "$LOCAL_AEGIS" ]; then
    docker tag "$BESU_IMAGE" aegisdrive/besu:24.5.2-qbft-final
    echo "[OK] Tagged aegisdrive/besu:24.5.2-qbft-final"
fi

# Check if config already exists
if [ -f "$OUTPUT_DIR/genesis.json" ] && [ -f "$OUTPUT_DIR/static-nodes.json" ] && [ "$FORCE" != "true" ]; then
    echo "[SKIP] QBFT config already exists. Use -Force to regenerate."
    echo ""
    echo "Existing validator nodekeys at: $OUTPUT_DIR/validator-{1..4}/nodekey"
    echo "Existing rpc nodekey at: $OUTPUT_DIR/rpc-node/nodekey"
    exit 0
fi

# Create temp work directory
TEMP_DIR="runtime/qbft-gen-temp-$$"
mkdir -p "$TEMP_DIR"

cleanup() {
    rm -rf "$TEMP_DIR" 2>/dev/null || true
}
trap cleanup EXIT

# Create Besu operator config JSON
cat > "$TEMP_DIR/qbfConfig.json" << 'QBCONFIGEOF'
{
    "blockchain": {
        "blockperiodseconds": 2,
        "epochlength": 30000,
        "requesttimeoutseconds": 10,
        "emptyblockperiodseconds": 60
    },
    "genesis": {
        "config": {
            "chainId": 20261209,
            "qbft": {
                "blockperiodseconds": 2,
                "epochlength": 30000
            },
            "berlinBlock": 0,
            "londonBlock": 0
        },
        "gasLimit": "0x1fffffffffffff",
        "difficulty": "0x1",
        "alloc": {
            "627306090abaB3A6e1400e9345bC60c78a8BEf57": { "balance": "0x3635C9ADC5DEA00000" },
            "f17f52151EbEF6C7334FAD080c5704D77216b732": { "balance": "0x3635C9ADC5DEA00000" }
        }
    },
    "nodes": [
        { "name": "validator-1" },
        { "name": "validator-2" },
        { "name": "validator-3" },
        { "name": "validator-4" },
        { "name": "rpc-node" }
    ],
    "nodeKeys": [
        { "file": "validator-1/nodekey" },
        { "file": "validator-2/nodekey" },
        { "file": "validator-3/nodekey" },
        { "file": "validator-4/nodekey" },
        { "file": "rpc-node/nodekey" }
    ]
}
QBCONFIGEOF

echo "[INFO] Running Besu operator generate-blockchain-config..."
echo "[INFO] This may take a moment..."

docker run --rm -v "$(pwd)/${TEMP_DIR}:/work" "$BESU_IMAGE" operator generate-blockchain-config \
    --config-file=/work/qbfConfig.json --to=/work/output

# Copy generated files
echo "[INFO] Copying generated files to $OUTPUT_DIR..."

# Create output directories
for dir in "$OUTPUT_DIR" "$OUTPUT_DIR/validator-1" "$OUTPUT_DIR/validator-2" "$OUTPUT_DIR/validator-3" "$OUTPUT_DIR/validator-4" "$OUTPUT_DIR/rpc-node"; do
    mkdir -p "$dir"
done

# Copy genesis
GEN_SRC=$(find "$TEMP_DIR/output" -name "genesis.json" -type f 2>/dev/null | head -1)
if [ -n "$GEN_SRC" ]; then
    cp "$GEN_SRC" "$OUTPUT_DIR/genesis.json"
    echo "  [OK] genesis.json"
else
    echo "  [FAIL] genesis.json not found in output"
fi

# Copy nodekeys and static-nodes
for kd in "$TEMP_DIR"/output/*/; do
    name=$(basename "$kd")
    DEST_NODE_DIR=""
    case "$name" in
        validator-1|validator1) DEST_NODE_DIR="$OUTPUT_DIR/validator-1" ;;
        validator-2|validator2) DEST_NODE_DIR="$OUTPUT_DIR/validator-2" ;;
        validator-3|validator3) DEST_NODE_DIR="$OUTPUT_DIR/validator-3" ;;
        validator-4|validator4) DEST_NODE_DIR="$OUTPUT_DIR/validator-4" ;;
        rpc*|rpc-node) DEST_NODE_DIR="$OUTPUT_DIR/rpc-node" ;;
    esac

    if [ -n "$DEST_NODE_DIR" ]; then
        KEY_FILE=$(find "$kd" -maxdepth 1 -name "key*" -type f 2>/dev/null | head -1)
        if [ -z "$KEY_FILE" ]; then
            KEY_FILE=$(find "$kd" -maxdepth 1 -name "nodekey*" -type f 2>/dev/null | head -1)
        fi
        if [ -n "$KEY_FILE" ]; then
            cp "$KEY_FILE" "$DEST_NODE_DIR/nodekey"
            echo "  [OK] $(basename "$DEST_NODE_DIR")/nodekey"
        fi
        PUB_FILE=$(find "$kd" -maxdepth 1 -name "key.pub" -type f 2>/dev/null | head -1)
        if [ -n "$PUB_FILE" ]; then
            ADDR=$(head -c 42 "$PUB_FILE" 2>/dev/null || true)
            echo "    address: $ADDR"
        fi
    fi
done

# Copy static-nodes
STATIC_SRC=$(find "$TEMP_DIR/output" -name "static-nodes.json" -type f 2>/dev/null | head -1)
if [ -n "$STATIC_SRC" ]; then
    cp "$STATIC_SRC" "$OUTPUT_DIR/static-nodes.json"
    echo "  [OK] static-nodes.json"
fi

# Mark as LOCAL_DEMO_ONLY
cat > "$OUTPUT_DIR/README.md" << 'READMEEOF'
# LOCAL_DEMO_ONLY
# Generated by scripts/aegis-qbft-generate.sh
# DO NOT use these keys in production.
# For production deployment, generate new keys per server.
READMEEOF

echo ""
echo "========================================"
echo " QBFT config generated!"
echo " Output: $OUTPUT_DIR/"
echo " Next: ./scripts/aegis-qbft-final-up.sh"
echo "========================================"
