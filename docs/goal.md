---
name: goal
docType: Goal
scope: systems/stand-user-system
---
# Goal — stand-user-system

## intent

为 业务体系提供统一的标准用户系统：一台 LDAP 目录服务承载用户账号、群组与层级关系（认证与组织架构数据源）；feishu/mail 双通知通道承载用户绑定与通知管理。业务 agent 及业务系统经 ConnectorOps（cli/http 双通道）查询、校验与通知，不直连目录或 IM/SMTP。

## acceptance

- 用户/群组查询与登录认证经 `connectops-ldap` ConnectorOps 完成（cli 或 http 模式，声明面切通道）
- 用户绑定（feishu/ldap/mail 三通道）经 `connectops-feishu`（user-bind）/`connectops-ldap`/`connectops-mail`（mail-notify）声明；绑定关系落本系统数据面
- 通知发送经 `connectops-feishu`（notify-send）/`connectops-mail`（mail-notify）双通道完成
- 一切凭据只存部署侧 secret（引用式取值，本仓零明文——R-PUB-1/R-PUB-4 template 与真实分离）
- 服务健康探针（ldap ping / http /healthz）随 WorkService.runtime 声明回写 status
