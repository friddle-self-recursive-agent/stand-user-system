# ldap-user-system

sybran 的 LDAP 用户系统（ServiceDesc）——**用户认证/组织架构的独立系统**，默认导出 github（本仓即公开权威）。

## 定位（2026-11-27 用户裁决）

- sybran-agent 直接使用本系统做用户/组织数据源；系统本体以本仓承载（定义+连接器代码），运行时由 deploy-system 纳管。
- **运行时候配置和真实的分开**（硬红线）：本仓一切 YAML 只含声明与引用式取值（`secret:`/`env:`/`vault:` 前缀）——LDAP 主机、bind DN、bind 密码等真实值只存部署侧 secret 库/环境，**永不入 github**（R-PUB-1）。

## 目录

```
system.yaml               ServiceDesc 骨架（core/scheme.yaml kind: ServiceDesc 同构）
docs/                     Goal / Desc 设计文档（P1 一切皆文档）
objects/providers/        Provider 声明（secret 引用式取值，零明文）
objects/connector-ops/    ConnectorOps 挂载（mode 双通道声明）
connectors/ldap/          ldap OpsConnector 实现（cli=ldap-utils 命令行 | http=LDAP REST 网关）
instances/                ServiceInstance 落地占位
```

## Ops 双通道（connector.md 规则 11）

| mode | 传输 | 默认部署 |
|---|---|---|
| `cli` | 本机 ldap-utils（ldapsearch/ldapmodify） | 开发/运维会话 |
| `http` | LDAP REST 网关（sybran k8s 侧） | sybran-agent 运行时 |

## 生命周期

声明（本仓 objects/）→ 代码（connectors/）→ build 生效 → deploy-system 纳管 → sybran-agent 经 ConnectorOps 消费；每次变更必提交。
