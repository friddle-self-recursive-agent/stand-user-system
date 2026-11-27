---
name: desc
docType: Desc
scope: systems/ldap-user-system
---
# Desc — ldap-user-system

## overview

LDAP 用户目录系统（外部系统，经 WorkService 六面体纳管）：

- **user**：账号条目（uid/cn/mail/memberOf）
- **group**：群组条目（cn/member 列表）
- **boundary**：只提供目录数据与认证校验；业务授权判断归调用方系统

## boundaries

**是**：用户/组织数据的权威目录；认证校验通道。

**不是**：
- 不做业务侧 RBAC 判断（Role/Group 对象属各业务系统）
- 不存业务数据（只存身份与组织）
- 不经手明文凭据（bind 凭据走部署侧 secret 引用）
