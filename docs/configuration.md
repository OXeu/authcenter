# 运行配置

AuthCenter 从 ConfigCenter 读取运行设置，包括数据库、登录方式和密钥。启动时，只需通过环境变量或 `.env.local` 指定 ConfigCenter 的连接信息。

## 快速开始

先在 ConfigCenter 为 AuthCenter 建立项目和环境，并发放具有 `config:read-secrets` 权限的项目密钥。以下示例检查服务启动后是否可访问。

```sh
curl -fsS http://127.0.0.1:8081/.well-known/oauth-authorization-server
```

本地启动步骤如下。

1. 在仓库根目录的 `.env.local` 填入连接信息。

   ```dotenv
   AC_CONFIGCENTER_URL=https://config.example.com
   AC_CONFIGCENTER_API_KEY=cc_PROJECT_KEY
   AC_CONFIGCENTER_ENVIRONMENT=production
   ```

2. 在 ConfigCenter 填写运行设置。只使用 GitHub 登录时设 `AC_LOCAL_LOGIN=false`，填写 `AC_OAUTH_CLIENT_ID`、`AC_OAUTH_CLIENT_SECRET` 和真实的首位管理员邮箱。
3. 运行 `make bootstrap`、`make build` 和 `./.tmp/bin/authcenter`，然后打开 `http://127.0.0.1:8081`。

| 引导参数                      | 必填或默认值                                                       |
| ----------------------------- | ------------------------------------------------------------------ |
| `AC_CONFIGCENTER_URL`         | 必填，ConfigCenter 地址                                            |
| `AC_CONFIGCENTER_API_KEY`     | 必填，填入 `cc_…` 原值。兼容旧名 `AC_CONFIGCENTER_KEY`，标准名优先 |
| `AC_CONFIGCENTER_ENVIRONMENT` | 可选，默认 `production`                                            |
| `AC_ENV_FILE`                 | 可选，默认 `.env.local`。已导出的环境变量优先                      |

SDK 自动发送 `Authorization: Bearer cc_…`，通过 `/values/reveal` 读取配置快照。读取或校验失败时服务无法启动。

## ConfigCenter 运行设置

| 设置                                                  | 默认值及要求                                                           |
| ----------------------------------------------------- | ---------------------------------------------------------------------- |
| `AC_ADDR`                                             | `127.0.0.1:8081`                                                       |
| `AC_PUBLIC_URL`                                       | `http://127.0.0.1:8081`。生产环境使用无路径的 HTTPS origin             |
| `AC_ENV`                                              | 默认空。设为 `production` 强制使用 HTTPS                               |
| `AC_DB_DRIVER`                                        | `sqlite`，也支持 `mysql`                                               |
| `AC_DB`                                               | `file:.tmp/authcenter.db`。MySQL 需填写 AuthCenter 独立库的 DSN        |
| `AC_LANGUAGES`                                        | `en,zh-CN`，第一项为默认语言                                           |
| `AC_LOCAL_LOGIN`                                      | `true`，启用密码加两步验证                                             |
| `AC_ALLOW_REGISTRATION`                               | `true`，允许新账号注册                                                 |
| `AC_ENCRYPTION_KEY`                                   | 本地密码登录必填。32 个随机字节的标准 Base64，所有实例共用             |
| `AC_RESEND_API_KEY`、`AC_RESEND_FROM`                 | 默认空。启用邮件验证码时填写 Resend Key 和已验证发件地址               |
| `AC_OAUTH_CLIENT_ID`、`AC_OAUTH_CLIENT_SECRET`        | 默认空。启用 GitHub 登录时填写                                         |
| `AC_OAUTH_ISSUER`                                     | `https://github.com/login/oauth`                                       |
| `AC_OAUTH_SCOPES`                                     | `read:user user:email`                                                 |
| `AC_OAUTH_REDIRECT_URL`                               | `AC_PUBLIC_URL` 加 `/oauth/callback`。在 GitHub OAuth App 中登记此地址 |
| `AC_BOOTSTRAP_ADMIN_EMAIL`、`AC_BOOTSTRAP_ADMIN_NAME` | `admin@localhost`、`admin`，仅首次初始化空数据库时使用                 |
| `AC_OAUTH_ADMIN_GROUPS`、`AC_OAUTH_GROUPS_CLAIM`      | `authcenter-admin`、`groups`，用于支持群组声明的上游身份提供方         |
| `AC_OAUTH_GROUP_MAP`                                  | 默认空。可选的 `group:role` 映射                                       |
| `AC_OIDC_SIGNING_KEYS`                                | 默认空。填入 RSA 私钥集合后启用 [OpenID Connect](/docs/oidc)           |

请持久保存 `AC_ENCRYPTION_KEY`。直接替换会使现有 TOTP 密钥无法解密。没有 Resend 时，已绑定 TOTP 的账号仍可使用其验证器，新密码账号无法通过邮件注册。

## 查看和应用设置

从用户菜单打开“后台设置”，也可以使用管理员 API Key。读取需要 `settings:read`，保存和刷新需要 `settings:write`。ConfigCenter 项目密钥写入时还需 `projects:read`、`environments:read` 和 `config:write`。

```sh
curl -fsS https://auth.example/api/v1/settings \
  -H 'Authorization: Bearer ac_SETTINGS_KEY'
```

| 请求                            | 参数及响应                                                                              |
| ------------------------------- | --------------------------------------------------------------------------------------- |
| `GET /api/v1/settings`          | 200，返回 `items`，其中敏感项仅显示是否已配置                                           |
| `PUT /api/v1/settings`          | JSON 必填 `values`，例如 `{"values":{"AC_ALLOW_REGISTRATION":"false"}}`。保存后返回 204 |
| `POST /api/v1/settings/refresh` | 无需请求体，返回 200，例如 `{"restart_required":["AC_ADDR"]}`                           |

在后台界面批量编辑时，敏感字段留空会保留原值。单独编辑该字段时，留空会清除。保存只写入 ConfigCenter，刷新后才会应用到当前实例。

监听端口、数据库、加密密钥和首次管理员配置需要重启。多实例请分别刷新或统一重启。当前实例无法读取、校验或应用新配置时会继续使用原配置。

| 状态      | 含义                                    |
| --------- | --------------------------------------- |
| 400       | 配置值不合法                            |
| 401 / 403 | 缺少管理凭据或设置权限                  |
| 502       | ConfigCenter 读取、保存或上游初始化失败 |
| 503       | 实例未连接配置中心                      |

## 生产与腾讯 SCF

生产使用共享数据库、HTTPS 和持久化密钥。部署到 SCF 时，在 ConfigCenter 将 `AC_ADDR` 设为 `0.0.0.0:9000`，数据库选 MySQL，并登记实际的 HTTPS 公网地址。

本地部署前按 `.env.example` 填写腾讯云凭据、地域、VPC 和子网，再执行以下命令。

```sh
make check
npm run deploy:scf
SCF_PUBLIC_URL=https://YOUR_FUNCTION.ap-guangzhou.tencentscf.com npm run verify:scf
```

部署脚本会在更新函数后配置固定内网出口 IP。它需要 Python 3 和 venv。函数包仅包含程序、启动脚本和 ConfigCenter 引导文件。失败日志位于 `.tmp/scf-deploy.log`。

| GitHub Actions 类型 | 配置项                                                                              |
| ------------------- | ----------------------------------------------------------------------------------- |
| Secret              | `TENCENT_SECRET_ID`、`TENCENT_SECRET_KEY`、`SCF_RUNTIME_ENV`                        |
| Variable            | `SCF_REGION`、`SCF_VPC_ID`、`SCF_SUBNET_ID`、`SCF_DEPLOY_ENABLED`、`SCF_PUBLIC_URL` |

`SCF_RUNTIME_ENV` 填写三项 ConfigCenter 连接参数。将 `SCF_DEPLOY_ENABLED` 设为 `true` 启用部署，`SCF_PUBLIC_URL` 须与 `AC_PUBLIC_URL` 一致。
