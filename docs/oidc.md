# OpenID Connect 登录

业务应用可用 OpenID Connect 授权码流程登录用户。启用 RSA 签名并请求 `openid` 后，AuthCenter 会在换码响应中返回签名的 ID Token。

## 快速开始

在 ConfigCenter 配置 `AC_OIDC_SIGNING_KEYS` 并刷新实例后，先检查发现文档。此请求无需任何认证头。

```sh
AUTH_URL=https://auth.example
curl -fsS "$AUTH_URL/.well-known/openid-configuration"
```

HTTP 200 响应示例（仅列出相关字段）。

```json
{
  "issuer": "https://auth.example",
  "authorization_endpoint": "https://auth.example/oauth/authorize",
  "token_endpoint": "https://auth.example/oauth/token",
  "jwks_uri": "https://auth.example/oauth/jwks",
  "id_token_signing_alg_values_supported": ["RS256"]
}
```

在“应用”登记名称和回调地址即可，主页和 Logo 可省略。将发现文档中的 issuer 与客户端 ID 填到 OIDC 库中，机密客户端还要填创建时返回的密钥。选择授权码流程，scope 使用 `openid profile email`。

## 授权和换码

在浏览器打开下面的授权请求。示例参数需替换为真实值，尤其是每次生成的 `state` 和 `nonce`。

```http
GET /oauth/authorize?response_type=code&client_id=CLIENT_ID&redirect_uri=https%3A%2F%2Fapp.example%2Fcallback&scope=openid%20profile%20email&state=RANDOM_STATE&nonce=RANDOM_NONCE&code_challenge=CHALLENGE&code_challenge_method=S256
```

| 参数                                      | 必填与限制                                                                                                |
| ----------------------------------------- | --------------------------------------------------------------------------------------------------------- |
| `response_type`                           | 必填，`code`                                                                                              |
| `client_id`                               | 必填，已登记应用的 ID                                                                                     |
| `redirect_uri`                            | 必填，须完整匹配登记值。支持 HTTPS，以及本机回环或私有 IP 的 HTTP。公开客户端还可使用绝对的自定义协议 URI |
| `scope`                                   | 必须含 `openid`。可加 `profile`、`email` 或 `offline_access`                                              |
| `state`                                   | 可选，应用应随机生成并在回调校验                                                                          |
| `nonce`                                   | 可选，建议随机生成。提供时须为 1–1024 字节，ID Token 原样返回                                             |
| `code_challenge`、`code_challenge_method` | 公开客户端必填，方法为 `S256`。机密客户端可选                                                             |
| `prompt`                                  | 省略时按常规流程处理。可用 `consent` 或 `none`                                                            |

回调地址必须是绝对 URI，不含片段和用户凭据。换码时必须再次提供同一个 `redirect_uri`。以下是使用了 PKCE 的机密客户端请求。

```sh
curl -fsS "$AUTH_URL/oauth/token" \
  -u 'CLIENT_ID:CLIENT_SECRET' \
  -d grant_type=authorization_code \
  -d code=AUTHORIZATION_CODE \
  -d code_verifier=PKCE_VERIFIER \
  --data-urlencode redirect_uri=https://app.example/callback
```

换码表单使用 `application/x-www-form-urlencoded`。公开客户端用表单字段 `client_id` 代替 Basic 认证，并提供 verifier。机密客户端发送过 challenge 时也必须提供匹配的 verifier。

```json
{
  "access_token": "ACCESS_TOKEN",
  "token_type": "Bearer",
  "expires_in": 3600,
  "scope": "openid profile email",
  "id_token": "SIGNED_JWT"
}
```

## 验证身份

用发现文档的 `jwks_uri` 获取公钥。ID Token 签名算法为 RS256，指定签名密钥的 `kid`，有效期 5 分钟。客户端应校验签名、`iss`、`aud`、`exp`，以及传入过的 `nonce`。

`sub` 是稳定用户标识。授权 `profile` 后可读取姓名与头像，授权 `email` 后可读取主邮箱和真实的验证状态。用 `GET /oauth/userinfo` 或 `POST /oauth/userinfo` 读取资料时发送 `Authorization: Bearer ACCESS_TOKEN`，并核对返回的 `sub` 与 ID Token 一致。

| 响应 | 常见原因                                                                        |
| ---- | ------------------------------------------------------------------------------- |
| 200  | 发现、换码或读取用户信息成功                                                    |
| 302  | 浏览器继续登录或同意流程，或返回已登记回调。授权错误可能在回调的 `error` 参数中 |
| 400  | 授权参数有误、回调未登记，或授权码已用或不匹配                                  |
| 401  | 客户端认证失败，或用户信息接口收到无效令牌                                      |

缺少签名密钥时，发现文档不声明 `openid`，请求该 scope 会返回 `invalid_scope`。普通 OAuth 和 MCP 可继续使用。使用 `prompt=none` 时，未登录返回 `login_required`，仍需同意时返回 `consent_required`。刷新令牌会轮换，刷新响应不签发新 ID Token。

仅支持授权码流程。当前不接受 implicit、hybrid、`prompt=login`、`prompt=select_account`、`max_age`、`claims`、`id_token_hint` 或 Request Object。MCP 动态注册不能用于 OIDC，`openid` 也不能与 `mcp` 或资源绑定授权混用。

## 启用和轮换签名密钥

可用 OpenSSL 生成启动所需的 RSA 私钥。以下命令在仓库根目录运行，私钥只写入受限目录。

```sh
umask 077
mkdir -p .tmp/oidc
openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:3072 -out .tmp/oidc/signing.pem
openssl base64 -A -in .tmp/oidc/signing.pem -out .tmp/oidc/signing.b64
```

把 `signing.b64` 的完整内容写入 ConfigCenter 密钥项 `AC_OIDC_SIGNING_KEYS`。备份后刷新或重启所有实例，通过发现文档确认启用，再删除临时文件。

配置支持标准 Base64 编码的 PEM 集合，内含 1–5 个 2048–8192 位 RSA 私钥，可用 PKCS1 或 PKCS8。第一个密钥签发令牌，JWKS 公开集合中各密钥的公钥。所有实例使用同一份配置。

1. 将新密钥追加到末尾并刷新全部实例，让客户端先取得新公钥。
2. 等客户端 JWKS 缓存刷新，再把新密钥移到首位并刷新。
3. 待旧密钥签发的最后一枚 ID Token 过期，再考虑客户端允许的时钟偏差，之后可移除旧密钥。
