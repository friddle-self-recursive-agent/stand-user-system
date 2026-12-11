package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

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
