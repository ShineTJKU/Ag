package besu

import (
	"context"
	"fmt"
	"log/slog"
	"math/big"
)

// Registry provides high-level methods for interacting with all AegisDrive
// on-chain registry contracts. Each method encodes the ABI call, sends it
// to the appropriate contract, and returns the transaction receipt.
type Registry struct {
	client          *Client
	RoleCheckErrors []string // role names that failed hasRole check during EnsureRoles
}

// NewRegistry creates a new Registry client wrapping the given Besu client.
func NewRegistry(client *Client) *Registry {
	return &Registry{client: client}
}

// RoleCheckFailed returns true if any role check failed during EnsureRoles.
func (r *Registry) RoleCheckFailed() bool {
	return len(r.RoleCheckErrors) > 0
}

// GetRoleCheckErrors returns the list of role check failure messages.
func (r *Registry) GetRoleCheckErrors() []string {
	return r.RoleCheckErrors
}

// Client returns the underlying Besu client.
func (r *Registry) Client() *Client { return r.client }

// VerifyContracts checks that every known contract address has deployed code
// on the connected chain. Returns a map of address → true/false.
// Addresses with no code (0x) indicate the contract was not deployed or the
// chain was reset without re-deploying governance contracts.
func (r *Registry) VerifyContracts(ctx context.Context) map[string]bool {
	results := make(map[string]bool, len(ContractNames))
	for name, addr := range ContractNames {
		code, err := r.client.GetCode(ctx, addr)
		if err != nil {
			slog.Warn("besu: eth_getCode failed", "contract", name, "address", addr, "error", err)
			results[name] = false
			continue
		}
		hasCode := code != "" && code != "0x" && code != "0x0"
		results[name] = hasCode
		if !hasCode {
			slog.Error("besu: contract address has NO code — chain may need re-deployment",
				"contract", name, "address", addr, "code_len", len(code))
		}
	}
	return results
}

// ---------------------------------------------------------------------------
// Role management
// ---------------------------------------------------------------------------

// EnsureRoles checks and grants all required roles on all registry contracts
// to the signer address. This is idempotent — it skips roles the signer
// already has. Should be called once at startup.
// Failed role checks are recorded in r.RoleCheckErrors for governance health reporting.
func (r *Registry) EnsureRoles(ctx context.Context) error {
	if r.client.signerAddr == "" {
		slog.Warn("besu: skipping role check — no signer key configured")
		return nil
	}

	r.RoleCheckErrors = nil // reset on each call

	for contractAddr, roles := range ContractRoles {
		for _, roleHash := range roles {
			hasRole, err := r.client.HasRole(ctx, contractAddr, roleHash, r.client.signerAddr)
			if err != nil {
				msg := fmt.Sprintf("hasRole check error on %s: %v", contractAddr, err)
				r.RoleCheckErrors = append(r.RoleCheckErrors, msg)
				slog.Warn("besu: role check failed", "contract", contractAddr, "error", err)
				continue
			}
			if hasRole {
				continue
			}

			slog.Info("besu: granting role", "contract", contractAddr, "signer", r.client.signerAddr)
			receipt, err := r.client.GrantRole(ctx, contractAddr, roleHash, r.client.signerAddr)
			if err != nil {
				msg := fmt.Sprintf("grant role failed on %s: %v", contractAddr, err)
				r.RoleCheckErrors = append(r.RoleCheckErrors, msg)
				slog.Error("besu: grant role failed", "contract", contractAddr, "error", err)
				continue
			}
			if receipt.Status == "0x0" {
				msg := fmt.Sprintf("grant role reverted on %s (tx %s)", contractAddr, receipt.Hash)
				r.RoleCheckErrors = append(r.RoleCheckErrors, msg)
				slog.Error("besu: grant role reverted", "contract", contractAddr, "tx", receipt.Hash)
				continue
			}
			slog.Info("besu: role granted", "contract", contractAddr, "tx", receipt.Hash, "block", receipt.BlockNumber)
		}
	}

	if len(r.RoleCheckErrors) > 0 {
		slog.Warn("besu: role initialization had errors", "count", len(r.RoleCheckErrors))
	}

	return nil
}

// ---------------------------------------------------------------------------
// EntityIdentityRegistry
// ---------------------------------------------------------------------------

// EntityIdentity mirrors the on-chain struct.
type EntityIdentity struct {
	EntityID       string
	EntityType     string
	PublicKeyHash  string
	PublicKeyPem   string
	Permissions    string
	ValidFrom      *big.Int
	ValidUntil     *big.Int
	Revoked        bool
	TrustScore     *big.Int
	KeyVersion     *big.Int
}

// RegisterEntity calls EntityIdentityRegistry.registerEntity().
func (r *Registry) RegisterEntity(
	ctx context.Context,
	entityID, entityType, publicKeyHash, publicKeyPem, permissions string,
	validFrom, validUntil, trustScore, keyVersion int64,
) (*TxReceipt, error) {
	args := []ABIArg{
		{Type: TypeString, Value: entityID},
		{Type: TypeString, Value: entityType},
		{Type: TypeString, Value: publicKeyHash},
		{Type: TypeString, Value: publicKeyPem},
		{Type: TypeString, Value: permissions},
		{Type: TypeUint256, Value: big.NewInt(validFrom)},
		{Type: TypeUint256, Value: big.NewInt(validUntil)},
		{Type: TypeUint256, Value: big.NewInt(trustScore)},
		{Type: TypeUint256, Value: big.NewInt(keyVersion)},
	}
	data, err := PackCall(SigRegisterEntity, args...)
	if err != nil {
		return nil, fmt.Errorf("encode registerEntity: %w", err)
	}
	return r.client.SendContractCall(ctx, AddrEntityIdentityRegistry, data, DefaultGasLimit)
}

// RevokeEntity calls EntityIdentityRegistry.revokeEntity().
func (r *Registry) RevokeEntity(ctx context.Context, entityID, reason string) (*TxReceipt, error) {
	args := []ABIArg{
		{Type: TypeString, Value: entityID},
		{Type: TypeString, Value: reason},
	}
	data, err := PackCall(SigRevokeEntity, args...)
	if err != nil {
		return nil, fmt.Errorf("encode revokeEntity: %w", err)
	}
	return r.client.SendContractCall(ctx, AddrEntityIdentityRegistry, data, DefaultGasLimit)
}

// ResolveEntity calls EntityIdentityRegistry.resolveEntity() (eth_call).
func (r *Registry) ResolveEntity(ctx context.Context, entityID string) (*EntityIdentity, error) {
	args := []ABIArg{
		{Type: TypeString, Value: entityID},
	}
	data, err := PackCall(SigResolveEntity, args...)
	if err != nil {
		return nil, fmt.Errorf("encode resolveEntity: %w", err)
	}
	calldata := "0x" + bytesToHex(data)

	result, err := r.client.EthCall(ctx, AddrEntityIdentityRegistry, calldata)
	if err != nil {
		return nil, fmt.Errorf("eth_call resolveEntity: %w", err)
	}

	return decodeEntityIdentity(result)
}

// decodeEntityIdentity decodes the ABI-encoded EntityIdentity struct from an eth_call result.
// The struct has 10 fields: 5 strings (dynamic), 3 uint256, 1 bool, 1 uint256.
func decodeEntityIdentity(hexData string) (*EntityIdentity, error) {
	e := &EntityIdentity{}
	var err error

	// Head: 10 words (words 0-9), each 32 bytes.
	// Words 0-4: offsets to dynamic string data.
	// Words 5-9: static values (uint256, uint256, bool, uint256, uint256).
	e.EntityID, err = DecodeString(hexData, 0*32)
	if err != nil {
		return nil, fmt.Errorf("decode entityId: %w", err)
	}
	e.EntityType, err = DecodeString(hexData, 1*32)
	if err != nil {
		return nil, fmt.Errorf("decode entityType: %w", err)
	}
	e.PublicKeyHash, err = DecodeString(hexData, 2*32)
	if err != nil {
		return nil, fmt.Errorf("decode publicKeyHash: %w", err)
	}
	e.PublicKeyPem, err = DecodeString(hexData, 3*32)
	if err != nil {
		return nil, fmt.Errorf("decode publicKeyPem: %w", err)
	}
	e.Permissions, err = DecodeString(hexData, 4*32)
	if err != nil {
		return nil, fmt.Errorf("decode permissions: %w", err)
	}
	e.ValidFrom, err = DecodeUint256(hexData, 5*32)
	if err != nil {
		return nil, fmt.Errorf("decode validFrom: %w", err)
	}
	e.ValidUntil, err = DecodeUint256(hexData, 6*32)
	if err != nil {
		return nil, fmt.Errorf("decode validUntil: %w", err)
	}
	e.Revoked, err = DecodeBool(hexData, 7*32)
	if err != nil {
		return nil, fmt.Errorf("decode revoked: %w", err)
	}
	e.TrustScore, err = DecodeUint256(hexData, 8*32)
	if err != nil {
		return nil, fmt.Errorf("decode trustScore: %w", err)
	}
	e.KeyVersion, err = DecodeUint256(hexData, 9*32)
	if err != nil {
		return nil, fmt.Errorf("decode keyVersion: %w", err)
	}

	return e, nil
}

// ---------------------------------------------------------------------------
// FirmwareReleaseRegistry
// ---------------------------------------------------------------------------

// FirmwareRelease mirrors the on-chain struct.
type FirmwareRelease struct {
	FirmwareID       string
	Version          string
	PublisherID      string
	ManifestHash     string
	PackageHash      string
	MerkleRoot       string
	PackageSize      *big.Int
	ChunkSize        *big.Int
	ChunkCount       *big.Int
	MetadataURI      string
	MinInstallVer    string
	Revoked          bool
	ReleaseTime      *big.Int
}

// ReleaseFirmware calls FirmwareReleaseRegistry.releaseFirmware().
func (r *Registry) ReleaseFirmware(
	ctx context.Context,
	firmwareID, version, publisherID, manifestHash, packageHash, merkleRoot string,
	packageSize, chunkSize, chunkCount int64,
	metadataURI, minInstallVersion string,
) (*TxReceipt, error) {
	args := []ABIArg{
		{Type: TypeString, Value: firmwareID},
		{Type: TypeString, Value: version},
		{Type: TypeString, Value: publisherID},
		{Type: TypeString, Value: manifestHash},
		{Type: TypeString, Value: packageHash},
		{Type: TypeString, Value: merkleRoot},
		{Type: TypeUint256, Value: big.NewInt(packageSize)},
		{Type: TypeUint256, Value: big.NewInt(chunkSize)},
		{Type: TypeUint256, Value: big.NewInt(chunkCount)},
		{Type: TypeString, Value: metadataURI},
		{Type: TypeString, Value: minInstallVersion},
	}
	data, err := PackCall(SigReleaseFirmware, args...)
	if err != nil {
		return nil, fmt.Errorf("encode releaseFirmware: %w", err)
	}
	return r.client.SendContractCall(ctx, AddrFirmwareReleaseRegistry, data, DefaultGasLimit)
}

// RevokeRelease calls FirmwareReleaseRegistry.revokeRelease().
func (r *Registry) RevokeRelease(ctx context.Context, firmwareID, reason string) (*TxReceipt, error) {
	args := []ABIArg{
		{Type: TypeString, Value: firmwareID},
		{Type: TypeString, Value: reason},
	}
	data, err := PackCall(SigRevokeRelease, args...)
	if err != nil {
		return nil, fmt.Errorf("encode revokeRelease: %w", err)
	}
	return r.client.SendContractCall(ctx, AddrFirmwareReleaseRegistry, data, DefaultGasLimit)
}

// AttestInstall calls FirmwareReleaseRegistry.attestInstall().
func (r *Registry) AttestInstall(
	ctx context.Context,
	attestationID, firmwareID, vehicleID, result, reason, manifestHash, packageHash string,
) (*TxReceipt, error) {
	args := []ABIArg{
		{Type: TypeString, Value: attestationID},
		{Type: TypeString, Value: firmwareID},
		{Type: TypeString, Value: vehicleID},
		{Type: TypeString, Value: result},
		{Type: TypeString, Value: reason},
		{Type: TypeString, Value: manifestHash},
		{Type: TypeString, Value: packageHash},
	}
	data, err := PackCall(SigAttestInstall, args...)
	if err != nil {
		return nil, fmt.Errorf("encode attestInstall: %w", err)
	}
	return r.client.SendContractCall(ctx, AddrFirmwareReleaseRegistry, data, DefaultGasLimit)
}

// ---------------------------------------------------------------------------
// OtaAccessGrantRegistry
// ---------------------------------------------------------------------------

// GrantAccess calls OtaAccessGrantRegistry.grantAccess().
func (r *Registry) GrantAccess(
	ctx context.Context,
	grantID, firmwareID, vehicleID string,
	validUntil int64,
) (*TxReceipt, error) {
	args := []ABIArg{
		{Type: TypeString, Value: grantID},
		{Type: TypeString, Value: firmwareID},
		{Type: TypeString, Value: vehicleID},
		{Type: TypeUint256, Value: big.NewInt(validUntil)},
	}
	data, err := PackCall(SigGrantAccess, args...)
	if err != nil {
		return nil, fmt.Errorf("encode grantAccess: %w", err)
	}
	return r.client.SendContractCall(ctx, AddrOtaAccessGrantRegistry, data, DefaultGasLimit)
}

// RevokeAccess calls OtaAccessGrantRegistry.revokeAccess().
func (r *Registry) RevokeAccess(ctx context.Context, grantID, reason string) (*TxReceipt, error) {
	args := []ABIArg{
		{Type: TypeString, Value: grantID},
		{Type: TypeString, Value: reason},
	}
	data, err := PackCall(SigRevokeAccess, args...)
	if err != nil {
		return nil, fmt.Errorf("encode revokeAccess: %w", err)
	}
	return r.client.SendContractCall(ctx, AddrOtaAccessGrantRegistry, data, DefaultGasLimit)
}

// ---------------------------------------------------------------------------
// AuthorizationAuditRegistry
// ---------------------------------------------------------------------------

// RecordAudit calls AuthorizationAuditRegistry.recordAuthorizationAudit().
func (r *Registry) RecordAudit(
	ctx context.Context,
	auditID, subjectID, domain, action, result string,
) (*TxReceipt, error) {
	args := []ABIArg{
		{Type: TypeString, Value: auditID},
		{Type: TypeString, Value: subjectID},
		{Type: TypeString, Value: domain},
		{Type: TypeString, Value: action},
		{Type: TypeString, Value: result},
	}
	data, err := PackCall(SigRecordAudit, args...)
	if err != nil {
		return nil, fmt.Errorf("encode recordAuthorizationAudit: %w", err)
	}
	return r.client.SendContractCall(ctx, AddrAuthorizationAuditRegistry, data, DefaultGasLimit)
}

// ---------------------------------------------------------------------------
// DigitalKeyRegistry
// ---------------------------------------------------------------------------

// IssueKey calls DigitalKeyRegistry.issueKey().
func (r *Registry) IssueKey(
	ctx context.Context,
	keyID, vehicleID, ownerID, granteeID, permission, publicKey string,
	validFrom, validUntil int64,
) (*TxReceipt, error) {
	args := []ABIArg{
		{Type: TypeString, Value: keyID},
		{Type: TypeString, Value: vehicleID},
		{Type: TypeString, Value: ownerID},
		{Type: TypeString, Value: granteeID},
		{Type: TypeString, Value: permission},
		{Type: TypeString, Value: publicKey},
		{Type: TypeUint256, Value: big.NewInt(validFrom)},
		{Type: TypeUint256, Value: big.NewInt(validUntil)},
	}
	data, err := PackCall(SigIssueKey, args...)
	if err != nil {
		return nil, fmt.Errorf("encode issueKey: %w", err)
	}
	return r.client.SendContractCall(ctx, AddrDigitalKeyRegistry, data, DefaultGasLimit)
}

// RevokeKey calls DigitalKeyRegistry.revokeKey().
func (r *Registry) RevokeKey(ctx context.Context, keyID, reason string) (*TxReceipt, error) {
	args := []ABIArg{
		{Type: TypeString, Value: keyID},
		{Type: TypeString, Value: reason},
	}
	data, err := PackCall(SigRevokeKey, args...)
	if err != nil {
		return nil, fmt.Errorf("encode revokeKey: %w", err)
	}
	return r.client.SendContractCall(ctx, AddrDigitalKeyRegistry, data, DefaultGasLimit)
}

// ---------------------------------------------------------------------------
// V2XTrustRegistry
// ---------------------------------------------------------------------------

// RegisterV2XEntity calls V2XTrustRegistry.registerEntity().
func (r *Registry) RegisterV2XEntity(
	ctx context.Context,
	entityID, entityType, publicKey string,
) (*TxReceipt, error) {
	args := []ABIArg{
		{Type: TypeString, Value: entityID},
		{Type: TypeString, Value: entityType},
		{Type: TypeString, Value: publicKey},
	}
	data, err := PackCall(SigRegisterV2XEntity, args...)
	if err != nil {
		return nil, fmt.Errorf("encode registerV2XEntity: %w", err)
	}
	return r.client.SendContractCall(ctx, AddrV2XTrustRegistry, data, DefaultGasLimit)
}

// RevokeV2XEntity calls V2XTrustRegistry.revokeEntity().
func (r *Registry) RevokeV2XEntity(ctx context.Context, entityID, reason string) (*TxReceipt, error) {
	args := []ABIArg{
		{Type: TypeString, Value: entityID},
		{Type: TypeString, Value: reason},
	}
	data, err := PackCall(SigRevokeV2XEntity, args...)
	if err != nil {
		return nil, fmt.Errorf("encode revokeV2XEntity: %w", err)
	}
	return r.client.SendContractCall(ctx, AddrV2XTrustRegistry, data, DefaultGasLimit)
}

// UpdateReputation calls V2XTrustRegistry.updateReputation().
func (r *Registry) UpdateReputation(ctx context.Context, entityID string, reputation int64) (*TxReceipt, error) {
	args := []ABIArg{
		{Type: TypeString, Value: entityID},
		{Type: TypeUint256, Value: big.NewInt(reputation)},
	}
	data, err := PackCall(SigUpdateReputation, args...)
	if err != nil {
		return nil, fmt.Errorf("encode updateReputation: %w", err)
	}
	return r.client.SendContractCall(ctx, AddrV2XTrustRegistry, data, DefaultGasLimit)
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func bytesToHex(b []byte) string {
	const hexChars = "0123456789abcdef"
	result := make([]byte, len(b)*2)
	for i, v := range b {
		result[i*2] = hexChars[v>>4]
		result[i*2+1] = hexChars[v&0x0f]
	}
	return string(result)
}
