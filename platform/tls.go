// Copyright (c) 2026 Ravnur
//
// SPDX-License-Identifier: MIT
package main

import (
	"crypto/tls"
	"net/http"
)

// httpsCipherSuites is the TLS 1.2 cipher-suite allow-list for the HTTPS
// management listener (HTTPS_LISTEN, container port 2443). Only ephemeral ECDHE
// key exchange with AEAD ciphers (AES-GCM, ChaCha20-Poly1305) is permitted, which
// excludes CBC, SHA-1 MACs, static-RSA key exchange, RC4 and 3DES. Both ECDSA and
// RSA variants are listed so either certificate type keeps working.
//
// TLS 1.3 suites are not configurable in Go and are always the secure AEAD set.
var httpsCipherSuites = []uint16{
	tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256,
	tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
	tls.TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384,
	tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
	tls.TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256,
	tls.TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305_SHA256,
}

// newHTTPSTLSConfig returns the hardened TLS policy for the HTTPS listener:
// TLS 1.2 minimum (SSL 3.0, TLS 1.0 and TLS 1.1 rejected), TLS 1.3 allowed, and
// the AEAD-only TLS 1.2 suites above.
//
// The policy is explicit on purpose. Go's server-side defaults depend on both
// the compiler version and the `go` line in go.mod (GODEBUG tls10server,
// tlsrsakex, tls3des); before this change the listener relied on them and
// accepted TLS 1.0/1.1 with CBC-SHA1 suites.
//
// getCertificate is called on every handshake, so certificate reloads (certbot
// renewal, manual SSL upload, self-signed generation) swap the certificate
// without ever rebuilding this config. Anyone adding GetConfigForClient later
// must return a config derived from this one, or the policy is bypassed.
//
// CurvePreferences is deliberately left unset, so the key-exchange groups are
// Go's defaults. With `godebug tlsmlkem=1` in go.mod that list starts with the
// hybrid post-quantum X25519MLKEM768 (TLS 1.3 only), then X25519, P-256 and
// P-384 for classical clients. Do not pin a list here: it would freeze the groups
// and lose whatever later Go releases add. Without that godebug line, the go 1.18
// line in go.mod keeps tlsmlkem=0, and PQ-only clients get handshake_failure
// (alert 40). TestHTTPSTLS_PostQuantumKeyExchange guards this.
func newHTTPSTLSConfig(getCertificate func(*tls.ClientHelloInfo) (*tls.Certificate, error)) *tls.Config {
	return &tls.Config{
		MinVersion:     tls.VersionTLS12,
		CipherSuites:   httpsCipherSuites,
		GetCertificate: getCertificate,
	}
}

// newHTTPSServer builds the HTTPS management server. It serves whatever
// certificate the CertManager currently holds, under the hardened TLS policy.
func newHTTPSServer(addr string, handler http.Handler, cm *CertManager) *http.Server {
	return &http.Server{
		Addr:    addr,
		Handler: handler,
		TLSConfig: newHTTPSTLSConfig(func(*tls.ClientHelloInfo) (*tls.Certificate, error) {
			return cm.httpsCertificate, nil
		}),
	}
}
