---
name: goal
docType: Goal
scope: systems/ldap-user-system
---
# Goal — ldap-user-system

## intent

为 sybran 体系提供统一的用户认证与组织架构数据源：一台 LDAP 目录服务承载用户账号、群组与层级关系；sybran-agent 及业务系统经 ConnectorOps（cli/http 双通道）查询与校验，不直连目录。

## acceptance

- 用户/群组查询经 `connectops-ldap` ConnectorOps 完成（cli 或 http 模式，声明面切通道）
- bind 凭据只存部署侧 secret（引用式取值，本仓零明文）
- 服务健康探针（ldap ping / http /healthz）随 WorkService.runtime 声明回写 status
