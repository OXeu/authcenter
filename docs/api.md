# OAuth 与管理 API

用管理 API 注册应用和管理账号，用 OAuth 端点授权、换取令牌和读取用户资料。两组接口使用各自的凭据。

## 快速开始

登录后在“API 密钥”创建带 `clients:write` 权限的 Key。将它填入 `AC_API_KEY`，再运行下面的命令注册一个机密客户端。

```sh
AUTH_URL=https://auth.example
AC_API_KEY=ac_YOUR_API_KEY
curl -fsS "$AUTH_URL/api/v1/clients" \
  -H "Authorization: Bearer $AC_API_KEY" \
  -H 'Content-Type: application/json' \
  -d '{"name":"示例应用","redirect_uris":["https://app.example/callback"]}'
```

HTTP 201 响应示例。请保存 `client.id` 和仅返回一次的 `client_secret`。

```json
{
  "client": {
    "id": "CLIENT_ID",
    "name": "示例应用",
    "owner_id": 7,
    "homepage": "",
    "has_logo": false,
    "redirect_uris": ["https://app.example/callback"],
    "public": false,
    "scopes": ["openid", "profile", "email", "offline_access", "mcp"],
    "disabled": false,
    "created_at": "2026-12-04T12:00:00Z"
  },
  "client_secret": "CLIENT_SECRET"
}
```

## 管理 API 认证

| 调用方式    | 请求头                                                                                   |
| ----------- | ---------------------------------------------------------------------------------------- |
| API Key     | `Authorization: Bearer ac_…`。无需 CSRF                                                  |
| 浏览器会话  | 携带 `ac_session` Cookie。写请求还需 `X-CSRF-Token`，取自 `GET /api/v1/me` 返回的 `csrf` |
| JSON 请求体 | `Content-Type: application/json`                                                         |

显式提供 `Authorization` 时，按该请求头认证。API Key 权限与所有者当前权限取交集。普通用户只能管理自己的应用和授权，用户管理与系统配置要求管理员身份。OAuth access token 可用于用户信息接口或 [MCP](/docs/mcp)，具体取决于获取令牌时的授权。

## 应用管理

| 字段            | POST 创建                                                                                            | PATCH 更新                         |
| --------------- | ---------------------------------------------------------------------------------------------------- | ---------------------------------- |
| `name`          | 必填。去掉首尾空白后须有内容，原值最多 100 字节                                                      | 可选，提供时规则相同               |
| `redirect_uris` | 必填。含 1–20 个字符串，按原值保存                                                                   | 可选，提供时替换整个列表           |
| `homepage`      | 可选，默认 `""`。支持 HTTPS，以及 localhost、回环地址或私有 IP 的 HTTP                               | 可选，传 `""` 清空                 |
| `logo`          | 可选。支持 PNG、JPEG、WebP 和 SVG 的标准 Base64 或对应的 Base64 Data URL                              | 可选，省略或传 `""` 时保留现有图片 |
| `public`        | 可选，默认 `false`。设为 `true` 时使用 S256 PKCE，响应中的 `client_secret` 为 `""`                   | 创建后固定                         |

Logo 解码后最多 512 KiB，位图宽高各不超过 1024 像素。Data URL 的类型须与图片一致，可用前缀为 `data:image/png;base64,`、`data:image/jpeg;base64,`、`data:image/webp;base64,` 和 `data:image/svg+xml;base64,`。缺少 Logo 时，图片接口返回 404，界面仍会显示应用名称。

PATCH 只修改提交的字段。以下请求仅改名称，返回 HTTP 200 和更新后的 `client` 对象本身。

```sh
curl -fsS -X PATCH "$AUTH_URL/api/v1/clients/CLIENT_ID" \
  -H "Authorization: Bearer $AC_API_KEY" \
  -H 'Content-Type: application/json' \
  -d '{"name":"报表服务"}'
```

| 请求                                         | API Key 权限     | 成功响应                                       |
| -------------------------------------------- | ---------------- | ---------------------------------------------- |
| `GET /api/v1/clients`                        | `clients:read`   | 200，`{"clients":[]}` 或应用列表               |
| `POST /api/v1/clients`                       | `clients:write`  | 201，应用与一次性返回的密钥                    |
| `PATCH /api/v1/clients/:id`                  | `clients:write`  | 200，更新后的应用                              |
| `DELETE /api/v1/clients/:id`                 | `clients:delete` | 204，应用及其令牌立即停用                      |
| `GET /applications/:id/logo`                 | 公开             | 200，PNG、JPEG、WebP 或 SVG                    |
| `GET /api/v1/clients/:id/secrets`            | `clients:read`   | 200，`secrets` 中每项包含 `id` 和 `created_at` |
| `POST /api/v1/clients/:id/secrets`           | `clients:write`  | 201，应用与新密钥                              |
| `DELETE /api/v1/clients/:id/secrets/:secret` | `clients:write`  | 204，删除一个密钥                              |

机密客户端最多可同时使用 10 个密钥，且至少保留一个。更换时先创建新密钥，让应用切换后再删除旧密钥。MCP 动态注册的客户端通过 [MCP 授权流程](/docs/mcp) 管理。

## 用户、授权与账号安全

封禁用 `PUT /api/v1/users/:id/ban`，需要管理员身份和 `users:write` 权限。以下两种 JSON 请求体任选其一。

| 字段       | 请求体示例                         | 含义                                                                |
| ---------- | ---------------------------------- | ------------------------------------------------------------------- |
| `duration` | `{"duration":"24h"}`               | 从服务端收到请求起封禁 24 小时。支持正数 Go 时长，如 `30m`、`1h30m` |
| `until`    | `{"until":"2030-01-01T00:00:00Z"}` | 封禁至指定的未来 RFC 3339 时间                                      |

封禁或解封成功返回 204。封禁立即撤销该用户的会话和令牌。用户到期后需重新登录。

| 请求                                                                   | 作用或请求字段                                                             |
| ---------------------------------------------------------------------- | -------------------------------------------------------------------------- |
| `GET /api/v1/me`                                                       | 读取名称、邮箱、头像、角色和 `csrf`                                        |
| `GET /api/v1/users`                                                    | 管理员列出用户，含 `banned` 和 `banned_until`                              |
| `PATCH /api/v1/users/:id`                                              | 管理员设定角色，必填 `role`，取值 `user` 或 `admin`                        |
| `DELETE /api/v1/users/:id`                                             | 管理员删除用户及其应用                                                     |
| `DELETE /api/v1/users/:id/ban`                                         | 管理员解封用户                                                             |
| `GET /api/v1/grants`                                                   | 列出自己的授权                                                             |
| `DELETE /api/v1/grants/:id`                                            | 撤销自己的授权及该授权下的令牌                                             |
| `GET /api/v1/account/security`                                         | 读取已绑定邮箱和身份验证器                                                 |
| `PUT /api/v1/account/password`                                         | 必填 `password`，已有密码时还需 `current_password`                         |
| `POST /api/v1/account/email` 或 `/api/v1/account/emails`               | 必填 `email`，已有密码时还需 `password`。返回 `request`                    |
| `POST /api/v1/account/email/verify` 或 `/api/v1/account/emails/verify` | 必填 `request` 和 `code`。单数路径将新邮箱设为主邮箱，复数路径保留原主邮箱 |
| `PUT /api/v1/account/emails/:id/primary`                               | 设为主邮箱。已有密码时需 `password`                                        |
| `DELETE /api/v1/account/emails/:id`                                    | 解绑附加邮箱。已有密码时需 `password`                                      |
| `PATCH /api/v1/account/totp/:id`                                       | 重命名身份验证器。必填 `name`，去掉首尾空白后为 1–100 字节                 |
| `DELETE /api/v1/account/totp`                                          | 必填 `code`。已有密码时需 `password`，绑定多台设备时需整数 `id`            |

账号安全操作对凭据的影响见[登录与安全](/docs/security)。系统配置接口见[运行配置](/docs/configuration)。

## API Key

| 请求                           | 请求字段或响应                                               |
| ------------------------------ | ------------------------------------------------------------ |
| `GET /api/v1/key-scopes`       | 返回可授予的 `permissions`                                   |
| `GET /api/v1/keys`             | 返回可管理的 Key 元数据                                      |
| `POST /api/v1/keys`            | 必填 `name`、`scopes`。可选未来时间 `expires_at`，默认无期限 |
| `PATCH /api/v1/keys/:id`       | 必填 `name`、`scopes`。空权限数组会禁用访问                  |
| `POST /api/v1/keys/:id/rotate` | 返回 `{"token":"ac_NEW_KEY"}`，旧 Key 立即失效               |
| `DELETE /api/v1/keys/:id`      | 撤销 Key，返回 204                                           |

创建示例为 `{"name":"自动化","scopes":["clients:read","clients:write"]}`。创建响应中的 `token` 只返回一次。Key 管理需要 `keys:read` 或 `keys:write`。用 API Key 只能管理同一所有者的 Key，且目标权限和有效期须在当前 Key 的授权范围内。

## OAuth 2.0

注册客户端后，在浏览器打开授权地址。下面是机密客户端示例，`state` 应由应用随机生成并在回调时核对。

```http
GET /oauth/authorize?client_id=CLIENT_ID&redirect_uri=https%3A%2F%2Fapp.example%2Fcallback&response_type=code&scope=profile%20email&state=RANDOM_STATE
```

| 参数                                      | 必填或默认值                                                                               |
| ----------------------------------------- | ------------------------------------------------------------------------------------------ |
| `client_id`                               | 必填，应用 ID                                                                              |
| `response_type`                           | 默认 `code`                                                                                |
| `redirect_uri`                            | 普通 OAuth 默认第一个已登记回调。显式提供时必须完整匹配                                    |
| `scope`                                   | 默认 `profile email`，对应姓名、头像、主邮箱及验证状态。加入 `offline_access` 申请刷新令牌 |
| `state`                                   | 可选，应用应生成并校验                                                                     |
| `code_challenge`、`code_challenge_method` | 公开客户端必填。用 S256 从 43–128 字符的 verifier 生成 challenge                           |

同意后，应用在回调收到 `code` 和原 `state`。拒绝时收到 `error=access_denied`。OIDC 和 MCP 的回调要求见各自的[身份验证](/docs/oidc)与 [MCP](/docs/mcp) 指南。

```sh
curl -fsS "$AUTH_URL/oauth/token" \
  -u 'CLIENT_ID:CLIENT_SECRET' \
  -d grant_type=authorization_code \
  -d code=AUTHORIZATION_CODE \
  --data-urlencode redirect_uri=https://app.example/callback
```

换码与撤销接口接受 `application/x-www-form-urlencoded`。机密客户端可改用表单中的 `client_id` 和 `client_secret`。公开客户端换码时传表单 `client_id` 和 `code_verifier`。机密客户端发送过 challenge 时也要提交 verifier。

```json
{
  "access_token": "ACCESS_TOKEN",
  "token_type": "Bearer",
  "expires_in": 3600,
  "scope": "profile email"
}
```

| 操作         | 请求                                                                                      |
| ------------ | ----------------------------------------------------------------------------------------- |
| 读取用户信息 | `GET /oauth/userinfo` 或 `POST /oauth/userinfo`，带 `Authorization: Bearer ACCESS_TOKEN`  |
| 刷新令牌     | `POST /oauth/token`，同样认证客户端，表单含 `grant_type=refresh_token` 和 `refresh_token` |
| 撤销授权     | `POST /oauth/revoke`，同样认证客户端，表单含 `token`。未知令牌也返回 200                  |
| 发现端点     | 匿名读取 `/.well-known/oauth-authorization-server`                                        |

`userinfo` 总是返回字符串 `sub` 和数字 `id`。按授权范围返回 `name`、`picture`、`avatar_url`、`email` 和 `email_verified`。

授权码 5 分钟有效且只能使用一次。普通 OAuth/OIDC access token 有效期为 1 小时（`expires_in: 3600`），绑定 MCP 资源的 access token 有效期为 30 天（`expires_in: 2592000`）。

普通 OAuth/OIDC 授予 `offline_access` 后才返回刷新令牌。MCP 客户端支持 `offline_access` 时，即使仅请求 `scope=mcp` 也会收到刷新令牌。MCP 动态注册默认启用刷新，显式仅指定 `authorization_code` 可关闭刷新。

刷新令牌有效期为 90 天，每次成功刷新都会轮换并重新延长有效期至 90 天。客户端应串行刷新并保存新值。刷新 MCP 令牌时可省略 `resource`，提供时必须与原授权一致，刷新后保留资源绑定。重放已使用的授权码或刷新令牌会撤销相关授权。

## 常见状态码

| 状态            | 含义                                                                  |
| --------------- | --------------------------------------------------------------------- |
| 200 / 201 / 204 | 读取或修改成功 / 创建成功 / 成功且无响应体                            |
| 400             | 参数或请求格式有误，例如回调不匹配、封禁截止时间已过                  |
| 401             | 缺少凭据，或 Key、客户端密钥、令牌已失效                              |
| 403             | 缺少权限、资源属于其他人，或浏览器写入的 CSRF 校验失败                |
| 404             | 资源不存在，或应用未设置 Logo                                         |
| 409             | 客户端密钥达到数量限制、尝试删除最后一个密钥，或 API Key 的版本已变更 |

OAuth 错误示例为 `{"error":"invalid_grant"}`。其中部分授权错误会以 `error` 参数传回已验证的回调地址。
