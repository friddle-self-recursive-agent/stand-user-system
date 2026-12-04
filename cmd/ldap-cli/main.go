// Command ldap-cli —— connectops-ldap 的 cli 信封薄壳（stand-user-system#3 部署侧落地）。
//
// 契约（ConnectorOps config.binary 信封）：
//
//	stdin  : {"op":"user-auth","payload":{"user":"friddle.l","password":"..."}}
//	stdout : {"ok":true,"result":{...}}          成功
//	         {"ok":false,"result":"<错误信息>"}   失败（校验错误/LDAP bind 拒绝）
//
// op 分派：user-auth 走 user bind（ldapwhoami）；其余 op 走 admin bind（ldapsearch，
// 需要 LDAP_ADMIN_DN/LDAP_ADMIN_PASS 环境变量注入）。凭据只经内存/子进程参数传递，
// 本命令与底层包零日志输出凭据。
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/friddle-self-recursive-agent/stand-user-system/connectors/ldap"
)

// envelope stdin 信封。
type envelope struct {
	Op      string          `json:"op"`
	Payload json.RawMessage `json:"payload"`
}

// out stdout 信封。
type out struct {
	OK     bool    `json:"ok"`
	Result any     `json:"result"`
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
	result, err := ldap.Invoke(env.Op, p)
	if err != nil {
		return fail(err)
	}
	// result 本身已是底层包产出的 JSON（含 authenticated 布尔），原样透传。
	var v any
	_ = json.Unmarshal(result, &v)
	json.NewEncoder(os.Stdout).Encode(out{OK: true, Result: v})
	return 0
}
