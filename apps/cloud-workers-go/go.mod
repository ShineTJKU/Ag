module aegisdrive/cloud-workers-go

go 1.24

require github.com/go-sql-driver/mysql v1.9.2

require (
	aegisdrive/evidencev29 v0.0.0-00010101000000-000000000000
	golang.org/x/crypto v0.37.0
)

require (
	filippo.io/edwards25519 v1.1.0 // indirect
	golang.org/x/sys v0.32.0 // indirect
)

// Local workspace package: evidencev29 is an in-repo module (G4 GAP-1
// production wiring host). Required so the deposition adapter can import
// VerifyAnchorProvenance / SettleTrusted / ChainReader without publishing.
replace aegisdrive/evidencev29 => ../../packages/evidencev29
