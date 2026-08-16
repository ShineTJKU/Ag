module aegisdrive/trusted-gateway-v3

go 1.24.0

toolchain go1.24.13

require (
	aegisdrive/authorityprotocol v0.0.0
	aegisdrive/canonical v0.0.0
	github.com/eclipse/paho.mqtt.golang v1.4.3
)

require (
	github.com/gorilla/websocket v1.5.0 // indirect
	golang.org/x/net v0.8.0 // indirect
	golang.org/x/sync v0.1.0 // indirect
)

replace aegisdrive/authorityprotocol => ../../packages/authorityprotocol

replace aegisdrive/canonical => ../../packages/canonical
