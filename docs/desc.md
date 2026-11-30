---
name: desc
docType: Desc
scope: systems/stand-user-system
---
# Desc — stand-user-system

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

## user scope（用户面）

本系统除目录/认证外，向用户与业务系统提供三类用户面能力（2026-11-30 演进为标准用户系统 stand-user-system）：

- **用户登录**：LDAP 认证通道（`connectops-ldap` op `user-auth`）为唯一登录校验源；凭据经 Provider secret 引用式取值，全程不经手明文。
- **绑定用户（三通道）**：平台账号 ↔ 外部身份绑定，`connectops-feishu` op `user-bind`（feishu openId）、`connectops-ldap` op `user-get`/`user-auth`（ldap uid）、`connectops-mail` op `mail-notify`（mail 通道验证/通知）——绑定关系属本系统数据面（WorkService feishu.entity user-binding）。
- **通知管理**：`connectops-feishu` op `notify-send`（im 通道）与 `connectops-mail` op `mail-notify`（email 通道，词形对齐 Notification `channel.kind: im|email`，core/scheme.yaml）；收件路由在 Provider/WorkService 配置面。

## interface 接入标注（2026-11-27 裁决：接入 builtin 契约只需用 ops 实现）

- `provides: {interface: user-directory, version: v1, impl: ops}` —— 契约归 builtin-user-system（core_design `systems/builtin/user-system/interfaces/user-directory.yaml`）。
- ops 实现 ⊇ 契约 op 集：`user-get / user-auth / user-search / group-get / group-members`（见 `objects/connector-ops/connectops-ldap.yaml` WorkService.tools，双通道 cli|http）。

## 接口授权（本系统自理——系统间相互直接调用是系统间自己的事情，跟 core 项目无关）

- 接入方需持 LDAP 服务账号（bind DN）方可查询/校验；授权粒度=目录读 + 自身认证校验。
- 凭据面：接入方账号与密码一律 Provider secret 引用式取值（`objects/providers/provider-stand-user-system.yaml`：`secret:ldap/bind-dn`、`secret:ldap/bind-password`），本仓永不落明文。
- 调用通道授权：cli（ldap-utils，运维会话）与 http（LDAP REST 网关，部署侧 k8s 运行时默认）同一 op 语义；网关侧鉴权由部署侧网关配置承担。
