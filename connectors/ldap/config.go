package ldap

import "time"

// Config contains resolved connection inputs for one operation.
type Config struct {
	Addr      string
	BaseDN    string
	UsersOU   string
	GroupsOU  string
	AdminDN   string
	AdminPass string // 注入值，绝不写入日志/返回值
	Channel   string // "cli" | "http"
	HTTPURL   string
	HTTPToken string
	Timeout   time.Duration
	StartTLS  bool
	CAPEM     string
}

// UserDN 由 uid 构造用户 DN。
func (c Config) UserDN(uid string) string { return "uid=" + EscapeDN(uid) + "," + c.UsersOU }
