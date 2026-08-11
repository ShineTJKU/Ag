package config

import "time"

// ---- G4-PROJECTION production wiring (FIX-PROJECTION-01 FIND-1) ----
// The projection worker owns the ingress + query entry points that close the
// audit gap "internal/projection has no production caller". Fields mirror the
// two source modes (archived evidence vs live Besu) and the query server.
type ProjectionConfig struct {
	// SourceMode: "archived" (committed archive JSON) or "besu" (live RPC).
	SourceMode string
	// ArchivePath: path to archive JSON when SourceMode == "archived".
	ArchivePath string
	// Contract: contract address to poll when SourceMode == "besu".
	Contract string
	// FromBlock: block to start a fresh Besu scan from.
	FromBlock uint64
	// FinalityDepth: blocks a log's block must be buried (QBFT).
	FinalityDepth uint64
	// BlockWindow: eth_getLogs pagination window.
	BlockWindow uint64
	// Topic0: optional event signature topic filter for Besu polling.
	Topic0 string
	// QueryAddr: listen address for the ReadDerivedState HTTP endpoint.
	QueryAddr string
	// CursorName: projection cursor name (default source name).
	CursorName string
	// GovernanceInterval: how often the RM2-11 governance read model is
	// re-materialised from the canonical authoritative tables (default 30s;
	// zero disables the periodic sweep, keeping the startup sweep).
	GovernanceInterval time.Duration
}
