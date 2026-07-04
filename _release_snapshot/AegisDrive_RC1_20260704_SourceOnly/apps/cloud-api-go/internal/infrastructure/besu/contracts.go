package besu

import (
	"encoding/hex"
	"log"
)

func mustHexDecode(s string) []byte {
	b, err := hex.DecodeString(s)
	if err != nil {
		log.Fatalf("invalid hex constant: %v", err)
	}
	return b
}

// Contract addresses from contract_addresses.besu.json (chainId: 20261209).
// Re-deployed 2026-07-03 after Besu volume rebuild.
// These are the immutable on-chain addresses of the deployed registry contracts.
const (
	AddrEntityIdentityRegistry       = "0xcc918b885bc108f83a80ddcc0265d52974e62535"
	AddrFirmwareReleaseRegistry      = "0x05df8153f504d987bdd527b0c9ba30a9c581dc93"
	AddrOtaAccessGrantRegistry       = "0xb564c1492ced5101f52c03a2a3c3b013b85eddc2"
	AddrDigitalKeyRegistry           = "0x820f75900d4a14bb76faaa01e492c18fead4e65e"
	AddrDigitalKeyAccessEvidenceReg  = "0x9c464df3e765d07df8c8643857fe429e70bb19cb"
	AddrV2XTrustRegistry             = "0xf497fea54514840ea775c3189b22d7562528d7c4"
	AddrV2XEventEvidenceRegistry     = "0x2ee8d9e6be484ff4dec21bae6d3c37d8d09b5bf8"
	AddrGatewayEvidenceAnchorReg     = "0x23c294a664e79e9024a5a89d7282757225d4d221"
	AddrAuthorizationAuditRegistry   = "0x5a9b35ce7e9281ec919e68845596d703c246f117"
	AddrEventAuditLog                = "0xb642068114916da4fb151e48d9cd0dce07f983d1"
)

// ContractNames maps contract names to their addresses.
var ContractNames = map[string]string{
	"EntityIdentityRegistry":              AddrEntityIdentityRegistry,
	"FirmwareReleaseRegistry":             AddrFirmwareReleaseRegistry,
	"OtaAccessGrantRegistry":              AddrOtaAccessGrantRegistry,
	"DigitalKeyRegistry":                  AddrDigitalKeyRegistry,
	"DigitalKeyAccessEvidenceRegistry":    AddrDigitalKeyAccessEvidenceReg,
	"V2XTrustRegistry":                    AddrV2XTrustRegistry,
	"V2XEventEvidenceRegistry":            AddrV2XEventEvidenceRegistry,
	"GatewayEvidenceAnchorRegistry":       AddrGatewayEvidenceAnchorReg,
	"AuthorizationAuditRegistry":          AddrAuthorizationAuditRegistry,
	"EventAuditLog":                       AddrEventAuditLog,
}

// ---------------------------------------------------------------------------
// Method signatures (canonical Solidity signatures for ABI selector computation)
// ---------------------------------------------------------------------------

const (
	// AccessControl (inherited by all registry contracts)
	SigGrantRole          = "grantRole(bytes32,address)"
	SigHasRole            = "hasRole(bytes32,address)"
	SigRevokeRole         = "revokeRole(bytes32,address)"

	// EntityIdentityRegistry
	SigRegisterEntity     = "registerEntity(string,string,string,string,string,uint256,uint256,uint256,uint256)"
	SigResolveEntity      = "resolveEntity(string)"
	SigRevokeEntity       = "revokeEntity(string,string)"
	SigRotateKey          = "rotateKey(string,string,string,uint256)"
	SigUpdateTrustScore   = "updateTrustScore(string,uint256)"
	SigHasPermission      = "hasPermission(string,string)"

	// FirmwareReleaseRegistry
	SigReleaseFirmware    = "releaseFirmware(string,string,string,string,string,string,uint256,uint256,uint256,string,string)"
	SigRevokeRelease      = "revokeRelease(string,string)"
	SigGetRelease         = "getRelease(string)"
	SigAttestInstall      = "attestInstall(string,string,string,string,string,string,string)"
	SigGetAttestation     = "getAttestation(string)"

	// OtaAccessGrantRegistry
	SigGrantAccess        = "grantAccess(string,string,string,uint256)"
	SigRevokeAccess       = "revokeAccess(string,string)"
	SigGetGrant           = "getGrant(string)"

	// AuthorizationAuditRegistry
	SigRecordAudit        = "recordAuthorizationAudit(string,string,string,string,string)"
	SigGetAuditRecord     = "getAuditRecord(string)"

	// DigitalKeyRegistry
	SigIssueKey           = "issueKey(string,string,string,string,string,string,uint256,uint256)"
	SigRevokeKey          = "revokeKey(string,string)"
	SigGetKey             = "getKey(string)"

	// V2XTrustRegistry
	SigRegisterV2XEntity  = "registerEntity(string,string,string)"
	SigRevokeV2XEntity    = "revokeEntity(string,string)"
	SigUpdateReputation   = "updateReputation(string,uint256)"
	SigGetV2XEntity       = "getEntity(string)"
)

// ---------------------------------------------------------------------------
// Role names and their keccak256 hashes (computed at init)
// ---------------------------------------------------------------------------

const (
	RoleNameGovernance      = "GOVERNANCE_ROLE"
	RoleNameOtaPublisher    = "OTA_PUBLISHER_ROLE"
	RoleNameAuditor         = "AUDITOR_ROLE"
	RoleNameAnchorWriter    = "ANCHOR_WRITER_ROLE"
)

// RoleHashGovernance is keccak256("GOVERNANCE_ROLE").
var RoleHashGovernance = mustHexDecode("71840dc4906352362b0cdaf79870196c8e42acafade72d5d5a6d59291253ceb1")

// RoleHashOtaPublisher is keccak256("OTA_PUBLISHER_ROLE").
var RoleHashOtaPublisher = mustHexDecode("eb1adaa8e78acf5b22134c9ad317895a2f17065f239f152a55ecc511e0020312")

// RoleHashAuditor is keccak256("AUDITOR_ROLE").
var RoleHashAuditor = mustHexDecode("59a1c48e5837ad7a7f3dcedcbe129bf3249ec4fbf651fd4f5e2600ead39fe2f5")

// RoleHashAnchorWriter is keccak256("ANCHOR_WRITER_ROLE").
var RoleHashAnchorWriter = mustHexDecode("643166187aa8fc6f848c79a4a271962e5d46421fc8ea97688e834ff77cdeccd1")

// ContractRoles maps each contract address to the roles the signer needs.
var ContractRoles = map[string][][]byte{
	AddrEntityIdentityRegistry:     {RoleHashGovernance},
	AddrFirmwareReleaseRegistry:    {RoleHashOtaPublisher, RoleHashAuditor},
	AddrOtaAccessGrantRegistry:     {RoleHashGovernance},
	AddrAuthorizationAuditRegistry: {RoleHashAnchorWriter, RoleHashAuditor},
	AddrDigitalKeyRegistry:         {RoleHashGovernance},
	AddrV2XTrustRegistry:           {RoleHashGovernance},
}
