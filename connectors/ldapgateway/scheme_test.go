package ldapgateway

import (
	"strings"
	"testing"
)

func TestLDAPGatewayInstallRequiresAdministratorGroup(t *testing.T) {
	const scheme = `kind: Scheme
spec:
  runtime:
    userSystem:
      ldap: {}
`
	_, err := decodeGatewayScheme([]byte(scheme), t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "global/admin") {
		t.Fatalf("missing LDAP administrator group must fail installation, got %v", err)
	}
}
