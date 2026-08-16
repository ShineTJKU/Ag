package besu

// deployment_manifest.go implements the AegisDrive chain/contract persistence
// contract (trustbase step 3: QBFT + contract deployment persistence).
//
// The deployment manifest (deploy/contracts/deployment-manifest.json) is an
// authoritative, on-chain-verified snapshot of:
//   - the network identity: chain_id / network_id / genesis_hash
//   - the 10 deployed registry contracts (address / deploy tx / deploy block /
//     runtime_code_hash / abi_hash)
//
// Cloud API startup uses this to run a FAIL-CLOSED chain identity check:
//  1. connected chain eth_chainId  == manifest.chain_id
//  2. block-0 hash                 == manifest.genesis_hash
//  3. every manifest contract addr has deployed code (eth_getCode != empty)
//  4. recomputed keccak256(eth_getCode) == manifest.runtime_code_hash
//
// Any mismatch is fatal (BLOCKED). There is no "warn and continue" path when a
// deployment manifest is configured, so a process can never anchor evidence
// against a foreign / reset / partially-deployed chain while believing it is
// connected to the authoritative one.
//
// The manifest also becomes the authoritative source of contract addresses:
// loading it applies the manifest addresses to the global ContractNames map,
// so VerifyContracts / role management operate against the real (QBFT) set that
// the cloud stack actually anchors to.

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	appcrypto "aegisdrive/cloud-api-go/internal/infrastructure/crypto"
)

// DeploymentManifest mirrors deploy/contracts/deployment-manifest.json.
type DeploymentManifest struct {
	SchemaVersion string                      `json:"schema_version"`
	ManifestType  string                      `json:"manifest_type"`
	NetworkID     string                      `json:"network_id"`
	ChainID       uint64                      `json:"chain_id"`
	ChainIDHex    string                      `json:"chain_id_hex"`
	GenesisHash   string                      `json:"genesis_hash"`
	Network       string                      `json:"network"`
	RPCURL        string                      `json:"rpc_url"`
	Consensus     string                      `json:"consensus"`
	ValidatorCnt  int                         `json:"validator_count"`
	Deployer      string                      `json:"deployer"`
	AnchorSigner  string                      `json:"anchor_signer"`
	Contracts     map[string]ManifestContract `json:"contracts"`
}

// ManifestContract captures per-contract fields used to anchor the deployed
// bytecode identity.
type ManifestContract struct {
	ContractName      string `json:"contract_name"`
	ContractAddress   string `json:"contract_address"`
	DeployTxHash      string `json:"deploy_tx_hash"`
	DeployBlockNumber uint64 `json:"deploy_block_number"`
	RuntimeCodeHash   string `json:"runtime_code_hash"`
	ABIHash           string `json:"abi_hash"`
}

// LoadDeploymentManifest reads a deployment manifest from the first existing
// path in the given list, applies its contract addresses to the global
// ContractNames map (so the running process uses the authoritative QBFT set),
// and returns the parsed manifest.
//
// If a manifest path is provided via environment (DEPLOYMENT_MANIFEST_PATH) it
// must be present and parseable; otherwise chain validation is skipped with a
// warning (dev paths that do not use a persisted manifest keep working).
func LoadDeploymentManifest(paths ...string) (*DeploymentManifest, error) {
	for _, rawPath := range paths {
		if rawPath == "" {
			continue
		}
		path := filepath.Clean(rawPath)
		data, err := os.ReadFile(path)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, fmt.Errorf("read deployment manifest %s: %w", path, err)
		}
		// Strip a UTF-8 byte-order mark (BOM) if present so JSON parsing is
		// robust even when the manifest was produced by a BOM-emitting writer.
		data = stripUTF8BOM(data)

		var m DeploymentManifest
		if err := json.Unmarshal(data, &m); err != nil {
			return nil, fmt.Errorf("parse deployment manifest %s: %w", path, err)
		}
		if m.ChainID == 0 {
			return nil, fmt.Errorf("deployment manifest %s: chain_id missing/invalid", path)
		}
		if m.GenesisHash == "" {
			return nil, fmt.Errorf("deployment manifest %s: genesis_hash missing", path)
		}
		if len(m.Contracts) == 0 {
			return nil, fmt.Errorf("deployment manifest %s: no contracts", path)
		}

		applyManifestContractAddresses(m.Contracts)
		slog.Info("besu: loaded deployment manifest",
			"path", path,
			"chain_id", m.ChainID,
			"genesis_hash", m.GenesisHash,
			"contracts", len(m.Contracts),
		)
		return &m, nil
	}
	return nil, nil
}

// applyManifestContractAddresses overwrites the global ContractNames /
// contract address globals with the manifest's authoritative addresses.
// This ensures VerifyContracts and role management operate on the real (QBFT)
// contract set instead of the stale compiled fallback (which pointed at the
// legacy Clique network).
//
// Runtime V1: the full canonical 15-contract set is applied — the previous
// implementation only applied the first 10 known names, which is exactly how
// a 15-contract manifest could be loaded while /api/v1/chain/contracts kept
// exposing only 10 addresses.
func applyManifestContractAddresses(contracts map[string]ManifestContract) {
	addrByName := make(map[string]string, len(contracts))
	for _, mc := range contracts {
		if mc.ContractAddress == "" {
			continue
		}
		addrByName[mc.ContractName] = mc.ContractAddress
	}
	for _, name := range contractAddressNames() {
		addr, ok := addrByName[name]
		if !ok || !strings.HasPrefix(addr, "0x") {
			continue
		}
		switch name {
		case "EntityIdentityRegistry":
			AddrEntityIdentityRegistry = addr
		case "FirmwareReleaseRegistry":
			AddrFirmwareReleaseRegistry = addr
		case "OtaAccessGrantRegistry":
			AddrOtaAccessGrantRegistry = addr
		case "DigitalKeyRegistry":
			AddrDigitalKeyRegistry = addr
		case "DigitalKeyAccessEvidenceRegistry":
			AddrDigitalKeyAccessEvidenceReg = addr
		case "V2XTrustRegistry":
			AddrV2XTrustRegistry = addr
		case "V2XEventEvidenceRegistry":
			AddrV2XEventEvidenceRegistry = addr
		case "GatewayEvidenceAnchorRegistry":
			AddrGatewayEvidenceAnchorReg = addr
		case "AuthorizationAuditRegistry":
			AddrAuthorizationAuditRegistry = addr
		case "EventAuditLog":
			AddrEventAuditLog = addr
		case "KeyStateCheckpointRegistry":
			AddrKeyStateCheckpointRegistry = addr
		case "TrustGovernanceRegistry":
			AddrTrustGovernanceRegistry = addr
		case "DigitalKeyGovernanceRegistry":
			AddrDigitalKeyGovernanceRegistry = addr
		case "IdentityLifecycleRegistry":
			AddrIdentityLifecycleRegistry = addr
		case "ContractUpgradeProposal":
			AddrContractUpgradeProposal = addr
		}
	}
	rebuildContractMaps()
}

// ExpectedContractSetDrift compares a manifest's contract set against the
// frozen canonical 15-contract inventory. It returns a list of mismatches
// (missing canonical names, unexpected extra names). Runtime V1: a manifest
// that does not contain EXACTLY the canonical set is BLOCKED
// (EXPECTED_CONTRACT_SET_MISMATCH) — a historical 10-contract manifest or a
// foreign 20-contract manifest must never be accepted as runtime authority.
func ExpectedContractSetDrift(contracts map[string]ManifestContract) []string {
	var drift []string
	got := map[string]bool{}
	for name, mc := range contracts {
		if mc.ContractName != "" {
			got[mc.ContractName] = true
		} else {
			got[name] = true
		}
	}
	for _, name := range CanonicalContractNames {
		if !got[name] {
			drift = append(drift, fmt.Sprintf("manifest missing canonical contract %s", name))
		}
	}
	for name := range got {
		found := false
		for _, c := range CanonicalContractNames {
			if c == name {
				found = true
				break
			}
		}
		if !found {
			drift = append(drift, fmt.Sprintf("manifest contains unexpected contract %s (not in canonical set)", name))
		}
	}
	return drift
}

// ContractCheck holds per-contract results so callers can produce a clear
// BLOCKED report.
type ContractCheck struct {
	AddressSet     bool   // manifest address is non-empty
	HasCode        bool   // eth_getCode != 0x
	CodeError      string // RPC/indeterminate error (NOT "no code") - RM2-00A classification
	RuntimeHashOK  bool   // recomputed keccak matches manifest
	ManifestHash   string // manifest runtime_code_hash
	RecomputedHash string // recomputed keccak256(eth_getCode)
	CodeLenBytes   int
}

// ChainIdentityCheck holds the aggregate result of the fail-closed check.
type ChainIdentityCheck struct {
	ChainIDOK       bool
	GenesisHashOK   bool
	ContractResults map[string]ContractCheck
}

// VerifyChainIdentity performs the 4 fail-closed checks against the connected
// chain. It returns the aggregate check. It does not call log.Fatal itself;
// callers decide how to enforce fail-closed (main.go exits on any mismatch).
func (c *Client) VerifyChainIdentity(ctx context.Context, m *DeploymentManifest) (*ChainIdentityCheck, error) {
	out := &ChainIdentityCheck{ContractResults: map[string]ContractCheck{}}
	if m == nil {
		return out, fmt.Errorf("nil deployment manifest")
	}

	// 1. chain id
	chainIDHex, err := c.GetEthChainID(ctx)
	if err != nil {
		return out, fmt.Errorf("eth_chainId: %w", err)
	}
	idNum := int64(0)
	if _, err := fmt.Sscanf(strings.TrimPrefix(chainIDHex, "0x"), "%x", &idNum); err != nil {
		return out, fmt.Errorf("parse eth_chainId %q: %w", chainIDHex, err)
	}
	out.ChainIDOK = (uint64(idNum) == m.ChainID)

	// 2. genesis hash (block 0)
	block0, err := c.GetBlockByNumber(ctx, "0x0")
	if err != nil {
		return out, fmt.Errorf("eth_getBlockByNumber(0x0): %w", err)
	}
	out.GenesisHashOK = strings.EqualFold(block0.Hash, m.GenesisHash)

	// 3 + 4. per contract: has code + runtime_code_hash
	for name, mc := range m.Contracts {
		cc := ContractCheck{
			AddressSet:   strings.HasPrefix(mc.ContractAddress, "0x"),
			ManifestHash: strings.ToLower(mc.RuntimeCodeHash),
		}
		if !cc.AddressSet {
			out.ContractResults[name] = cc
			continue
		}
		code, err := c.GetCode(ctx, mc.ContractAddress)
		if err != nil {
			// RM2-00A classification fix: an RPC error / JSON-null (node state
			// unavailable / indeterminate) is NOT "no code". Record it so the
			// BLOCKED report distinguishes CONTRACT_CODE_MISSING from
			// BLOCKED_RPC_ERROR / BLOCKED_INDETERMINATE.
			cc.CodeError = err.Error()
			out.ContractResults[name] = cc
			continue
		}
		hexCode := strings.TrimPrefix(code, "0x")
		cc.CodeLenBytes = len(hexCode) / 2
		cc.HasCode = len(hexCode) > 0
		if cc.HasCode {
			raw, derr := hex.DecodeString(hexCode)
			if derr != nil {
				out.ContractResults[name] = cc
				continue
			}
			h := appcrypto.Keccak256(raw)
			cc.RecomputedHash = "0x" + hex.EncodeToString(h)
			cc.RuntimeHashOK = strings.EqualFold(cc.RecomputedHash, cc.ManifestHash)
		}
		out.ContractResults[name] = cc
	}

	return out, nil
}

// VerifyChainIdentityFailClosed runs VerifyChainIdentity and converts any
// mismatch into an error suitable for a fatal (BLOCKED) decision.
// Returns nil if everything passes, otherwise an error describing each failure.
func (c *Client) VerifyChainIdentityFailClosed(ctx context.Context, m *DeploymentManifest) error {
	chk, err := c.VerifyChainIdentity(ctx, m)
	if err != nil {
		return fmt.Errorf("chain manifest identity check failed: %w", err)
	}

	var problems []string
	if !chk.ChainIDOK {
		problems = append(problems, fmt.Sprintf("chain_id mismatch (manifest=%d)", m.ChainID))
	}
	if !chk.GenesisHashOK {
		problems = append(problems, fmt.Sprintf("genesis_hash mismatch (manifest=%s)", m.GenesisHash))
	}
	for name, cc := range chk.ContractResults {
		if !cc.AddressSet {
			problems = append(problems, fmt.Sprintf("contract %s: manifest address empty", name))
			continue
		}
		if cc.CodeError != "" {
			// RM2-00A classification: RPC error / JSON-null is NOT "no code".
			// Report BLOCKED_RPC_ERROR / BLOCKED_INDETERMINATE distinctly so a
			// bad node or unavailable world state is not misdiagnosed as a
			// missing/removed contract.
			problems = append(problems, fmt.Sprintf("contract %s: code unavailable (BLOCKED_INDETERMINATE): %s", name, cc.CodeError))
			continue
		}
		if !cc.HasCode {
			problems = append(problems, fmt.Sprintf("contract %s: no code (eth_getCode = 0x, CONTRACT_CODE_MISSING)", name))
			continue
		}
		if !cc.RuntimeHashOK {
			problems = append(problems, fmt.Sprintf("contract %s: runtime_code_hash mismatch (manifest=%s onchain=%s)", name, cc.ManifestHash, cc.RecomputedHash))
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("chain/contract identity mismatch (BLOCKED):\n- %s", strings.Join(problems, "\n- "))
	}
	return nil
}

// stripUTF8BOM removes a leading UTF-8 byte-order mark (EF BB BF) if present.
func stripUTF8BOM(b []byte) []byte {
	if len(b) >= 3 && b[0] == 0xEF && b[1] == 0xBB && b[2] == 0xBF {
		return b[3:]
	}
	return b
}
