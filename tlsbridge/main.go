// Command blood-https terminates TLS and relays the byte stream to blood-httpd.
// All HTTP parsing, routing and file access stay in the Blood application.
package main

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

func setting(name, fallback string) string {
	if v, ok := os.LookupEnv(name); ok {
		return v
	}
	return fallback
}

func version(s string) uint16 {
	switch s {
	case "1.1":
		return tls.VersionTLS11
	case "1.2":
		return tls.VersionTLS12
	case "1.3":
		return tls.VersionTLS13
	}
	return 0
}

func pemPath(name, root string) (string, error) {
	value := os.Getenv(name)
	if value == "" {
		return "", fmt.Errorf("set %s to a PEM file outside public/", name)
	}
	absolute, err := filepath.Abs(value)
	if err != nil {
		return "", err
	}
	path, err := filepath.EvalSymlinks(absolute)
	if err != nil {
		return "", fmt.Errorf("%s: %w", name, err)
	}
	rel, err := filepath.Rel(root, path)
	if err != nil || !strings.HasPrefix(rel, "../") {
		return "", fmt.Errorf("%s must be outside public/", name)
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() || info.Size() > 2<<20 {
		return "", fmt.Errorf("%s must be a regular file of at most 2 MiB", name)
	}
	if name == "TLS_KEY_FILE" && info.Sys().(*syscall.Stat_t).Nlink > 1 {
		return "", errors.New("use a private key file without hard links")
	}
	return path, nil
}

func configuration() (string, *tls.Config, error) {
	host := setting("BLOOD_HOST", "127.0.0.1")
	if host != "127.0.0.1" && host != "0.0.0.0" {
		return "", nil, errors.New("set BLOOD_HOST to 127.0.0.1 or 0.0.0.0")
	}
	port, err := strconv.ParseUint(setting("PORT", "8443"), 10, 16)
	if err != nil || port == 0 {
		return "", nil, errors.New("set PORT to a number between 1 and 65535")
	}
	lo := version(setting("TLS_MIN_VERSION", "1.2"))
	hi := version(setting("TLS_MAX_VERSION", "1.3"))
	if lo == 0 || hi == 0 || lo > hi {
		return "", nil, errors.New("use 1.1, 1.2 or 1.3 for TLS_MIN_VERSION and TLS_MAX_VERSION with minimum <= maximum")
	}
	root, err := filepath.Abs("public")
	if err != nil {
		return "", nil, err
	}
	fi, err := os.Lstat(root)
	if err != nil || !fi.IsDir() {
		return "", nil, errors.New("start in the project directory with a real public/ folder")
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return "", nil, err
	}
	cert, err := pemPath("TLS_CERT_FILE", root)
	if err != nil {
		return "", nil, err
	}
	key, err := pemPath("TLS_KEY_FILE", root)
	if err != nil {
		return "", nil, err
	}
	pair, err := tls.LoadX509KeyPair(cert, key)
	if err != nil {
		return "", nil, fmt.Errorf("invalid certificate or private key: %w", err)
	}
	cfg := &tls.Config{
		MinVersion: lo, MaxVersion: hi,
		Certificates: []tls.Certificate{pair},
		NextProtos:   []string{"http/1.1"},
	}
	return net.JoinHostPort(host, strconv.FormatUint(port, 10)), cfg, nil
}

// Open a backend connection only after a successful TLS handshake.
func relay(raw net.Conn, cfg *tls.Config, socket string) {
	defer raw.Close()
	client := tls.Server(raw, cfg)
	client.SetDeadline(time.Now().Add(10 * time.Second))
	if err := client.Handshake(); err != nil {
		return
	}
	defer client.Close()
	client.SetDeadline(time.Now().Add(5 * time.Minute))
	peer, err := net.DialTimeout("unix", socket, 3*time.Second)
	if err != nil {
		return
	}
	defer peer.Close()
	go func() {
		io.Copy(peer, client)
		peer.(*net.UnixConn).CloseWrite()
	}()
	io.Copy(client, peer)
}

// Wait until the child owns the socket before reporting readiness.
func ready(ctx context.Context, socket string, stopped <-chan struct{}) error {
	deadline := time.NewTimer(10 * time.Second)
	defer deadline.Stop()
	ticker := time.NewTicker(20 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-stopped:
			return errors.New("blood-httpd exited during startup")
		case <-deadline.C:
			return errors.New("timed out waiting for blood-httpd")
		case <-ticker.C:
			c, err := net.DialTimeout("unix", socket, time.Second)
			if err == nil {
				c.Close()
				return nil
			}
		}
	}
}

func run() error {
	addr, cfg, err := configuration()
	if err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("/tmp", "blood-httpd-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	socket := filepath.Join(dir, "http.sock")
	ln, err := net.Listen("tcp4", addr)
	if err != nil {
		return err
	}
	defer ln.Close()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	cmd := exec.Command(filepath.Join(filepath.Dir(exe), "blood-httpd"))
	cmd.Env = []string{"BLOOD_HTTP_SOCKET=" + socket}
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGTERM}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start blood-httpd: %w", err)
	}
	stopped := make(chan struct{})
	go func() { cmd.Wait(); close(stopped); ln.Close() }()
	go func() { <-ctx.Done(); ln.Close() }()
	var active sync.WaitGroup
	defer func() {
		ln.Close()
		cmd.Process.Signal(syscall.SIGTERM)
		select {
		case <-stopped:
		case <-time.After(7 * time.Second):
			cmd.Process.Kill()
			<-stopped
		}
		done := make(chan struct{})
		go func() { active.Wait(); close(done) }()
		select {
		case <-done:
		case <-time.After(time.Second):
		}
	}()
	if err := ready(ctx, socket, stopped); err != nil {
		return err
	}
	if cfg.MinVersion == tls.VersionTLS11 {
		log.Print("Warning: TLS 1.1 is obsolete. Use this compatibility mode only for isolated legacy testing.")
	}
	log.Printf("Serving public/ at https://%s/ (%s to %s)", addr, tls.VersionName(cfg.MinVersion), tls.VersionName(cfg.MaxVersion))
	slots := make(chan struct{}, 128)
	for {
		conn, err := ln.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			select {
			case <-stopped:
				return fmt.Errorf("blood-httpd stopped unexpectedly (%s)", cmd.ProcessState)
			default:
				return err
			}
		}
		select {
		case slots <- struct{}{}:
			active.Add(1)
			go func() {
				defer active.Done()
				defer func() { <-slots }()
				relay(conn, cfg, socket)
			}()
		default:
			conn.Close()
		}
	}
}

func main() {
	log.SetFlags(0)
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
