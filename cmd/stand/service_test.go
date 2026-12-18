package main

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/friddle-self-recursive-agent/stand-user-system/connectors/ldap"
)

func TestStandGroupDiscovery(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0700); err != nil {
			t.Fatal(err)
		}
	}
	write("scheme.yaml", `kind: Scheme
spec:
  runtime:
    userSystem:
      ldap:
        adminGroup: admins
        address: ldaps://directory.invalid
        baseDN: dc=example,dc=test
      ldapGateway:
        listen: "127.0.0.1:8080"
        tokenRef: "secret:token"
        certificateRef: "secret:cert"
        keyRef: "secret:key"
`)
	write("token", "fixture")
	write("ldapsearch", "#!/bin/sh\nprintf 'dn: cn=ops,dc=example,dc=test\\ncn: ops\\nentryUUID: abc\\n'\n")
	t.Setenv("STAND_SCHEME", filepath.Join(dir, "scheme.yaml"))
	t.Setenv("STAND_SECRET_DIR", dir)
	t.Setenv("STAND_REMOTE_OPS", "group-search")
	t.Setenv("PATH", dir)
	cfg, err := loadConfig()
	if err != nil {
		t.Fatal(err)
	}
	peer := httptest.NewServer(handler(cfg))
	defer peer.Close()
	req := ldap.Config{Channel: ldap.ChannelHTTP, HTTPURL: peer.URL, HTTPToken: "fixture", Timeout: 2 * time.Second}
	out, err := ldap.InvokeConfig(context.Background(), req, "group-search", ldap.Params{})
	if err != nil || !json.Valid(out) || !strings.Contains(string(out), "entryuuid") {
		t.Fatal(string(out), err)
	}
}
