module aegisdrive/aegistrust-gateway

go 1.24

require (
	aegisdrive/authorityprotocol v0.0.0
	modernc.org/sqlite v1.46.1
)

replace aegisdrive/authorityprotocol => ../../packages/authorityprotocol

replace aegisdrive/canonical => ../../packages/canonical
