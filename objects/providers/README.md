# objects/providers/ —— Provider 声明面（R-PUB-4：template 与真实分离）

权威规则：core_design `rule/rule_pub.md` **R-PUB-4 开源声明面与本地运行时面物理分离；scheme 只出 template**。

## 口径

| 面 | 承载 | 本仓位置 |
|---|---|---|
| **开源声明面（GitHub）** | Provider 的 scheme 定义与 **template**（占位符词形：`<FEISHU_APP_ID>`、`<SMTP_HOST>` 等） | 本目录全部 `*.yaml`（含 `.template.yaml`） |
| **本地运行时面（部署侧）** | Provider 的**真实配置**：feishu appid/secret、SMTP 凭据、LDAP bind 账号密码——**只存部署侧 secretstore**（`secret:<name>`），永不入库 | 不在本仓（apply 落库 + secretstore） |

- **template 与真实分离是强制的**：两者**字段结构一致、取值不同**——template 用占位符/引用式取值（`secret:`/`vault:`/`env:`/`keychain:` 前缀），真实 scheme 只在部署侧把取值换为 secretstore 实名（如 `secret:feishu/app-secret`）。
- **secret 字段一律引用式取值，零明文**：任何能直接或间接登录外部系统的取值（id+secret 对、bind 密码、token）都不入公开仓；checker/lint 与人审都按此判。

## 文件清单

| 文件 | Provider | kind | 说明 |
|---|---|---|---|
| `provider-stand-user-system.yaml` | stand-user-system | generic | LDAP 目录/认证账号包（bind DN/密码/host/baseDn 全引用式 `secret:ldap/*`） |
| `provider-feishu.template.yaml` | feishu | im | 飞书账号包 template（占位符 `<FEISHU_APP_ID>`/`<FEISHU_APP_SECRET>`） |
| `provider-mail.template.yaml` | mail | email | SMTP 账号包 template（占位符 `<SMTP_HOST>`/`<SMTP_USER>`/`<SMTP_PASSWORD>`） |

## 最小可安装判据（R-PUB-4）

新读者 clone 本公开仓 → 按 template apply → 系统声明成立、连接器等待填 secret；**不需要任何私有文件**即可通过校验。
