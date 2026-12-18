# stand-user-system

[独立用户工作台与跨 Pod 调用](docs/stand.md) · `go run github.com/friddle-self-recursive-agent/stand-user-system/cmd/stand@main` · 默认端口 `7813`

标准用户系统（ServiceDesc）——**用户认证/组织架构/用户绑定/通知管理的独立系统**，默认导出 github（本仓即公开权威）。

## 定位（2026-11-27 用户裁决；2026-11-30 由 ldap-user-system 演进更名）

- 业务 agent 直接使用本系统做用户/组织数据源；系统本体以本仓承载（定义+连接器代码），运行时由 deploy-system 纳管。
- **运行时候配置和真实的分开**（硬红线 R-PUB-1）：本仓一切 YAML 只含声明与引用式取值（`secret:`/`vault:`/`env:`/`keychain:` 前缀）——LDAP 主机、bind DN、bind 密码、feishu appid/secret、SMTP 凭据等真实值只存部署侧 secretstore/环境，**永不入 github**。
- **scheme 只出 template**（R-PUB-4）：开源声明面只放 Provider/ConnectorOps 的 scheme 定义与 template（占位符词形 `<FEISHU_APP_ID>` 等），真实 scheme 只存部署侧 secretstore，字段结构一致取值不同；判据=clone 后只靠 template + 文档即可声明出完整系统（详见 `objects/providers/README.md`）。

## 目录

```
system.yaml               ServiceDesc 骨架（core/scheme.yaml kind: ServiceDesc 同构；provides user-directory v1 impl: ops）
docs/                     Goal / Desc 设计文档（P1 一切皆文档；desc.md 含 user scope：登录/三通道绑定/通知管理）
interfaces/               user-directory 契约本地副本说明（契约归 builtin-user-system，本仓 impl: ops）
objects/providers/        Provider 声明（secret 引用式 + template 占位符，零明文；README 说明 R-PUB-4 口径）
objects/connector-ops/    ConnectorOps 挂载（connectops-ldap / connectops-feishu / connectops-mail，mode 双通道声明）
connectors/ldap/          ldap OpsConnector 实现（cli=ldap-utils 命令行 | http=LDAP REST 网关）
instances/                ServiceInstance 落地占位
```

## 连接器面

| ConnectorOps | op 面 | Provider | 通道实现 |
|---|---|---|---|
| `connectops-ldap` | user-get / user-auth / user-search / group-get / group-members / group-search | stand-user-system（generic，secret 引用式） | 本仓 connectors/ldap |
| `connectops-feishu` | user-bind / notify-send / contact-resolve | feishu（im，template） | 飞书 OpenAPI（声明骨架，落地轮填充） |
| `connectops-mail` | mail-send / mail-notify | mail（email，template） | [connectops-mail](https://github.com/friddle-self-recursive-agent/connectops-mail)（op=send-email 词形保留） |

## Ops 双通道（connector.md 规则 11）

| mode | 传输 | 默认部署 |
|---|---|---|
| `cli` | 本机 ldap-utils（ldapsearch/ldapmodify）/ lark-cli / smtp-cli | 开发/运维会话 |
| `http` | LDAP REST 网关 / 飞书 OpenAPI / SMTP REST 网关（部署侧 k8s 侧） | 业务 agent 运行时 |

## 生命周期

声明（本仓 objects/）→ 代码（connectors/）→ build 生效 → deploy-system 纳管 → 业务 agent 经 ConnectorOps 消费；每次变更必提交。

## LDAP 部署声明

cored 从根 Scheme 的 `spec.runtime.userSystem` 选择 LDAP 门户、绑定连接器和目录缓存时长。内置 CLI 通道从 `ldap` 段读取目录地址、Base DN、绑定引用和 TLS 设置。独立网关使用 `ldap.gatewayURL` 与 `ldap.gatewayTokenRef` 接入 cored。

安装或接入 LDAP 门户时须设置 `spec.runtime.userSystem.ldap.adminGroup`，填写要绑定 `global/admin` 的现有 LDAP 组名。cored 从目录核对成功登录者的组成员关系，并通过会话授予角色。组名随实例运行时配置提供。

`deploy/kubernetes.yaml` 提供独立 HTTPS 网关。网关读取挂载的 `scheme.yaml`，取同一根 Scheme 中的本地 LDAP 段与 `spec.runtime.userSystem.ldapGateway`。后者声明 `listen`、`tokenRef`、`certificateRef` 和 `keyRef`。凭据由 Secret 文件挂载，键名与 `secret:` 引用对应。网关证书使用 cored 信任的 CA 签发，名称与 Service 对应。
