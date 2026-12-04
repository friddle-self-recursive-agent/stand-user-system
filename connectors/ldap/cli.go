package ldap

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

// cliChannel cli 通道：ldap-utils（ldapsearch/ldapwhoami）命令行实现。
// 开发/运维会话通道；密码经 -w 参数传给子进程，不落入日志或返回 JSON。
type cliChannel struct{ cfg Config }

func (c cliChannel) invoke(ctx context.Context, op string, p Params) ([]byte, error) {
	switch op {
	case "user-auth":
		return c.userAuth(ctx, p)
	case "user-get":
		return c.searchOne(ctx, c.cfg.UsersOU, "(uid="+EscapeFilter(p.UID)+")")
	case "user-search":
		return c.searchOne(ctx, c.cfg.UsersOU, p.Filter)
	case "group-get":
		return c.searchOne(ctx, c.cfg.GroupsOU, "(cn="+EscapeFilter(p.Group)+")")
	case "group-members":
		return c.groupMembers(ctx, p)
	default:
		return nil, fmt.Errorf("op %s 不在 %s 声明集", op, TypeName)
	}
}

func (c cliChannel) userAuth(ctx context.Context, p Params) ([]byte, error) {
	if p.Password == "" {
		return nil, fmt.Errorf("user-auth: password 必填（经参数注入，零明文）")
	}
	dn := c.cfg.UserDN(p.UID)
	ctx, cancel := context.WithTimeout(ctx, c.cfg.Timeout)
	defer cancel()
	// ldapwhoami 退出码 0 ⇔ bind 成功；密码只经参数传递。
	cmd := exec.CommandContext(ctx, "ldapwhoami", "-x", "-H", c.cfg.Addr, "-D", dn, "-w", p.Password)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return json.Marshal(map[string]any{"op": "user-auth", "uid": p.UID, "authenticated": false,
			"error": strings.TrimSpace(string(out))})
	}
	return json.Marshal(map[string]any{"op": "user-auth", "uid": p.UID, "authenticated": true,
		"dn": dn, "whoami": strings.TrimSpace(string(out))})
}

func (c cliChannel) searchOne(ctx context.Context, base, filter string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, c.cfg.Timeout)
	defer cancel()
	args := []string{"-x", "-LLL", "-H", c.cfg.Addr, "-b", base, filter,
		"uid", "cn", "sn", "mail", "displayName", "member", "memberOf", "objectClass"}
	if c.cfg.AdminDN != "" {
		args = append([]string{"-D", c.cfg.AdminDN, "-w", c.cfg.AdminPass}, args...)
	}
	out, err := exec.CommandContext(ctx, "ldapsearch", args...).Output()
	if err != nil {
		return nil, fmt.Errorf("ldapsearch 失败: %v: %s", err, strings.TrimSpace(string(out)))
	}
	return ldifToJSON(strings.NewReader(string(out)), "search", filter)
}

func (c cliChannel) groupMembers(ctx context.Context, p Params) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, c.cfg.Timeout)
	defer cancel()
	filter := "(cn=" + EscapeFilter(p.Group) + ")"
	args := []string{"-x", "-LLL", "-H", c.cfg.Addr, "-b", c.cfg.GroupsOU, filter, "member"}
	if c.cfg.AdminDN != "" {
		args = append([]string{"-D", c.cfg.AdminDN, "-w", c.cfg.AdminPass}, args...)
	}
	out, err := exec.CommandContext(ctx, "ldapsearch", args...).Output()
	if err != nil {
		return nil, fmt.Errorf("ldapsearch 失败: %v: %s", err, strings.TrimSpace(string(out)))
	}
	return ldifToJSON(strings.NewReader(string(out)), "search", filter)
}
