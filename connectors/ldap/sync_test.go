package ldap

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDirectorySyncSearchAndBoundIdentity(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	const id = "710af6b9-4106-4854-b10f-3858a872c331"
	script := `#!/bin/sh
case " $* " in
  *" -s one "*" !pr=250/noprompt "*) printf 'dn: uid=alice,cn=users,dc=test\nuid: alice\nentryUUID: ` + id + `\n' ;;
  *" -b cn=groups,dc=test "*" !pr=250/noprompt "*" member "*" memberUid "*) printf '# pagedresults: cookie=first\ndn: cn=ops,cn=groups,dc=test\ncn: ops\nentryUUID: ` + id + `\nmemberUid: alice\n' ;;
  *" -s base "*)
    [ "$5" = "uid=alice,cn=users,dc=test" ] && [ "$(cat "$7")" = "test-pass" ] || exit 49
    printf 'dn: uid=alice,cn=users,dc=test\nentryUUID: ` + id + `\n' ;;
  *) exit 9 ;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "ldapsearch"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	cfg := Config{Addr: "ldap://fixture", Channel: ChannelCLI, UsersOU: "cn=users,dc=test", GroupsOU: "cn=groups,dc=test", Timeout: time.Second}
	raw, err := InvokeConfig(ctx, cfg, "user-search", Params{Filter: "(uid=*)", Paged: true})
	var listing struct{ Entries []map[string][]string }
	if err != nil || json.Unmarshal(raw, &listing) != nil || len(listing.Entries) != 1 ||
		len(listing.Entries[0]["entryuuid"]) != 1 || listing.Entries[0]["entryuuid"][0] != id {
		t.Fatalf("unexpected directory listing: %s, %v", raw, err)
	}
	raw, err = InvokeConfig(ctx, cfg, "group-search", Params{})
	if err != nil || json.Unmarshal(raw, &listing) != nil || len(listing.Entries) != 1 ||
		len(listing.Entries[0]["memberuid"]) != 1 || listing.Entries[0]["memberuid"][0] != "alice" {
		t.Fatalf("unexpected group listing: %s, %v", raw, err)
	}
	for _, expected := range []string{id, "710af6b9-4106-4854-b10f-3858a872c332"} {
		raw, err := InvokeConfig(ctx, cfg, "user-auth", Params{UID: "alice", Password: "test-pass", ExpectedEntryUUID: expected})
		var reply struct {
			Authenticated bool
			EntryUUID     string
		}
		if err != nil || json.Unmarshal(raw, &reply) != nil || reply.Authenticated != (expected == id) ||
			(reply.Authenticated && reply.EntryUUID != id) {
			t.Fatalf("unexpected identity verification: %s, %v", raw, err)
		}
	}
}
