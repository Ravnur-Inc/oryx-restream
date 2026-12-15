module platform

go 1.18

// Enable hybrid post-quantum TLS key exchange (X25519MLKEM768). The go 1.18
// line above otherwise keeps Go's pre-1.24 default tlsmlkem=0, which drops
// ML-KEM from the default curve preferences. See RAVNUR-CHANGES.md 2026-12-15.
godebug tlsmlkem=1

require (
	github.com/go-redis/redis/v8 v8.11.5
	github.com/golang-jwt/jwt/v4 v4.5.2
	github.com/google/uuid v1.6.0
	github.com/joho/godotenv v1.5.1
	github.com/ossrs/go-oryx-lib v0.0.10
)

require (
	github.com/cespare/xxhash/v2 v2.1.2 // indirect
	github.com/dgryski/go-rendezvous v0.0.0-20200823014737-9f7001d12a5f // indirect
)
