package canonical

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// Canonical encoding profile identifier (registry/schema-registry.yaml).
const CanonicalEncodingProfile = "AEGIS-DETERMINISTIC-CBOR-V1"

// Envelope hash algorithm id (registry/crypto-registry.yaml).
const (
	AlgoSHA256 = 1 // SHA-256, family HASH, CANONICAL_HASH
)

// Registered object types from registry/schema-registry.yaml (version 1).
const (
	TypeLegitimacyProfile       = "LegitimacyProfile"
	TypeTrustEvent              = "TrustEvent"
	TypeTrustDecisionSnapshot   = "TrustDecisionSnapshot"
	TypeRealtimeV2XMessageRecord = "RealtimeV2XMessageRecord"
	TypeOfflineAccessLease      = "OfflineAccessLease"
	TypeUpgradePermit           = "UpgradePermit"
)

// RegistryEntry mirrors registry/schema-registry.yaml schema entries.
type RegistryEntry struct {
	ObjectType    string
	SchemaVersion uint32
	Compatibility string
}

// SchemaRegistry holds the canonical set of registered object schemas.
type SchemaRegistry struct {
	entries map[string]RegistryEntry
}

// GlobalSchemaRegistry returns the registry populated from the frozen
// schema-registry.yaml (status DRAFT). It is the single source of truth for
// WP1. New object types require a governance decision before addition.
func GlobalSchemaRegistry() *SchemaRegistry {
	return &SchemaRegistry{entries: map[string]RegistryEntry{
		TypeLegitimacyProfile:        {ObjectType: TypeLegitimacyProfile, SchemaVersion: 1, Compatibility: "BREAKING_FROM_LEGACY"},
		TypeTrustEvent:               {ObjectType: TypeTrustEvent, SchemaVersion: 1, Compatibility: "NEW"},
		TypeTrustDecisionSnapshot:    {ObjectType: TypeTrustDecisionSnapshot, SchemaVersion: 1, Compatibility: "NEW"},
		TypeRealtimeV2XMessageRecord: {ObjectType: TypeRealtimeV2XMessageRecord, SchemaVersion: 1, Compatibility: "REPLACES_V2X_MESSAGE_TRUST_OPERATION"},
		TypeOfflineAccessLease:       {ObjectType: TypeOfflineAccessLease, SchemaVersion: 1, Compatibility: "NEW"},
		TypeUpgradePermit:            {ObjectType: TypeUpgradePermit, SchemaVersion: 1, Compatibility: "ADAPTER_REQUIRED"},
	}}
}

// Lookup returns the registry entry for objectType, or an error if the object
// type is not registered (fail-closed).
func (r *SchemaRegistry) Lookup(objectType string) (RegistryEntry, error) {
	e, ok := r.entries[objectType]
	if !ok {
		return RegistryEntry{}, fmt.Errorf("canonical: schema object_type %q not registered", objectType)
	}
	return e, nil
}

// SchemaIDDerivation defines how the 32-byte schema_id is derived for an object
// type + version. It is stable across languages.
//
//	schema_id = SHA256( profile || '\x00' || object_type || '\x00' || be32(version) )
//
// where profile is the canonical encoding profile string. This makes the
// schema identity platform-independent (Go / Python / Solidity / C++).
func SchemaIDDerivation(objectType string, version uint32) ([]byte, error) {
	if _, err := GlobalSchemaRegistry().Lookup(objectType); err != nil {
		return nil, err
	}
	h := sha256.New()
	h.Write([]byte(CanonicalEncodingProfile))
	h.Write([]byte{0x00})
	h.Write([]byte(objectType))
	h.Write([]byte{0x00})
	h.Write([]byte{byte(version >> 24), byte(version >> 16), byte(version >> 8), byte(version)})
	return h.Sum(nil), nil
}

// SchemaIDHex returns schema_id as a 0x-prefixed hex string.
func SchemaIDHex(objectType string, version uint32) (string, error) {
	b, err := SchemaIDDerivation(objectType, version)
	if err != nil {
		return "", err
	}
	return "0x" + hex.EncodeToString(b), nil
}

// CheckEnum validates a value against a fixed integer enum mapping and returns
// its canonical integer. Unknown values are rejected (V-CANON-004).
func CheckEnum(enumName string, value string) (uint32, error) {
	m, ok := enumMaps[enumName]
	if !ok {
		return 0, fmt.Errorf("canonical: unknown enum %q", enumName)
	}
	v, ok := m[value]
	if !ok {
		return 0, fmt.Errorf("canonical: enum %s has no mapping for %q (rejected)", enumName, value)
	}
	return v, nil
}

// EnumMap returns the int mapping for an enum name.
func EnumMap(enumName string) (map[string]uint32, bool) {
	m, ok := enumMaps[enumName]
	return m, ok
}

// enumMaps is the frozen fixed integer mapping for every enum used by the
// registered schemas. Integer values never change once the registry freezes.
var enumMaps = map[string]map[string]uint32{
	"severity": {"INFO": 1, "LOW": 2, "MEDIUM": 3, "HIGH": 4, "CRITICAL": 5},
	"status": {
		"PROVISIONAL": 1, "VALIDATED": 2, "FINALIZED": 3,
		"REJECTED": 4, "REVERSED": 5,
	},
	"decision": {
		"ALLOW": 1, "ALLOW_WITH_LIMITS": 2, "REQUIRE_STEP_UP": 3,
		"REQUIRE_MULTI_DOMAIN_APPROVAL": 4, "DENY": 5, "FREEZE": 6,
	},
	"direction": {"SENT": 1, "RECEIVED": 2},
	"confidence": {"LOW": 1, "MEDIUM": 2, "HIGH": 3},
	"legitimacyStatus": {
		"UNVERIFIED": 1, "ELIGIBLE": 2, "CONDITIONAL": 3, "SUSPENDED": 4,
		"REVOKED": 5, "EXPIRED": 6, "DISPUTED": 7, "CLOSED": 8,
	},
}

var _ = bytes.MinRead
