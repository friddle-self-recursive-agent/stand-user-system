package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/friddle-self-recursive-agent/stand-user-system/connectors/ldap"
)

type invokeFunc func(context.Context, string, ldap.Params) ([]byte, error)

func gateway(token string, invoke invokeFunc) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /ops/{op}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		reply := func(status int, response map[string]any) {
			w.WriteHeader(status)
			_ = json.NewEncoder(w).Encode(response)
		}
		fail := func(status int, message string) {
			reply(status, map[string]any{"ok": false, "error": message})
		}
		if token == "" || subtle.ConstantTimeCompare(
			[]byte(r.Header.Get("Authorization")), []byte("Bearer "+token),
		) != 1 {
			fail(http.StatusUnauthorized, "authorization required")
			return
		}
		op := r.PathValue("op")
		if !ldap.HasOp(op) {
			fail(http.StatusNotFound, "unknown LDAP operation")
			return
		}
		var params ldap.Params
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&params); err != nil {
			fail(http.StatusBadRequest, "invalid operation payload")
			return
		}
		if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
			fail(http.StatusBadRequest, "invalid operation payload")
			return
		}
		if err := params.Validate(op); err != nil {
			fail(http.StatusBadRequest, err.Error())
			return
		}
		result, err := invoke(r.Context(), op, params)
		if err != nil || !json.Valid(result) {
			fail(http.StatusOK, "LDAP operation failed")
			return
		}
		reply(http.StatusOK, map[string]any{"ok": true, "result": json.RawMessage(result)})
	})
	return mux
}

func main() {
	token := os.Getenv("LDAP_HTTP_TOKEN")
	if token == "" {
		log.Fatal("LDAP_HTTP_TOKEN is required")
	}
	addr := os.Getenv("LDAP_HTTP_LISTEN_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	cfg := ldap.FromEnv()
	cfg.Channel = ldap.ChannelCLI
	handler := gateway(token, func(ctx context.Context, op string, params ldap.Params) ([]byte, error) {
		return ldap.InvokeConfig(ctx, cfg, op, params)
	})
	server := &http.Server{
		Addr: addr, Handler: handler,
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
		WriteTimeout: cfg.Timeout + 10*time.Second, IdleTimeout: 30 * time.Second,
	}
	cert := os.Getenv("LDAP_HTTP_TLS_CERT")
	key := os.Getenv("LDAP_HTTP_TLS_KEY")
	if (cert == "") != (key == "") {
		log.Fatal("LDAP_HTTP_TLS_CERT and LDAP_HTTP_TLS_KEY must be configured together")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			log.Print("graceful shutdown timed out")
		}
	}()
	var err error
	if cert == "" {
		err = server.ListenAndServe()
	} else {
		err = server.ListenAndServeTLS(cert, key)
	}
	if !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
	<-stopped
}
