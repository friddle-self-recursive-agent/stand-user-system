// Package ldap —— connectops-ldap：LDAP 用户系统工具调用域 OpsConnector 实现。
// 定义与代码同仓（connector.md 规则 12）；cli 通道=ldap-utils 命令行（ldapsearch/ldapwhoami），
// http 通道=LDAP REST 网关（部署侧 k8s 运行时默认，ldap-sync-proxy @ third:389）。
// 凭据一律 Provider secret 引用式取值（环境变量/参数注入），实现侧零明文。
//
// 目录布局（实测 ldap://<ldap-host>:389）：
//
//	BaseDN  dc=code27,dc=co
//	users OU  cn=users,<BASE_DN>   条目 posixAccount/inetOrgPerson，RDN=uid
//	groups OU  cn=groups,<BASE_DN> 条目 posixGroup，member 存用户 DN（可嵌套组 DN）
package ldap

import (
	"context"
	"fmt"
	"strings"
)

// TypeName 注册名。
const TypeName = "connectops-ldap"

// Version 实现版本。
const Version = "0.2.0"

// ChannelCLI / ChannelHTTP 双通道标识。
const (
	ChannelCLI  = "cli"
	ChannelHTTP = "http"
)

// Params op 入参（schema 见 objects/connector-ops/connectops-ldap.yaml tools.params）。
type Params struct {
	UID               string `json:"uid,omitempty"`
	DN                string `json:"dn,omitempty"`
	Password          string `json:"password,omitempty"` // 注入值，不落日志
	NewPassword       string `json:"newPassword,omitempty"`
	Group             string `json:"group,omitempty"`
	Filter            string `json:"filter,omitempty"`
	Paged             bool   `json:"paged,omitempty"`
	ExpectedEntryUUID string `json:"expectedEntryUUID,omitempty"`
}

// Validate 参数校验（防止空条件搜索扫全库）。
func (p Params) Validate(op string) error {
	switch op {
	case "user-auth":
		if p.UID == "" && p.DN == "" {
			return fmt.Errorf("user-auth 需要 uid 或 dn")
		}
		if p.Password == "" {
			return fmt.Errorf("user-auth 需要 password")
		}
	case "password-change":
		if p.UID == "" || p.Password == "" || p.NewPassword == "" || p.NewPassword == p.Password {
			return fmt.Errorf("password-change 需要 uid、当前密码和不同的新密码")
		}
	case "user-get":
		if p.UID == "" {
			return fmt.Errorf("user-get 需要 uid")
		}
	case "user-search":
		if p.Filter == "" || !strings.HasPrefix(strings.TrimSpace(p.Filter), "(") {
			return fmt.Errorf(`user-search 需要 RFC4515 过滤器（以 "(" 开头），如 "(mail=*@code27.co)"`)
		}
		if strings.ContainsAny(p.Filter, "\n\r") {
			return fmt.Errorf("user-search 过滤器非法（含换行）")
		}
	case "group-get", "group-members":
		if p.Group == "" {
			return fmt.Errorf("%s 需要 group", op)
		}
	}
	return nil
}

// Ops op 集（⊆ WorkService stand-user-system.tools 声明）。
func Ops() []string {
	return []string{"user-get", "user-auth", "group-get", "group-members", "group-search", "user-search", "password-change"}
}

// HasOp 判断 op 是否在声明集内（cli 信封等外部调用方使用）。
func HasOp(op string) bool { return hasOp(op) }

func hasOp(op string) bool {
	for _, o := range Ops() {
		if o == op {
			return true
		}
	}
	return false
}

// InvokeConfig 显式配置执行（测试/嵌入用）。
func InvokeConfig(ctx context.Context, cfg Config, op string, p Params) ([]byte, error) {
	if !hasOp(op) {
		return nil, fmt.Errorf("op %s 不在 %s 声明集 %v", op, TypeName, Ops())
	}
	if err := p.Validate(op); err != nil {
		return nil, err
	}
	var ch interface {
		invoke(ctx context.Context, op string, p Params) ([]byte, error)
	}
	switch cfg.Channel {
	case ChannelCLI:
		ch = cliChannel{cfg: cfg}
	case ChannelHTTP, "":
		h := newHTTPChannel(cfg)
		ch = h
	default:
		return nil, fmt.Errorf("未知通道 %q（仅支持 cli|http）", cfg.Channel)
	}
	out, err := ch.invoke(ctx, op, p)
	if err != nil {
		return nil, fmt.Errorf("connectops-ldap %s(%s): %w", op, cfg.Channel, err)
	}
	return out, nil
}
