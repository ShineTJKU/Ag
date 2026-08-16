package besu

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"log/slog"
	"os"
	"path/filepath"
)

func mustHexDecode(s string) []byte {
	b, err := hex.DecodeString(s)
	if err != nil {
		log.Fatalf("invalid hex constant: %v", err)
	}
	return b
}

// CanonicalContractAddresses is the frozen canonical contract address set for
// chain instance 20261209 (genesis 0xd39b74dc...). This is the CURRENT
// CANONICAL DEPLOYMENT (deployment id "2026-08-15T14:31:03Z", deployer
// 0xb415faf4139fa65032dff3482cfda7cabc42e15f, blocks 6689-6719, 15/15
// eth_getCode verified). Runtime V1: these are the ONLY addresses the API
// exposes; historical deployments are NOT runtime authority.
//
// AegisDrive Runtime Deployment V1 freezes this 15-contract set as the single
// canonical inventory. Loading deploy/contracts/deployment-manifest.json (or
// configs/chain/contract_addresses.besu.json) applies the manifest addresses;
// these compiled values are the fail-closed fallback that must never silently
// diverge from the frozen manifest.
var (
	AddrEntityIdentityRegistry        = "0xcc918b885bc108f83a80ddcc0265d52974e62535"
	AddrFirmwareReleaseRegistry       = "0x05df8153f504d987bdd527b0c9ba30a9c581dc93"
	AddrOtaAccessGrantRegistry        = "0xb564c1492ced5101f52c03a2a3c3b013b85eddc2"
	AddrDigitalKeyRegistry            = "0x820f75900d4a14bb76faaa01e492c18fead4e65e"
	AddrDigitalKeyAccessEvidenceReg   = "0x9c464df3e765d07df8c8643857fe429e70bb19cb"
	AddrV2XTrustRegistry              = "0xf497fea54514840ea775c3189b22d7562528d7c4"
	AddrV2XEventEvidenceRegistry      = "0x2ee8d9e6be484ff4dec21bae6d3c37d8d09b5bf8"
	AddrGatewayEvidenceAnchorReg      = "0x23c294a664e79e9024a5a89d7282757225d4d221"
	AddrAuthorizationAuditRegistry    = "0x5a9b35ce7e9281ec919e68845596d703c246f117"
	AddrEventAuditLog                 = "0xb642068114916da4fb151e48d9cd0dce07f983d1"
	AddrKeyStateCheckpointRegistry    = "0xfe608f9872616e9b66e6b7906e515a894fd51348"
	AddrTrustGovernanceRegistry       = "0xe21e08d8fb4f5471f67226031f8e9993c5f7765e"
	AddrDigitalKeyGovernanceRegistry  = "0xff5c3cf6840f0ee59c7d623751677c8acf7c31c4"
	AddrIdentityLifecycleRegistry     = "0x00d02b87e9a57bb200406c7ec87a5a46cadc4cdb"
	AddrContractUpgradeProposal       = "0x7bc7615f3c97d2456ea6191ec23ce30d44325d61"
)

// CanonicalContractNames is the frozen order of the 15 canonical contracts.
// It is the single source for "expected contract set" checks (startup preflight
// requires the loaded manifest to contain exactly this set, no more, no less).
var CanonicalContractNames = []string{
	"EntityIdentityRegistry",
	"FirmwareReleaseRegistry",
	"OtaAccessGrantRegistry",
	"DigitalKeyRegistry",
	"DigitalKeyAccessEvidenceRegistry",
	"V2XTrustRegistry",
	"V2XEventEvidenceRegistry",
	"GatewayEvidenceAnchorRegistry",
	"AuthorizationAuditRegistry",
	"EventAuditLog",
	"KeyStateCheckpointRegistry",
	"TrustGovernanceRegistry",
	"DigitalKeyGovernanceRegistry",
	"IdentityLifecycleRegistry",
	"ContractUpgradeProposal",
}

// ContractNames maps contract names to their addresses. Runtime V1: this is
// the canonical 15-contract inventory — the SAME set served by
// /api/v1/chain/contracts and verified by the startup preflight. It is
// populated from the frozen manifest at startup; the compiled values above are
// the fail-closed fallback.
var ContractNames = map[string]string{
	"EntityIdentityRegistry":           AddrEntityIdentityRegistry,
	"FirmwareReleaseRegistry":          AddrFirmwareReleaseRegistry,
	"OtaAccessGrantRegistry":           AddrOtaAccessGrantRegistry,
	"DigitalKeyRegistry":               AddrDigitalKeyRegistry,
	"DigitalKeyAccessEvidenceRegistry": AddrDigitalKeyAccessEvidenceReg,
	"V2XTrustRegistry":                 AddrV2XTrustRegistry,
	"V2XEventEvidenceRegistry":         AddrV2XEventEvidenceRegistry,
	"GatewayEvidenceAnchorRegistry":    AddrGatewayEvidenceAnchorReg,
	"AuthorizationAuditRegistry":       AddrAuthorizationAuditRegistry,
	"EventAuditLog":                    AddrEventAuditLog,
	"KeyStateCheckpointRegistry":       AddrKeyStateCheckpointRegistry,
	"TrustGovernanceRegistry":          AddrTrustGovernanceRegistry,
	"DigitalKeyGovernanceRegistry":     AddrDigitalKeyGovernanceRegistry,
	"IdentityLifecycleRegistry":        AddrIdentityLifecycleRegistry,
	"ContractUpgradeProposal":          AddrContractUpgradeProposal,
}

type contractAddressFile struct {
	Contracts map[string]string `json:"contracts"`

	EntityIdentityRegistry           string `json:"EntityIdentityRegistry"`
	FirmwareReleaseRegistry          string `json:"FirmwareReleaseRegistry"`
	OtaAccessGrantRegistry           string `json:"OtaAccessGrantRegistry"`
	DigitalKeyRegistry               string `json:"DigitalKeyRegistry"`
	DigitalKeyAccessEvidenceRegistry string `json:"DigitalKeyAccessEvidenceRegistry"`
	V2XTrustRegistry                 string `json:"V2XTrustRegistry"`
	V2XEventEvidenceRegistry         string `json:"V2XEventEvidenceRegistry"`
	GatewayEvidenceAnchorRegistry    string `json:"GatewayEvidenceAnchorRegistry"`
	AuthorizationAuditRegistry       string `json:"AuthorizationAuditRegistry"`
	EventAuditLog                    string `json:"EventAuditLog"`
	KeyStateCheckpointRegistry       string `json:"KeyStateCheckpointRegistry"`
	TrustGovernanceRegistry          string `json:"TrustGovernanceRegistry"`
	DigitalKeyGovernanceRegistry     string `json:"DigitalKeyGovernanceRegistry"`
	IdentityLifecycleRegistry        string `json:"IdentityLifecycleRegistry"`
	ContractUpgradeProposal          string `json:"ContractUpgradeProposal"`
}

// LoadContractAddresses loads the current deployed Besu contract addresses
// from JSON generated by contracts/scripts/deploy_besu.js. This prevents a
// stale Go binary from checking old addresses after a Besu volume reset or
// contract redeploy. If no file is found, the compiled fallback addresses stay
// in place so tests and source-only snapshots still start.
func LoadContractAddresses(paths ...string) error {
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
			return fmt.Errorf("read contract addresses %s: %w", path, err)
		}
		var parsed contractAddressFile
		if err := json.Unmarshal(data, &parsed); err != nil {
			return fmt.Errorf("parse contract addresses %s: %w", path, err)
		}
		addresses := parsed.addresses()
		for _, name := range contractAddressNames() {
			if addresses[name] == "" {
				return fmt.Errorf("contract addresses %s missing %s", path, name)
			}
		}
		applyContractAddresses(addresses)
		slog.Info("besu: loaded contract addresses", "path", path, "count", len(ContractNames))
		return nil
	}
	if os.Getenv("AEGIS_REQUIRE_CONTRACT_ADDRESSES") == "true" {
		return fmt.Errorf("contract address file not found in required paths: %v", paths)
	}
	slog.Warn("besu: contract address file not found, using compiled fallback addresses")
	return nil
}

func (f contractAddressFile) addresses() map[string]string {
	addresses := map[string]string{}
	for k, v := range f.Contracts {
		addresses[k] = v
	}
	fallbacks := map[string]string{
		"EntityIdentityRegistry":           f.EntityIdentityRegistry,
		"FirmwareReleaseRegistry":          f.FirmwareReleaseRegistry,
		"OtaAccessGrantRegistry":           f.OtaAccessGrantRegistry,
		"DigitalKeyRegistry":               f.DigitalKeyRegistry,
		"DigitalKeyAccessEvidenceRegistry": f.DigitalKeyAccessEvidenceRegistry,
		"V2XTrustRegistry":                 f.V2XTrustRegistry,
		"V2XEventEvidenceRegistry":         f.V2XEventEvidenceRegistry,
		"GatewayEvidenceAnchorRegistry":    f.GatewayEvidenceAnchorRegistry,
		"AuthorizationAuditRegistry":       f.AuthorizationAuditRegistry,
		"EventAuditLog":                    f.EventAuditLog,
		"KeyStateCheckpointRegistry":       f.KeyStateCheckpointRegistry,
		"TrustGovernanceRegistry":          f.TrustGovernanceRegistry,
		"DigitalKeyGovernanceRegistry":     f.DigitalKeyGovernanceRegistry,
		"IdentityLifecycleRegistry":        f.IdentityLifecycleRegistry,
		"ContractUpgradeProposal":          f.ContractUpgradeProposal,
	}
	for k, v := range fallbacks {
		if addresses[k] == "" {
			addresses[k] = v
		}
	}
	return addresses
}

func applyContractAddresses(addresses map[string]string) {
	AddrEntityIdentityRegistry = addresses["EntityIdentityRegistry"]
	AddrFirmwareReleaseRegistry = addresses["FirmwareReleaseRegistry"]
	AddrOtaAccessGrantRegistry = addresses["OtaAccessGrantRegistry"]
	AddrDigitalKeyRegistry = addresses["DigitalKeyRegistry"]
	AddrDigitalKeyAccessEvidenceReg = addresses["DigitalKeyAccessEvidenceRegistry"]
	AddrV2XTrustRegistry = addresses["V2XTrustRegistry"]
	AddrV2XEventEvidenceRegistry = addresses["V2XEventEvidenceRegistry"]
	AddrGatewayEvidenceAnchorReg = addresses["GatewayEvidenceAnchorRegistry"]
	AddrAuthorizationAuditRegistry = addresses["AuthorizationAuditRegistry"]
	AddrEventAuditLog = addresses["EventAuditLog"]
	AddrKeyStateCheckpointRegistry = addresses["KeyStateCheckpointRegistry"]
	AddrTrustGovernanceRegistry = addresses["TrustGovernanceRegistry"]
	AddrDigitalKeyGovernanceRegistry = addresses["DigitalKeyGovernanceRegistry"]
	AddrIdentityLifecycleRegistry = addresses["IdentityLifecycleRegistry"]
	AddrContractUpgradeProposal = addresses["ContractUpgradeProposal"]
	rebuildContractMaps()
}

func contractAddressNames() []string {
	// Runtime V1: the canonical set is frozen at 15 contracts. This function
	// delegates to CanonicalContractNames so the loader, the startup preflight
	// and /api/v1/chain/contracts all agree on the same single inventory.
	return CanonicalContractNames
}

func rebuildContractMaps() {
	ContractNames = map[string]string{
		"EntityIdentityRegistry":           AddrEntityIdentityRegistry,
		"FirmwareReleaseRegistry":          AddrFirmwareReleaseRegistry,
		"OtaAccessGrantRegistry":           AddrOtaAccessGrantRegistry,
		"DigitalKeyRegistry":               AddrDigitalKeyRegistry,
		"DigitalKeyAccessEvidenceRegistry": AddrDigitalKeyAccessEvidenceReg,
		"V2XTrustRegistry":                 AddrV2XTrustRegistry,
		"V2XEventEvidenceRegistry":         AddrV2XEventEvidenceRegistry,
		"GatewayEvidenceAnchorRegistry":    AddrGatewayEvidenceAnchorReg,
		"AuthorizationAuditRegistry":       AddrAuthorizationAuditRegistry,
		"EventAuditLog":                    AddrEventAuditLog,
		"KeyStateCheckpointRegistry":       AddrKeyStateCheckpointRegistry,
		"TrustGovernanceRegistry":          AddrTrustGovernanceRegistry,
		"DigitalKeyGovernanceRegistry":     AddrDigitalKeyGovernanceRegistry,
		"IdentityLifecycleRegistry":        AddrIdentityLifecycleRegistry,
		"ContractUpgradeProposal":          AddrContractUpgradeProposal,
	}
	// Role map aligned with the frozen manifest role_grants (deployer
	// 0xb415fa..., blocks 6706-6719). EnsureRoles is idempotent: roles already
	// granted on-chain are verified and skipped, so a Runtime V1 startup does
	// not issue new chain writes when the canonical deployment is intact.
	ContractRoles = map[string][][]byte{
		AddrEntityIdentityRegistry:        {RoleHashGovernance},
		AddrFirmwareReleaseRegistry:       {RoleHashOtaPublisher, RoleHashAuditor},
		AddrOtaAccessGrantRegistry:        {RoleHashGovernance},
		AddrAuthorizationAuditRegistry:    {RoleHashAnchorWriter, RoleHashAuditor},
		AddrDigitalKeyRegistry:            {RoleHashGovernance},
		AddrV2XTrustRegistry:              {RoleHashGovernance},
		AddrDigitalKeyAccessEvidenceReg:   {RoleHashAnchorWriter},
		AddrEventAuditLog:                 {RoleHashAnchorWriter},
		AddrGatewayEvidenceAnchorReg:      {RoleHashAnchorWriter},
		AddrV2XEventEvidenceRegistry:      {RoleHashAnchorWriter},
		AddrKeyStateCheckpointRegistry:    {RoleHashCheckpointWriter},
		AddrTrustGovernanceRegistry:       {RoleHashOperator},
		AddrDigitalKeyGovernanceRegistry:  {RoleHashOperator},
		AddrIdentityLifecycleRegistry:     {RoleHashOperator},
	}
}

// ---------------------------------------------------------------------------
// Method signatures (canonical Solidity signatures for ABI selector computation)
// ---------------------------------------------------------------------------

const (
	// AccessControl (inherited by all registry contracts)
	SigGrantRole  = "grantRole(bytes32,address)"
	SigHasRole    = "hasRole(bytes32,address)"
	SigRevokeRole = "revokeRole(bytes32,address)"

	// EntityIdentityRegistry
	SigRegisterEntity   = "registerEntity(string,string,string,string,string,uint256,uint256,uint256,uint256)"
	SigResolveEntity    = "resolveEntity(string)"
	SigRevokeEntity     = "revokeEntity(string,string)"
	SigRotateKey        = "rotateKey(string,string,string,uint256)"
	SigUpdateTrustScore = "updateTrustScore(string,uint256)"
	SigHasPermission    = "hasPermission(string,string)"

	// FirmwareReleaseRegistry
	SigReleaseFirmware = "releaseFirmware(string,string,string,string,string,string,uint256,uint256,uint256,string,string)"
	SigRevokeRelease   = "revokeRelease(string,string)"
	SigGetRelease      = "getRelease(string)"
	SigAttestInstall   = "attestInstall(string,string,string,string,string,string,string)"
	SigGetAttestation  = "getAttestation(string)"

	// OtaAccessGrantRegistry
	SigGrantAccess  = "grantAccess(string,string,string,uint256)"
	SigRevokeAccess = "revokeAccess(string,string)"
	SigGetGrant     = "getGrant(string)"

	// AuthorizationAuditRegistry
	SigRecordAudit    = "recordAuthorizationAudit(string,string,string,string,string)"
	SigGetAuditRecord = "getAuditRecord(string)"

	// DigitalKeyRegistry
	SigIssueKey  = "issueKey(string,string,string,string,string,string,uint256,uint256)"
	SigRevokeKey = "revokeKey(string,string)"
	SigGetKey    = "getKey(string)"

	// V2XTrustRegistry
	SigRegisterV2XEntity = "registerEntity(string,string,string)"
	SigRevokeV2XEntity   = "revokeEntity(string,string)"
	SigUpdateReputation  = "updateReputation(string,uint256)"
	SigGetV2XEntity      = "getEntity(string)"
)

// ---------------------------------------------------------------------------
// Role names and their keccak256 hashes (computed at init)
// ---------------------------------------------------------------------------

const (
	RoleNameGovernance        = "GOVERNANCE_ROLE"
	RoleNameOtaPublisher      = "OTA_PUBLISHER_ROLE"
	RoleNameAuditor           = "AUDITOR_ROLE"
	RoleNameAnchorWriter      = "ANCHOR_WRITER_ROLE"
	RoleNameCheckpointWriter  = "CHECKPOINT_WRITER_ROLE"
	RoleNameOperator          = "OPERATOR_ROLE"
)

// RoleHashGovernance is keccak256("GOVERNANCE_ROLE").
var RoleHashGovernance = mustHexDecode("71840dc4906352362b0cdaf79870196c8e42acafade72d5d5a6d59291253ceb1")

// RoleHashOtaPublisher is keccak256("OTA_PUBLISHER_ROLE").
var RoleHashOtaPublisher = mustHexDecode("eb1adaa8e78acf5b22134c9ad317895a2f17065f239f152a55ecc511e0020312")

// RoleHashAuditor is keccak256("AUDITOR_ROLE").
var RoleHashAuditor = mustHexDecode("59a1c48e5837ad7a7f3dcedcbe129bf3249ec4fbf651fd4f5e2600ead39fe2f5")

// RoleHashAnchorWriter is keccak256("ANCHOR_WRITER_ROLE").
var RoleHashAnchorWriter = mustHexDecode("643166187aa8fc6f848c79a4a271962e5d46421fc8ea97688e834ff77cdeccd1")

// RoleHashCheckpointWriter is keccak256("CHECKPOINT_WRITER_ROLE").
var RoleHashCheckpointWriter = mustHexDecode("31d96533dc3691a511f94d146ed2a60b3f44b36c3848e4baef172d8592098213")

// RoleHashOperator is keccak256("OPERATOR_ROLE").
var RoleHashOperator = mustHexDecode("97667070c54ef182b0f5858b034beac1b6f3089aa2d3188bb1e8929f4fa9b929")

// ContractRoles maps each contract address to the roles the signer needs.
var ContractRoles map[string][][]byte

func init() {
	rebuildContractMaps()
}
