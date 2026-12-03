// Copyright (c) 2026 Ravnur
//
// SPDX-License-Identifier: MIT
package main

// TLS regression tests for the HTTPS management listener (HTTPS_LISTEN, 2443).
//
// Every test drives the real *http.Server built by newHTTPSServer through
// ServeTLS (what ListenAndServeTLS calls in production) and performs real
// handshakes over TCP. Each negative case is paired with a positive control:
// the same client config must first succeed against a deliberately permissive
// server, proving the client really offered the prohibited protocol/suite, so a
// rejection by the hardened server cannot pass just because the test client
// refused to try.

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"io/ioutil"
	"math/big"
	"net"
	"net/http"
	"os"
	"path"
	"strings"
	"testing"
	"time"
)

type tlsTestCert struct {
	name   string
	cert   tls.Certificate
	pool   *x509.CertPool
	isRSA  bool
	keyPEM []byte
	crtPEM []byte
}

func newTLSTestCert(t *testing.T, isRSA bool) *tlsTestCert {
	t.Helper()

	var priv interface{}
	var pub interface{}
	var keyPEM []byte
	keyUsage := x509.KeyUsageDigitalSignature
	if isRSA {
		k, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			t.Fatalf("rsa key: %v", err)
		}
		priv, pub = k, &k.PublicKey
		keyPEM = pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(k)})
		// Static-RSA key exchange needs KeyEncipherment, so the permissive
		// control server can genuinely negotiate TLS_RSA_* suites.
		keyUsage |= x509.KeyUsageKeyEncipherment
	} else {
		k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			t.Fatalf("ecdsa key: %v", err)
		}
		b, err := x509.MarshalECPrivateKey(k)
		if err != nil {
			t.Fatalf("marshal ecdsa key: %v", err)
		}
		priv, pub = k, &k.PublicKey
		keyPEM = pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: b})
	}

	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(time.Now().UnixNano()),
		Subject:               pkix.Name{CommonName: "localhost"},
		DNSNames:              []string{"localhost"},
		IPAddresses:           []net.IP{net.ParseIP("127.0.0.1")},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		KeyUsage:              keyUsage | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IsCA:                  true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, pub, priv)
	if err != nil {
		t.Fatalf("create cert: %v", err)
	}
	crtPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	cert, err := tls.X509KeyPair(crtPEM, keyPEM)
	if err != nil {
		t.Fatalf("key pair: %v", err)
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatalf("parse cert: %v", err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(leaf)

	name := "ECDSA"
	if isRSA {
		name = "RSA"
	}
	return &tlsTestCert{name: name, cert: cert, pool: pool, isRSA: isRSA, keyPEM: keyPEM, crtPEM: crtPEM}
}

// startHardenedServer runs the production HTTPS server (newHTTPSServer) on a
// loopback port, serving whatever certificate cm holds.
func startHardenedServer(t *testing.T, cm *CertManager) string {
	t.Helper()
	handler := http.NewServeMux()
	handler.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})
	server := newHTTPSServer("127.0.0.1:0", handler, cm)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	go server.ServeTLS(ln, "", "")
	t.Cleanup(func() { server.Close() })
	return ln.Addr().String()
}

// startPermissiveServer is the positive control: it accepts TLS 1.0+ and every
// suite Go implements, secure or not.
func startPermissiveServer(t *testing.T, c *tlsTestCert) string {
	t.Helper()
	var all []uint16
	for _, s := range tls.CipherSuites() {
		all = append(all, s.ID)
	}
	for _, s := range tls.InsecureCipherSuites() {
		all = append(all, s.ID)
	}
	ln, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{
		Certificates: []tls.Certificate{c.cert},
		MinVersion:   tls.VersionTLS10,
		CipherSuites: all,
	})
	if err != nil {
		t.Fatalf("listen permissive: %v", err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer conn.Close()
				conn.(*tls.Conn).Handshake()
			}()
		}
	}()
	return ln.Addr().String()
}

func newHardenedCertManager(c *tlsTestCert) *CertManager {
	cm := NewCertManager()
	cert := c.cert
	cm.httpsCertificate = &cert
	return cm
}

func tlsHandshake(addr string, pool *x509.CertPool, minV, maxV uint16, suites []uint16) (tls.ConnectionState, error) {
	cfg := &tls.Config{
		RootCAs:      pool,
		ServerName:   "localhost",
		MinVersion:   minV,
		MaxVersion:   maxV,
		CipherSuites: suites,
	}
	dialer := &net.Dialer{Timeout: 5 * time.Second}
	conn, err := tls.DialWithDialer(dialer, "tcp", addr, cfg)
	if err != nil {
		return tls.ConnectionState{}, err
	}
	defer conn.Close()
	return conn.ConnectionState(), nil
}

// expectRejected asserts the control server accepts the client config and the
// hardened server rejects it with a server-sent TLS alert.
func expectRejected(t *testing.T, c *tlsTestCert, hardened, permissive string, minV, maxV uint16, suites []uint16) {
	t.Helper()
	st, err := tlsHandshake(permissive, c.pool, minV, maxV, suites)
	if err != nil {
		t.Fatalf("control: permissive server should accept this client, so the negative test is meaningful; got %v", err)
	}
	t.Logf("control negotiated %v / %v", tls.VersionName(st.Version), tls.CipherSuiteName(st.CipherSuite))

	st, err = tlsHandshake(hardened, c.pool, minV, maxV, suites)
	if err == nil {
		t.Fatalf("hardened server accepted %v / %v, want rejection",
			tls.VersionName(st.Version), tls.CipherSuiteName(st.CipherSuite))
	}
	if !strings.Contains(err.Error(), "remote error") {
		t.Fatalf("want a server-sent TLS alert, got %v", err)
	}
	t.Logf("hardened rejected: %v", err)
}

func expectAccepted(t *testing.T, c *tlsTestCert, hardened string, minV, maxV uint16, suites []uint16) tls.ConnectionState {
	t.Helper()
	st, err := tlsHandshake(hardened, c.pool, minV, maxV, suites)
	if err != nil {
		t.Fatalf("hardened server rejected a supported handshake: %v", err)
	}
	if st.Version < tls.VersionTLS12 {
		t.Fatalf("negotiated %v, want TLS 1.2+", tls.VersionName(st.Version))
	}
	if st.Version == tls.VersionTLS12 && !isApprovedSuite(st.CipherSuite) {
		t.Fatalf("negotiated non-approved suite %v", tls.CipherSuiteName(st.CipherSuite))
	}
	return st
}

func isApprovedSuite(id uint16) bool {
	for _, s := range httpsCipherSuites {
		if s == id {
			return true
		}
	}
	return false
}

// suitesForCert keeps the suites whose authentication matches the cert type.
func suitesForCert(c *tlsTestCert, ids []uint16) []uint16 {
	var out []uint16
	for _, id := range ids {
		name := tls.CipherSuiteName(id)
		if strings.Contains(name, "_ECDSA_") == !c.isRSA {
			out = append(out, id)
		}
	}
	return out
}

func forEachCert(t *testing.T, fn func(t *testing.T, c *tlsTestCert)) {
	for _, isRSA := range []bool{false, true} {
		c := newTLSTestCert(t, isRSA)
		t.Run(c.name, func(t *testing.T) { fn(t, c) })
	}
}

var cbcSHA1Suites = []uint16{
	tls.TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA,
	tls.TLS_ECDHE_ECDSA_WITH_AES_256_CBC_SHA,
	tls.TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA,
	tls.TLS_ECDHE_RSA_WITH_AES_256_CBC_SHA,
}

func TestHTTPSTLS_LegacyProtocolsRejected(t *testing.T) {
	forEachCert(t, func(t *testing.T, c *tlsTestCert) {
		hardened := startHardenedServer(t, newHardenedCertManager(c))
		permissive := startPermissiveServer(t, c)
		// TLS 1.0/1.1 have no AEAD suites; offer the CBC-SHA1 suites the
		// vulnerable build negotiated (e.g. ECDHE-ECDSA-AES128-SHA).
		suites := suitesForCert(c, cbcSHA1Suites)
		for _, v := range []uint16{tls.VersionTLS10, tls.VersionTLS11} {
			v := v
			t.Run(tls.VersionName(v), func(t *testing.T) {
				expectRejected(t, c, hardened, permissive, v, v, suites)
			})
		}
	})
}

func TestHTTPSTLS_SSL3Rejected(t *testing.T) {
	// Go's TLS client cannot speak SSL 3.0 (and no Go server can either), so a
	// raw SSL 3.0 ClientHello is written to the socket and the server must
	// answer with a protocol_version alert rather than a ServerHello.
	c := newTLSTestCert(t, false)
	hardened := startHardenedServer(t, newHardenedCertManager(c))

	conn, err := net.DialTimeout("tcp", hardened, 5*time.Second)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(5 * time.Second))

	body := []byte{0x03, 0x00} // client_version SSL 3.0
	body = append(body, make([]byte, 32)...)
	rand.Read(body[2:34])
	body = append(body, 0x00)                               // session_id length
	body = append(body, 0x00, 0x04, 0x00, 0x2f, 0x00, 0x0a) // RSA_AES_128_CBC_SHA, RSA_3DES_EDE_CBC_SHA
	body = append(body, 0x01, 0x00)                         // compression: null
	hs := append([]byte{0x01, 0x00, byte(len(body) >> 8), byte(len(body))}, body...)
	rec := append([]byte{0x16, 0x03, 0x00, byte(len(hs) >> 8), byte(len(hs))}, hs...)
	if _, err := conn.Write(rec); err != nil {
		t.Fatalf("write: %v", err)
	}

	resp := make([]byte, 7)
	n, err := conn.Read(resp)
	if n == 0 {
		t.Logf("server closed without alert: %v", err)
		return
	}
	if resp[0] == 0x16 {
		t.Fatalf("server answered an SSL 3.0 ClientHello with a handshake record: % x", resp[:n])
	}
	if resp[0] != 0x15 || n < 7 || resp[6] != 70 {
		t.Fatalf("want protocol_version(70) alert, got % x", resp[:n])
	}
}

func TestHTTPSTLS_ModernProtocolsAccepted(t *testing.T) {
	forEachCert(t, func(t *testing.T, c *tlsTestCert) {
		hardened := startHardenedServer(t, newHardenedCertManager(c))
		for _, v := range []uint16{tls.VersionTLS12, tls.VersionTLS13} {
			st := expectAccepted(t, c, hardened, v, v, nil)
			if st.Version != v {
				t.Fatalf("negotiated %v, want %v", tls.VersionName(st.Version), tls.VersionName(v))
			}
			t.Logf("%v ok: %v", tls.VersionName(v), tls.CipherSuiteName(st.CipherSuite))
		}
	})
}

func TestHTTPSTLS_ApprovedTLS12Suites(t *testing.T) {
	forEachCert(t, func(t *testing.T, c *tlsTestCert) {
		hardened := startHardenedServer(t, newHardenedCertManager(c))
		for _, id := range suitesForCert(c, httpsCipherSuites) {
			id := id
			t.Run(tls.CipherSuiteName(id), func(t *testing.T) {
				st := expectAccepted(t, c, hardened, tls.VersionTLS12, tls.VersionTLS12, []uint16{id})
				if st.CipherSuite != id {
					t.Fatalf("negotiated %v, want %v", tls.CipherSuiteName(st.CipherSuite), tls.CipherSuiteName(id))
				}
			})
		}
	})
}

func TestHTTPSTLS_CBCSHA1SuitesRejected(t *testing.T) {
	forEachCert(t, func(t *testing.T, c *tlsTestCert) {
		hardened := startHardenedServer(t, newHardenedCertManager(c))
		permissive := startPermissiveServer(t, c)
		suites := suitesForCert(c, append(append([]uint16{}, cbcSHA1Suites...),
			tls.TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA256, tls.TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA256))
		for _, id := range suites {
			id := id
			t.Run(tls.CipherSuiteName(id), func(t *testing.T) {
				expectRejected(t, c, hardened, permissive, tls.VersionTLS12, tls.VersionTLS12, []uint16{id})
			})
		}
	})
}

func TestHTTPSTLS_StaticRSAKeyExchangeRejected(t *testing.T) {
	c := newTLSTestCert(t, true) // static RSA kex is only possible with an RSA cert
	hardened := startHardenedServer(t, newHardenedCertManager(c))
	permissive := startPermissiveServer(t, c)
	for _, id := range []uint16{
		tls.TLS_RSA_WITH_AES_128_GCM_SHA256,
		tls.TLS_RSA_WITH_AES_256_GCM_SHA384,
		tls.TLS_RSA_WITH_AES_128_CBC_SHA,
		tls.TLS_RSA_WITH_AES_256_CBC_SHA,
	} {
		id := id
		t.Run(tls.CipherSuiteName(id), func(t *testing.T) {
			expectRejected(t, c, hardened, permissive, tls.VersionTLS12, tls.VersionTLS12, []uint16{id})
		})
	}
}

// TestHTTPSTLS_FullTLS12SuiteEnumeration tries every TLS 1.2 suite Go knows,
// one at a time (an in-process sslscan): exactly the approved suites for the
// cert type may succeed. Suites the client itself cannot negotiate (control
// fails) are logged and skipped, never counted as rejections.
func TestHTTPSTLS_FullTLS12SuiteEnumeration(t *testing.T) {
	forEachCert(t, func(t *testing.T, c *tlsTestCert) {
		hardened := startHardenedServer(t, newHardenedCertManager(c))
		permissive := startPermissiveServer(t, c)

		var all []*tls.CipherSuite
		all = append(all, tls.CipherSuites()...)
		all = append(all, tls.InsecureCipherSuites()...)
		var accepted []string
		for _, s := range all {
			tls12 := false
			for _, v := range s.SupportedVersions {
				if v == tls.VersionTLS12 {
					tls12 = true
				}
			}
			if !tls12 {
				continue // TLS 1.3-only suites are not configurable
			}
			suite := []uint16{s.ID}
			_, ctlErr := tlsHandshake(permissive, c.pool, tls.VersionTLS12, tls.VersionTLS12, suite)
			st, err := tlsHandshake(hardened, c.pool, tls.VersionTLS12, tls.VersionTLS12, suite)
			if err == nil {
				accepted = append(accepted, s.Name)
				if !isApprovedSuite(st.CipherSuite) {
					t.Errorf("hardened server accepted non-approved suite %v", s.Name)
				}
				continue
			}
			if ctlErr != nil {
				t.Logf("skip %v: not negotiable with a %v cert even when allowed (%v)", s.Name, c.name, ctlErr)
				continue
			}
			if isApprovedSuite(s.ID) {
				t.Errorf("hardened server rejected approved suite %v: %v", s.Name, err)
			}
		}
		if want := len(suitesForCert(c, httpsCipherSuites)); len(accepted) != want {
			t.Errorf("accepted %d suites %v, want %d", len(accepted), accepted, want)
		}
		t.Logf("%v cert, TLS 1.2 suites accepted: %v", c.name, accepted)
	})
}

func TestHTTPSTLS_HTTPSRequest(t *testing.T) {
	forEachCert(t, func(t *testing.T, c *tlsTestCert) {
		hardened := startHardenedServer(t, newHardenedCertManager(c))
		for _, v := range []uint16{tls.VersionTLS12, tls.VersionTLS13} {
			client := &http.Client{
				Timeout: 5 * time.Second,
				Transport: &http.Transport{TLSClientConfig: &tls.Config{
					RootCAs: c.pool, ServerName: "localhost", MinVersion: v, MaxVersion: v,
				}},
			}
			resp, err := client.Get("https://" + hardened + "/")
			if err != nil {
				t.Fatalf("%v GET: %v", tls.VersionName(v), err)
			}
			b, _ := ioutil.ReadAll(resp.Body)
			resp.Body.Close()
			if resp.StatusCode != http.StatusOK || string(b) != "ok" || resp.TLS.Version != v {
				t.Fatalf("%v GET: status=%v body=%q tls=%v", tls.VersionName(v), resp.StatusCode, b,
					tls.VersionName(resp.TLS.Version))
			}
		}
	})
}

// TestHTTPSTLS_CertificateReloadKeepsPolicy exercises the dynamic certificate
// path used by certbot renewals and manual SSL uploads: new key/cert files are
// written and CertManager.reloadCertificateFile swaps the certificate on a
// running server. The new certificate must be served under the same policy.
func TestHTTPSTLS_CertificateReloadKeepsPolicy(t *testing.T) {
	oldConf := conf
	t.Cleanup(func() { conf = oldConf })
	conf = NewConfig()
	conf.Pwd = t.TempDir()
	configDir := path.Join(conf.Pwd, "containers/data/config")
	if err := os.MkdirAll(configDir, 0755); err != nil {
		t.Fatal(err)
	}

	ecdsaCert := newTLSTestCert(t, false)
	rsaCert := newTLSTestCert(t, true)
	cm := newHardenedCertManager(ecdsaCert)
	hardened := startHardenedServer(t, cm)

	st := expectAccepted(t, ecdsaCert, hardened, tls.VersionTLS12, tls.VersionTLS12, nil)
	if _, ok := st.PeerCertificates[0].PublicKey.(*ecdsa.PublicKey); !ok {
		t.Fatalf("want ECDSA cert before reload")
	}

	// Renewal: drop an RSA cert into place and hot-reload it (no restart).
	if err := ioutil.WriteFile(path.Join(configDir, "nginx.key"), rsaCert.keyPEM, 0600); err != nil {
		t.Fatal(err)
	}
	if err := ioutil.WriteFile(path.Join(configDir, "nginx.crt"), rsaCert.crtPEM, 0644); err != nil {
		t.Fatal(err)
	}
	if err := cm.reloadCertificateFile(context.Background()); err != nil {
		t.Fatalf("reload: %v", err)
	}

	st = expectAccepted(t, rsaCert, hardened, tls.VersionTLS12, tls.VersionTLS12, nil)
	if _, ok := st.PeerCertificates[0].PublicKey.(*rsa.PublicKey); !ok {
		t.Fatalf("want RSA cert after reload")
	}
	expectAccepted(t, rsaCert, hardened, tls.VersionTLS13, tls.VersionTLS13, nil)

	permissive := startPermissiveServer(t, rsaCert)
	expectRejected(t, rsaCert, hardened, permissive, tls.VersionTLS10, tls.VersionTLS11,
		suitesForCert(rsaCert, cbcSHA1Suites))
	expectRejected(t, rsaCert, hardened, permissive, tls.VersionTLS12, tls.VersionTLS12,
		[]uint16{tls.TLS_RSA_WITH_AES_128_CBC_SHA})
}
