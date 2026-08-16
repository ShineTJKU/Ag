module aegisdrive/cloud-workers-go

go 1.24

require github.com/go-sql-driver/mysql v1.9.2

require (
	aegisdrive/canonical v0.0.0
	aegisdrive/evidencev29 v0.0.0-00010101000000-000000000000
	aegisdrive/otaupgrade v0.0.0-00010101000000-000000000000
	aegisdrive/protocol v0.0.0
	aegisdrive/trust v0.0.0
	aegisdrive/trustevents v0.0.0
	github.com/eclipse/paho.mqtt.golang v1.4.3
	github.com/zeebo/blake3 v0.2.4
	golang.org/x/crypto v0.37.0
)

require (
	filippo.io/edwards25519 v1.1.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/gorilla/websocket v1.5.0 // indirect
	github.com/klauspost/cpuid/v2 v2.0.12 // indirect
	golang.org/x/net v0.21.0 // indirect
	golang.org/x/sync v0.1.0 // indirect
	golang.org/x/sys v0.32.0 // indirect
)

// Local workspace packages (G4 GAP-1 + G3-WIRING production wiring hosts).
// evidencev29: required so the deposition adapter can import
//   VerifyAnchorProvenance / SettleTrusted / ChainReader without publishing.
// otaupgrade: required so the authorityruntime UpgradePort adapter can forward
//   the section20 OTA gates (VerifyAcceptPreconditions /
//   VerifyPreFirstIrreversibleStep) to the single-source spec library (DEG-1
//   elimination, G3-WIRING). otaupgrade transitively requires trust/canonical,
//   which have nodot module paths so the main module must replace them too.
replace aegisdrive/evidencev29 => ../../packages/evidencev29

replace aegisdrive/otaupgrade => ../../packages/otaupgrade

replace aegisdrive/trust => ../../packages/trust

replace aegisdrive/trustevents => ../../packages/trustevents

replace aegisdrive/protocol => ../../packages/protocol

replace aegisdrive/canonical => ../../packages/canonical
