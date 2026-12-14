package ldap

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPasswordChangeUsesPrivateFilesAndStartTLS(t *testing.T) {
	dir := t.TempDir()
	script := `#!/bin/sh
set -eu
test "$1" = "-x"
test "$6" = "-y"
test "$8" = "-t"
test "${10}" = "-T"
test "${12}" = "-ZZ"
test "$(cat "$7")" = previous-test
test "$(cat "${11}")" = next-test
test "$LDAPTLS_REQCERT" = demand
`
	if err := os.WriteFile(filepath.Join(dir, "ldappasswd"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	out, err := InvokeConfig(context.Background(), Config{
		Addr: "ldap://directory.example.test", UsersOU: "ou=People,dc=example,dc=test",
		Channel: ChannelCLI, Timeout: time.Second,
	}, "password-change", Params{UID: "demo", Password: "previous-test", NewPassword: "next-test"})
	if err != nil || string(out) != `{"changed":true}` {
		t.Fatalf("change reply=%s error=%v", out, err)
	}
}
