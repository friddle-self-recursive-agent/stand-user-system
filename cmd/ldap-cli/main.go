// Command ldap-cli —— connectops-ldap 的 cli 信封薄壳（stand-user-system#3 部署侧落地）。
//
// 契约（ConnectorOps config.binary 信封）：
//
//	stdin  : {"op":"user-auth","payload":{"user":"friddle.l","password":"..."}}
//	stdout : {"ok":true,"result":{...}}          成功
//	         {"ok":false,"result":"<错误信息>"}   失败（校验错误/LDAP bind 拒绝）
//
// 调用方由 Scheme 生成目录参数。user-auth 使用用户绑定，目录查询使用声明的只读绑定。
// 密码通过 stdin 与受限的临时文件传递。
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/friddle-self-recursive-agent/stand-user-system/connectors/ldap"
)

// envelope stdin 信封。
type envelope struct {
	Op      string          `json:"op"`
	Payload json.RawMessage `json:"payload"`
}

// out stdout 信封。
type out struct {
	OK     bool `json:"ok"`
	Result any  `json:"result"`
}

func fail(err error) int {
	json.NewEncoder(os.Stdout).Encode(out{OK: false, Result: err.Error()})
	return 1
}

func main() {
	os.Exit(run())
}

func run() int {
	raw, err := io.ReadAll(os.Stdin)
	if err != nil {
		return fail(fmt.Errorf("读 stdin 失败: %v", err))
	}
	var env envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return fail(fmt.Errorf("stdin JSON 解析失败: %v", err))
	}
	if !ldap.HasOp(env.Op) {
		return fail(fmt.Errorf("op %s 不在声明集 %v", env.Op, ldap.Ops()))
	}
	var p ldap.Params
	if len(env.Payload) > 0 {
		if err := json.Unmarshal(env.Payload, &p); err != nil {
			return fail(fmt.Errorf("payload 解析失败: %v", err))
		}
	}
	// 兼容 user|uid 双词形：user-auth 以 uid 入参为主。
	if p.UID == "" {
		var alias struct {
			User string `json:"user"`
		}
		_ = json.Unmarshal(env.Payload, &alias)
		p.UID = alias.User
	}
	var declaration struct {
		Directory *struct {
			Address      string `json:"address"`
			BaseDN       string `json:"baseDN"`
			UsersOU      string `json:"usersOU"`
			GroupsOU     string `json:"groupsOU"`
			StartTLS     bool   `json:"startTLS"`
			BindDN       string `json:"bindDN"`
			BindPassword string `json:"bindPassword"`
			CAPEM        string `json:"caPEM"`
		} `json:"directory"`
	}
	if len(env.Payload) > 0 {
		if err := json.Unmarshal(env.Payload, &declaration); err != nil {
			return fail(fmt.Errorf("LDAP 目录声明不可解析"))
		}
	}
	var result []byte
	if d := declaration.Directory; d != nil {
		cfg := ldap.Config{Channel: ldap.ChannelCLI, Timeout: 10 * time.Second, Addr: d.Address, BaseDN: d.BaseDN,
			UsersOU: d.UsersOU, GroupsOU: d.GroupsOU, StartTLS: d.StartTLS, AdminDN: d.BindDN, AdminPass: d.BindPassword, CAPEM: d.CAPEM}
		if cfg.UsersOU == "" {
			cfg.UsersOU = "cn=users," + cfg.BaseDN
		}
		if cfg.GroupsOU == "" {
			cfg.GroupsOU = "cn=groups," + cfg.BaseDN
		}
		result, err = ldap.InvokeConfig(context.Background(), cfg, env.Op, p)
	} else {
		return fail(fmt.Errorf("LDAP 目录须由 Scheme 调用方声明"))
	}
	if err != nil {
		return fail(err)
	}
	// result 本身已是底层包产出的 JSON（含 authenticated 布尔），原样透传。
	var v any
	_ = json.Unmarshal(result, &v)
	json.NewEncoder(os.Stdout).Encode(out{OK: true, Result: v})
	return 0
}
