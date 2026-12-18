package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"

	"github.com/friddle-self-recursive-agent/stand-user-system/connectors/ldap"
	"github.com/friddle-self-recursive-agent/stand-user-system/connectors/ldapgateway"
)

const systemName = "stand-user-system"
const defaultListen = "127.0.0.1:7813"

var ops = ldap.Ops()
var remoteOps = ops
var apiRoots = []string{"user-system", "users", "authorizations", "workflows", "connectops", "objects", "apply", "drafts", "directory", "roles", "groups"}

func configure(c *config) error {
	var directory ldap.Config
	if path := os.Getenv("STAND_SCHEME"); path != "" {
		dir := os.Getenv("STAND_SECRET_DIR")
		if dir == "" {
			dir = "/run/secrets/stand-user-system"
		}
		settings, err := ldapgateway.LoadFrom(path, dir)
		if err != nil {
			return err
		}
		directory = settings.LDAP
		if os.Getenv("STAND_LISTEN") == "" {
			c.listen = settings.Listen
		}
		c.token, c.cert, c.key = strings.TrimSpace(settings.Token), settings.Cert, settings.Key
	} else if os.Getenv("STAND_REMOTE_OPS") != "" {
		return errors.New("LDAP operations require STAND_SCHEME")
	}
	c.invoke = func(ctx context.Context, op string, b json.RawMessage, remote bool) ([]byte, error) {
		if directory.Addr == "" {
			return nil, errors.New("LDAP operations require STAND_SCHEME")
		}
		var p ldap.Params
		if decode(b, &p) != nil || p.Validate(op) != nil {
			return nil, errParams
		}
		return ldap.InvokeConfig(ctx, directory, op, p)
	}
	return nil
}
