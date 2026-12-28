package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"tailscale.com/tsnet"
)

func startTSNetServer(cfg *Config, srv *Server) error {
	if err := os.MkdirAll(cfg.TSNet.StateDir, 0o700); err != nil {
		return fmt.Errorf("create tsnet state dir %s: %w", cfg.TSNet.StateDir, err)
	}

	debugLogs := os.Getenv("CINERIS_TSNET_DEBUG") == "1"
	if cfg.TSNet.AuthKey == "" {
		log.Printf("Aucune auth_key configurée : ouvrez l'URL Headscale/Authelia affichée ci-dessous pour enregistrer ce conteneur (sauvegardé ensuite dans %s).", cfg.TSNet.StateDir)
	}
	var backendLogf func(string, ...any)
	if debugLogs {
		backendLogf = func(format string, args ...any) { log.Printf("[tsnet-debug] "+format, args...) }
	} else {
		backendLogf = func(string, ...any) {}
	}

	ts := &tsnet.Server{
		Hostname:   cfg.TSNet.Hostname,
		Dir:        cfg.TSNet.StateDir,
		ControlURL: cfg.TSNet.ControlURL,
		AuthKey:    cfg.TSNet.AuthKey,
		Ephemeral:  cfg.TSNet.Ephemeral,
		UserLogf:   func(format string, args ...any) { log.Printf(format, args...) },
		Logf:       backendLogf,
	}
	defer func() {
		_ = ts.Close()
	}()

	if err := ts.Start(); err != nil {
		return fmt.Errorf("tsnet start failed: %w", err)
	}
	lc, err := ts.LocalClient()
	if err != nil {
		return fmt.Errorf("tsnet local client failed: %w", err)
	}
	srv.whoIs = lc

	listenAddr := fmt.Sprintf(":%d", cfg.TSNet.Port)
	ln, err := ts.Listen("tcp", listenAddr)
	if err != nil {
		return fmt.Errorf("tsnet listen %s failed: %w", listenAddr, err)
	}
	defer ln.Close()

	// Minimal loopback-only /healthz listener for Docker HEALTHCHECK (no API exposed outside VPN).
	healthMux := http.NewServeMux()
	healthMux.HandleFunc("/healthz", srv.handleHealth)
	healthSrv := &http.Server{
		Addr:              fmt.Sprintf("127.0.0.1:%d", cfg.TSNet.Port),
		Handler:           healthMux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		if herr := healthSrv.ListenAndServe(); herr != nil && herr != http.ErrServerClosed {
			log.Printf("loopback healthz warning: %v", herr)
		}
	}()
	defer healthSrv.Close()

	log.Printf("cineris-provisioner listening exclusively on VPN (tsnet): http://%s:%d", cfg.TSNet.Hostname, cfg.TSNet.Port)
	if cfg.TSNet.ControlURL != "" {
		log.Printf("tsnet control server: %s", cfg.TSNet.ControlURL)
	}

	// Log once when the tsnet node becomes connected with its assigned VPN IP(s).
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		for {
			<-ticker.C
			sctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			st, serr := lc.StatusWithoutPeers(sctx)
			cancel()
			if serr == nil && st != nil && st.BackendState == "Running" {
				log.Printf("cineris-provisioner connecté au VPN ! IP(s): %v", st.TailscaleIPs)
				return
			}
		}
	}()

	httpSrv := &http.Server{
		Handler:           srv.routes(),
		ReadHeaderTimeout: 15 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- httpSrv.Serve(ln)
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-sigCh:
		log.Printf("signal %v received, shutting down tsnet server...", sig)
		_ = httpSrv.Close()
		return nil
	case err := <-errCh:
		if err == http.ErrServerClosed {
			return nil
		}
		return err
	}
}
