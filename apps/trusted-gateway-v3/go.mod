module aegisdrive/trusted-gateway-v3

go 1.24.0

toolchain go1.24.13

require (
	aegisdrive/authorityprotocol v0.0.0
	aegisdrive/canonical v0.0.0
)

replace aegisdrive/authorityprotocol => ../../packages/authorityprotocol

replace aegisdrive/canonical => ../../packages/canonical
