package main

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// Run from tlsbridge/ after building both Linux executables.
func TestHTTPS(t *testing.T) {
	project, err := filepath.Abs("..")
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	must(err)
	dir := t.TempDir()
	certScript, err := os.ReadFile(filepath.Join(project, "dev-cert.sh"))
	must(err)
	must(os.WriteFile(filepath.Join(dir, "dev-cert.sh"), certScript, 0700))
	c := exec.Command("sh", filepath.Join(dir, "dev-cert.sh"))
	if out, e := c.CombinedOutput(); e != nil {
		t.Fatalf("openssl: %v: %s", e, out)
	}
	cert := filepath.Join(dir, "certs", "cert.pem")
	key := filepath.Join(dir, "certs", "key.pem")
	ca, err := os.ReadFile(cert)
	must(err)
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(ca) {
		t.Fatal("cannot read test certificate")
	}
	run := func(lo, hi string, versions []uint16) {
		t.Helper()
		l, e := net.Listen("tcp4", "127.0.0.1:0")
		must(e)
		addr := l.Addr().String()
		port := fmt.Sprint(l.Addr().(*net.TCPAddr).Port)
		must(l.Close())
		cmd := exec.Command(filepath.Join(project, "blood-https"))
		cmd.Dir = project
		cmd.Env = []string{"PORT=" + port, "TLS_CERT_FILE=" + cert, "TLS_KEY_FILE=" + key}
		if lo != "" {
			cmd.Env = append(cmd.Env, "TLS_MIN_VERSION="+lo)
		}
		if hi != "" {
			cmd.Env = append(cmd.Env, "TLS_MAX_VERSION="+hi)
		}
		cmd.Stderr = os.Stderr
		must(cmd.Start())
		defer func() {
			cmd.Process.Signal(syscall.SIGTERM)
			if err := cmd.Wait(); err != nil {
				t.Errorf("shutdown: %v", err)
			}
		}()
		dialer := &net.Dialer{Timeout: 8 * time.Second}
		deadline := time.Now().Add(12 * time.Second)
		for {
			conn, e := dialer.Dial("tcp", addr)
			if e == nil {
				conn.Close()
				break
			}
			if time.Now().After(deadline) {
				t.Fatal(e)
			}
			time.Sleep(50 * time.Millisecond)
		}
		for _, v := range []uint16{tls.VersionTLS13, tls.VersionTLS12, tls.VersionTLS11, tls.VersionTLS10} {
			allowed := false
			for _, want := range versions {
				if want == v {
					allowed = true
				}
			}
			cfg := &tls.Config{RootCAs: roots, ServerName: "localhost", MinVersion: v, MaxVersion: v, NextProtos: []string{"http/1.1"}}
			conn, e := tls.DialWithDialer(dialer, "tcp", addr, cfg)
			if !allowed {
				if e == nil {
					conn.Close()
					t.Fatalf("%s unexpectedly enabled", tls.VersionName(v))
				}
				if !strings.Contains(e.Error(), "protocol version") {
					t.Fatalf("unexpected failure for %s: %v", tls.VersionName(v), e)
				}
				t.Logf("Rejected %s", tls.VersionName(v))
				continue
			}
			must(e)
			state := conn.ConnectionState()
			if state.Version != v || state.NegotiatedProtocol != "http/1.1" || len(state.VerifiedChains) == 0 {
				t.Fatal("unexpected TLS session")
			}
			conn.SetDeadline(time.Now().Add(10 * time.Second))
			_, e = io.WriteString(conn, "GET /health HTTP/1.1\r\nHost: localhost\r\nConnection: close\r\n\r\n")
			must(e)
			out, e := io.ReadAll(conn)
			conn.Close()
			must(e)
			if !bytes.HasPrefix(out, []byte("HTTP/1.1 200 ")) || !bytes.Contains(out, []byte("{\"status\":\"ok\"}")) {
				t.Fatalf("bad HTTP response: %q", out)
			}
			t.Logf("Verified %s and HTTP 200", tls.VersionName(v))
		}
	}
	run("", "", []uint16{tls.VersionTLS12, tls.VersionTLS13})
	run("1.1", "1.3", []uint16{tls.VersionTLS11, tls.VersionTLS12, tls.VersionTLS13})
	run("1.3", "", []uint16{tls.VersionTLS13})
	run("1.2", "1.2", []uint16{tls.VersionTLS12})
	run("1.1", "1.1", []uint16{tls.VersionTLS11})

	// Invalid settings must fail before binding any port.
	for _, env := range [][]string{
		{}, {"TLS_CERT_FILE=" + cert}, {"TLS_CERT_FILE=" + cert, "TLS_KEY_FILE=" + cert},
		{"TLS_CERT_FILE=" + cert, "TLS_KEY_FILE=" + key, "TLS_MIN_VERSION=1.3", "TLS_MAX_VERSION=1.2"},
		{"TLS_CERT_FILE=" + cert, "TLS_KEY_FILE=" + key, "TLS_MIN_VERSION=1.0"},
		{"TLS_CERT_FILE=" + cert, "TLS_KEY_FILE=public/index.html"},
	} {
		cmd := exec.Command(filepath.Join(project, "blood-https"))
		cmd.Dir = project
		cmd.Env = env
		if e := cmd.Run(); e == nil {
			t.Fatal("accepted invalid configuration")
		}
	}
}
