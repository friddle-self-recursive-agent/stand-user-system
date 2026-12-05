package ldap

import (
	"os"
	"strconv"
	"time"
)

// Config 连接与通道配置——全部经环境变量/调用方注入，代码零明文（Provider secret 引用式）。
//
// 环境变量：
//
//	LDAP_ADDR        LDAP 地址，默认 ldap://localhost:389
//	LDAP_BASE_DN     目录根，默认 dc=code27,dc=co
//	LDAP_USERS_OU    用户容器 DN，默认 cn=users,<BASE_DN>
//	LDAP_GROUPS_OU   群组容器 DN，默认 cn=groups,<BASE_DN>
//	LDAP_ADMIN_DN    只读检索用绑定 DN（secret 引用，部署侧注入）
//	LDAP_ADMIN_PASS  只读检索用绑定密码（secret 引用，部署侧注入）
//	LDAP_CHANNEL     通道 cli|http，默认 cli（stand-user-system#4 拆独立 pod 部署 LDAP REST
//	                 网关后切 http；当前网关未部署，http 不可用——见 docs/ops-decision.md）
//	LDAP_HTTP_URL    http 通道 REST 网关基址（ldap-sync-proxy），如 http://ldap-sync-proxy.third:389
//	LDAP_HTTP_TOKEN  网关鉴权 token（secret 引用，可选）
//	LDAP_TIMEOUT     单次操作超时秒数，默认 10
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
}

// FromEnv 从环境变量构建配置（缺省值见类型注释）。
func FromEnv() Config {
	cfg := Config{
		Addr:      envOr("LDAP_ADDR", "ldap://localhost:389"),
		BaseDN:    envOr("LDAP_BASE_DN", "dc=code27,dc=co"),
		AdminDN:   os.Getenv("LDAP_ADMIN_DN"),
		AdminPass: os.Getenv("LDAP_ADMIN_PASS"),
		Channel:   envOr("LDAP_CHANNEL", ChannelCLI),
		HTTPURL:   os.Getenv("LDAP_HTTP_URL"),
		HTTPToken: os.Getenv("LDAP_HTTP_TOKEN"),
		Timeout:   10 * time.Second,
	}
	cfg.UsersOU = envOr("LDAP_USERS_OU", "cn=users,"+cfg.BaseDN)
	cfg.GroupsOU = envOr("LDAP_GROUPS_OU", "cn=groups,"+cfg.BaseDN)
	if s := os.Getenv("LDAP_TIMEOUT"); s != "" {
		if n, err := strconv.Atoi(s); err == nil && n > 0 {
			cfg.Timeout = time.Duration(n) * time.Second
		}
	}
	return cfg
}

// UserDN 由 uid 构造用户 DN。
func (c Config) UserDN(uid string) string { return "uid=" + EscapeDN(uid) + "," + c.UsersOU }

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
