module aegisdrive/cloud-api-go

go 1.24

require (
	aegisdrive/protocol v0.0.0
	aegisdrive/authorityprotocol v0.0.0
	aegisdrive/canonical v0.0.0
	aegisdrive/trustevents v0.0.0
	github.com/go-chi/chi/v5 v5.2.1
	github.com/go-sql-driver/mysql v1.9.2
	github.com/golang-jwt/jwt/v5 v5.2.2
	github.com/google/uuid v1.6.0
	github.com/minio/minio-go/v7 v7.0.89
	golang.org/x/crypto v0.37.0
)

require (
	filippo.io/edwards25519 v1.1.0 // indirect
	github.com/davecgh/go-spew v1.1.1 // indirect
	github.com/dustin/go-humanize v1.0.1 // indirect
	github.com/go-ini/ini v1.67.0 // indirect
	github.com/goccy/go-json v0.10.5 // indirect
	github.com/klauspost/compress v1.18.0 // indirect
	github.com/klauspost/cpuid/v2 v2.2.10 // indirect
	github.com/minio/crc64nvme v1.0.1 // indirect
	github.com/minio/md5-simd v1.1.2 // indirect
	github.com/pmezard/go-difflib v1.0.0 // indirect
	github.com/rs/xid v1.6.0 // indirect
	golang.org/x/net v0.37.0 // indirect
	golang.org/x/sys v0.32.0 // indirect
	golang.org/x/text v0.24.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

replace aegisdrive/protocol => ../../packages/protocol
replace aegisdrive/canonical => ../../packages/canonical

replace aegisdrive/authorityprotocol => ../../packages/authorityprotocol

replace aegisdrive/trustevents => ../../packages/trustevents

