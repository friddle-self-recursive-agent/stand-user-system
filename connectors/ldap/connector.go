// Package ldap —— connectops-ldap：LDAP 用户系统工具调用域 OpsConnector 骨架。
// 定义与代码同仓（connector.md 规则 12）；cli 通道=ldap-utils 命令行，http 通道=LDAP REST 网关
// （sybran k8s 运行时默认）。凭据一律 Provider secret 引用式取值，实现侧零明文。
// 本文件=契约骨架（op 分派与双通道结构）；具体 LDAP 协议实现在落地轮按 objects/ 声明填充。
package ldap

import "fmt"

// TypeName 注册名。
const TypeName = "connectops-ldap"

// Version 实现版本。
const Version = "0.1.0"

// Ops op 集（⊆ WorkService ldap-user-system.tools 声明）。
func Ops() []string {
	return []string{"user-get", "user-auth", "group-get", "group-members", "user-search"}
}

// Invoke 执行一次 op（骨架：op 分派已定，通道实现落地轮填充——缺口显式报错不即兴）。
func Invoke(op string) ([]byte, error) {
	if !hasOp(op) {
		return nil, fmt.Errorf("op %s 不在 %s 声明集", op, TypeName)
	}
	return nil, fmt.Errorf("op %s 通道实现未落地（declared-deferred——按 objects/ 声明轮填充）", op)
}

func hasOp(op string) bool {
	for _, o := range Ops() {
		if o == op {
			return true
		}
	}
	return false
}
