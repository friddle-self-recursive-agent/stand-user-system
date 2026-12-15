package ldap

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// cliChannel cli 通道：ldap-utils（ldapsearch/ldapwhoami）命令行实现。
// 绑定密码经仅当前进程用户可读的临时文件传给 ldap-utils。
type cliChannel struct{ cfg Config }

func (c cliChannel) invoke(ctx context.Context, op string, p Params) ([]byte, error) {
	switch op {
	case "user-auth":
		return c.userAuth(ctx, p)
	case "password-change":
		return c.changePassword(ctx, p)
	case "user-get":
		return c.searchOne(ctx, c.cfg.UsersOU, "(uid="+EscapeFilter(p.UID)+")")
	case "user-search":
		if p.Paged {
			return c.search(ctx, c.cfg.UsersOU, p.Filter, []string{"uid", "cn", "mail", "displayName", "entryUUID", "memberOf"},
				"-s", "one", "-E", "!pr=250/noprompt")
		}
		return c.searchOne(ctx, c.cfg.UsersOU, p.Filter)
	case "group-search":
		return c.search(ctx, c.cfg.GroupsOU, "(&(cn=*)(|(objectClass=posixGroup)(objectClass=groupOfNames)(objectClass=groupOfUniqueNames)))",
			[]string{"cn", "entryUUID", "member", "uniqueMember", "memberUid"}, "-E", "!pr=250/noprompt")
	case "group-get":
		return c.searchOne(ctx, c.cfg.GroupsOU, "(cn="+EscapeFilter(p.Group)+")")
	case "group-members":
		return c.groupMembers(ctx, p)
	default:
		return nil, fmt.Errorf("op %s 不在 %s 声明集", op, TypeName)
	}
}

func (c cliChannel) changePassword(ctx context.Context, p Params) ([]byte, error) {
	endpoint, err := url.Parse(c.cfg.Addr)
	if err != nil || endpoint.Hostname() == "" || (endpoint.Scheme != "ldaps" && endpoint.Scheme != "ldap") {
		return nil, fmt.Errorf("LDAP 密码修改需要可验证的 TLS 目录端点")
	}
	dir, err := os.MkdirTemp("", "ldap-password-")
	if err != nil {
		return nil, fmt.Errorf("无法准备密码修改")
	}
	defer os.RemoveAll(dir)
	oldFile, newFile := filepath.Join(dir, "current"), filepath.Join(dir, "new")
	if os.WriteFile(oldFile, []byte(p.Password), 0600) != nil || os.WriteFile(newFile, []byte(p.NewPassword), 0600) != nil {
		return nil, fmt.Errorf("无法准备密码修改")
	}
	args := []string{"-x", "-H", c.cfg.Addr, "-D", c.cfg.UserDN(p.UID), "-y", oldFile, "-t", oldFile, "-T", newFile}
	if endpoint.Scheme == "ldap" {
		args = append(args, "-ZZ")
	}
	ctx, cancel := context.WithTimeout(ctx, c.cfg.Timeout)
	defer cancel()
	if _, err := c.runLDAP(ctx, "ldappasswd", args, true); err != nil {
		return nil, fmt.Errorf("LDAP 目录拒绝密码修改")
	}
	return []byte(`{"changed":true}`), nil
}

func (c cliChannel) userAuth(ctx context.Context, p Params) ([]byte, error) {
	if p.Password == "" {
		return nil, fmt.Errorf("user-auth: password 必填（经参数注入，零明文）")
	}
	dn := p.DN
	if p.UID != "" {
		dn = c.cfg.UserDN(p.UID)
	}
	ctx, cancel := context.WithTimeout(ctx, c.cfg.Timeout)
	defer cancel()
	if p.ExpectedEntryUUID != "" {
		return c.authenticateEntry(ctx, p, dn)
	}
	out, err := c.bindCommand(ctx, "ldapwhoami", dn, p.Password, nil)
	if err != nil {
		return json.Marshal(map[string]any{"op": "user-auth", "uid": p.UID, "authenticated": false})
	}
	return json.Marshal(map[string]any{"op": "user-auth", "uid": p.UID, "authenticated": true,
		"dn": dn, "whoami": strings.TrimSpace(string(out))})
}

func (c cliChannel) authenticateEntry(ctx context.Context, p Params, dn string) ([]byte, error) {
	out, err := c.bindCommand(ctx, "ldapsearch", dn, p.Password,
		[]string{"-LLL", "-s", "base", "-b", dn, "(objectClass=*)", "entryUUID"})
	if err != nil {
		return []byte(`{"authenticated":false}`), nil
	}
	entries, err := readLDIF(strings.NewReader(string(out)))
	if err != nil || len(entries) != 1 {
		return []byte(`{"authenticated":false}`), nil
	}
	uuids := entries[0]["entryuuid"]
	if len(uuids) != 1 || !strings.EqualFold(uuids[0], p.ExpectedEntryUUID) {
		return []byte(`{"authenticated":false}`), nil
	}
	return json.Marshal(map[string]any{"authenticated": true, "entryUUID": strings.ToLower(uuids[0])})
}

func (c cliChannel) searchOne(ctx context.Context, base, filter string) ([]byte, error) {
	return c.search(ctx, base, filter, []string{
		"uid", "cn", "sn", "mail", "displayName", "member", "uniqueMember", "memberUid", "memberOf", "objectClass",
	})
}

func (c cliChannel) search(ctx context.Context, base, filter string, attributes []string, options ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, c.cfg.Timeout)
	defer cancel()
	args := append([]string{"-LLL", "-b", base}, options...)
	args = append(append(args, filter), attributes...)
	out, err := c.bindCommand(ctx, "ldapsearch", c.cfg.AdminDN, c.cfg.AdminPass, args)
	if err != nil {
		return nil, fmt.Errorf("ldapsearch 失败: %w", err)
	}
	return ldifToJSON(strings.NewReader(string(out)), "search", filter)
}

func (c cliChannel) groupMembers(ctx context.Context, p Params) ([]byte, error) {
	filter := "(cn=" + EscapeFilter(p.Group) + ")"
	return c.search(ctx, c.cfg.GroupsOU, filter, []string{"member"})
}

func (c cliChannel) bindCommand(ctx context.Context, binary, dn, password string, operation []string) ([]byte, error) {
	args := []string{"-x", "-H", c.cfg.Addr}
	if c.cfg.StartTLS {
		args = append(args, "-ZZ")
	}
	if dn != "" {
		file, err := os.CreateTemp("", "ldap-bind-")
		if err != nil {
			return nil, err
		}
		defer os.Remove(file.Name())
		_, writeErr := file.WriteString(password)
		closeErr := file.Close()
		if writeErr != nil || closeErr != nil {
			return nil, fmt.Errorf("无法准备 LDAP 绑定凭据")
		}
		args = append(args, "-D", dn, "-y", file.Name())
	}
	return c.runLDAP(ctx, binary, append(args, operation...), c.cfg.StartTLS || strings.HasPrefix(c.cfg.Addr, "ldaps://"))
}

func (c cliChannel) runLDAP(ctx context.Context, binary string, args []string, useTLS bool) ([]byte, error) {
	cmd := exec.CommandContext(ctx, binary, args...)
	if useTLS {
		cmd.Env = append(os.Environ(), "LDAPTLS_REQCERT=demand")
		if c.cfg.CAPEM != "" {
			file, err := os.CreateTemp("", "ldap-ca-")
			if err != nil {
				return nil, err
			}
			defer os.Remove(file.Name())
			_, writeErr := file.WriteString(c.cfg.CAPEM)
			closeErr := file.Close()
			if writeErr != nil || closeErr != nil {
				return nil, fmt.Errorf("无法提供 LDAP 证书")
			}
			cmd.Env = append(cmd.Env, "LDAPTLS_CACERT="+file.Name())
		}
	}
	return cmd.Output()
}
