package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/friddle-self-recursive-agent/stand-user-system/connectors/ldap"
)

func TestGateway(t *testing.T) {
	calls := 0
	handler := gateway("fixture", func(_ context.Context, op string, p ldap.Params) ([]byte, error) {
		calls++
		if op != "user-get" {
			t.Fatalf("operation = %q", op)
		}
		if p.UID == "error" {
			return nil, errors.New("private provider details")
		}
		return []byte(`{"uid":"alice"}`), nil
	})

	tests := []struct {
		token, op, body string
		status          int
		want            string
	}{
		{"", "user-get", `{"uid":"alice"}`, 401, "authorization required"},
		{"fixture", "other", `{}`, 404, "unknown LDAP operation"},
		{"fixture", "user-get", `{}`, 400, "需要 uid"},
		{"fixture", "user-get", `{"uid":"alice"}{}`, 400, "invalid operation payload"},
		{"fixture", "user-get", `{"uid":"alice"}`, 200, `"result":{"uid":"alice"}`},
		{"fixture", "user-get", `{"uid":"error"}`, 200, "LDAP operation failed"},
	}
	for _, tc := range tests {
		req := httptest.NewRequest(http.MethodPost, "/ops/"+tc.op, strings.NewReader(tc.body))
		req.Header.Set("Authorization", "Bearer "+tc.token)
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		body := res.Body.String()
		if res.Code != tc.status || !strings.Contains(body, tc.want) || strings.Contains(body, "private provider details") {
			t.Errorf("POST %s = %d %s, want %d %s", tc.op, res.Code, body, tc.status, tc.want)
		}
	}
	if calls != 2 {
		t.Fatalf("LDAP calls = %d, want 2", calls)
	}
}

func TestGatewayConnectorRoundTrip(t *testing.T) {
	backend := func(_ context.Context, op string, p ldap.Params) ([]byte, error) {
		switch op {
		case "user-auth":
			return json.Marshal(map[string]bool{"authenticated": p.UID == "alice" && p.Password == "login-fixture"})
		case "user-search":
			return []byte(`{"count":1,"entries":[{"uid":["alice"]}]}`), nil
		default:
			return nil, errors.New("unsupported test op")
		}
	}
	server := httptest.NewServer(gateway("gateway-fixture", backend))
	defer server.Close()
	cfg := ldap.Config{Channel: ldap.ChannelHTTP, HTTPURL: server.URL, HTTPToken: "gateway-fixture", Timeout: time.Second}
	assertHTTPContract(t, cfg, "alice", "login-fixture")

	health, err := server.Client().Get(server.URL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	defer health.Body.Close()
	if health.StatusCode != http.StatusNoContent {
		t.Errorf("health returned %d", health.StatusCode)
	}
}

// TestGatewayRealLDAP exercises the actual bind and search through the new gateway.
func TestGatewayRealLDAP(t *testing.T) {
	if os.Getenv("LDAP_INTEGRATION") != "1" {
		t.Skip("real LDAP fixture not configured")
	}
	base := os.Getenv("LDAP_BASE_DN")
	if base == "" {
		base = "dc=code27,dc=co"
	}
	upstream := ldap.Config{Channel: ldap.ChannelCLI, Timeout: 10 * time.Second, Addr: os.Getenv("LDAP_ADDR"),
		BaseDN: base, UsersOU: "cn=users," + base, GroupsOU: "cn=groups," + base,
		AdminDN: os.Getenv("LDAP_ADMIN_DN"), AdminPass: os.Getenv("LDAP_ADMIN_PASS")}
	server := httptest.NewServer(gateway("local-gateway-fixture", func(ctx context.Context, op string, p ldap.Params) ([]byte, error) {
		return ldap.InvokeConfig(ctx, upstream, op, p)
	}))
	defer server.Close()
	cfg := ldap.Config{Channel: ldap.ChannelHTTP, HTTPURL: server.URL, HTTPToken: "local-gateway-fixture", Timeout: upstream.Timeout}
	assertHTTPContract(t, cfg, os.Getenv("LDAP_TEST_UID"), os.Getenv("LDAP_TEST_PASS"))
}

func TestDeployedLDAPHTTPContract(t *testing.T) {
	if os.Getenv("LDAP_HTTP_INTEGRATION") != "1" {
		t.Skip("deployed LDAP HTTP gateway not configured")
	}
	cfg := ldap.Config{Channel: ldap.ChannelHTTP, Timeout: 10 * time.Second,
		HTTPURL: os.Getenv("LDAP_HTTP_URL"), HTTPToken: os.Getenv("LDAP_HTTP_TOKEN")}
	if cfg.HTTPURL == "" || cfg.HTTPToken == "" {
		t.Fatal("gateway URL and token are required")
	}
	assertHTTPContract(t, cfg, os.Getenv("LDAP_TEST_UID"), os.Getenv("LDAP_TEST_PASS"))
}

func assertHTTPContract(t *testing.T, cfg ldap.Config, uid, password string) {
	t.Helper()
	if uid == "" || password == "" {
		t.Fatal("test account is missing")
	}
	for _, tc := range []struct {
		password string
		want     bool
	}{
		{password, true},
		{password + "-invalid", false},
	} {
		body, err := ldap.InvokeConfig(context.Background(), cfg, "user-auth", ldap.Params{UID: uid, Password: tc.password})
		if err != nil {
			t.Fatalf("user-auth request failed: %v", err)
		}
		var result struct{ Authenticated *bool }
		if err := json.Unmarshal(body, &result); err != nil || result.Authenticated == nil || *result.Authenticated != tc.want {
			t.Errorf("user-auth did not report authenticated=%t", tc.want)
		}
	}
	body, err := ldap.InvokeConfig(context.Background(), cfg, "user-search", ldap.Params{Filter: "(uid=" + ldap.EscapeFilter(uid) + ")"})
	if err != nil {
		t.Fatalf("user-search request failed: %v", err)
	}
	if !strings.Contains(string(body), uid) {
		t.Error("user-search did not return the expected account")
	}
}
