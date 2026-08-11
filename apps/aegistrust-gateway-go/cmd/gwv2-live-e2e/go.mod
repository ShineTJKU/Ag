module aegisdrive/gwv2-live-e2e

go 1.24

require (
	aegisdrive/authorityprotocol v0.0.0
	aegisdrive/canonical v0.0.0
)

replace (
	aegisdrive/authorityprotocol => ../../../../packages/authorityprotocol
	aegisdrive/canonical => ../../../../packages/canonical
)
