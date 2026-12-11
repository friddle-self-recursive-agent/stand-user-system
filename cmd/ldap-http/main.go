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
	"time"

	"github.com/friddle-self-recursive-agent/stand-user-system/connectors/ldap"
)

type invokeFunc func(context.Context, string, ldap.Params) ([]byte, error)

func gateway(token string, invoke invokeFunc) http.Handler {
	mux := http.NewServeMux()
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
	log.Fatal(server.ListenAndServe())
}
