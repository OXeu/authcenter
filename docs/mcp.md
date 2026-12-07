# MCP 接入

在支持 Streamable HTTP 的 MCP 客户端中添加 AuthCenter。用户完成 OAuth 授权后，客户端可以按用户当前权限管理应用、账号和设置。

## 快速开始

在 Cursor 等客户端添加 `https://auth.example/mcp`，然后在客户端点“认证”。客户端会自动发现 OAuth 端点并注册。登录并确认授权后，试用 `list_clients`。

如果已拿到绑定该 MCP 地址的 access token，可用下面的请求查看工具。正式客户端先调用 `initialize` 协商版本，后续使用协商出的版本头。

```sh
AUTH_URL=https://auth.example
MCP_TOKEN=ACCESS_TOKEN
curl -fsS "$AUTH_URL/mcp" \
  -H "Authorization: Bearer $MCP_TOKEN" \
  -H 'Content-Type: application/json' \
  -H 'Accept: application/json, text/event-stream' \
  -H 'MCP-Protocol-Version: 2025-11-25' \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"list_clients","arguments":{}}}'
```

成功示例（账号下暂无应用）。

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    "content": [{ "type": "text", "text": "{\"http_status\":200,\"body\":{\"clients\":[]}}" }],
    "structuredContent": {
      "http_status": 200,
      "body": { "clients": [] }
    }
  }
}
```

## OAuth 接入参数

| 环节       | 请求                                                                   | 参数或默认值                                                                                                    |
| ---------- | ---------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------- |
| 发现       | `GET /.well-known/oauth-protected-resource/mcp`                        | 无需认证。返回资源地址和授权服务器                                                                              |
| 动态注册   | `POST /oauth/register`，`Content-Type: application/json`               | `redirect_uris` 必填，含 1–20 个字符串。其他字段见下表                                                          |
| 浏览器授权 | `GET /oauth/authorize`                                                 | 提交 `client_id`、已登记的完整 `redirect_uri`、`resource`、S256 challenge 和 `state`。scope 默认 `mcp offline_access`（未启用刷新时仅为 `mcp`） |
| 换取令牌   | `POST /oauth/token`，`Content-Type: application/x-www-form-urlencoded` | 公开客户端提交 `client_id`、`grant_type=authorization_code`、`code`、`code_verifier`、原回调和相同的 `resource` |
| 刷新       | `POST /oauth/token`                                                    | 使用 `grant_type=refresh_token` 和 `refresh_token`，可省略 `resource`，提供时必须与原授权一致                     |

`resource` 须为实例公网地址加 `/mcp`。客户端须核对回调的 `state` 和 `iss`。也可以预先在“应用”注册客户端，机密客户端换码或刷新还需客户端密钥。

支持 `offline_access` 的客户端即使仅请求 `scope=mcp` 也会收到刷新令牌。MCP access token 有效期为 30 天（`expires_in: 2592000`），刷新令牌有效期为 90 天。每次成功刷新都会轮换刷新令牌并将其有效期重新延长至 90 天。

刷新时保留原授权的资源绑定，MCP 令牌不能用于 `/oauth/userinfo`。客户端应串行刷新并保存新令牌，重放已使用的刷新令牌会撤销相关授权。

动态注册的最小请求体为 `{"redirect_uris":["cursor://anysphere.cursor-mcp/oauth/callback"]}`。成功返回 201，响应含 `client_id`、实际授权范围及以下字段。

| 可选字段                     | 默认值与可用值                                     |
| ---------------------------- | -------------------------------------------------- |
| `client_name`                | `MCP client`，原值最多 128 字节                    |
| `grant_types`                | 默认 `["authorization_code", "refresh_token"]`，仅指定 `["authorization_code"]` 可关闭刷新 |
| `response_types`             | `["code"]`                                         |
| `token_endpoint_auth_method` | `"none"`                                           |
| `scope`                      | 默认 `"mcp offline_access"`。启用刷新时自动补充 `offline_access`；关闭刷新时仅允许 `mcp` |

注册原样保存回调字符串，接受客户端自定义协议。动态注册记录独立于应用列表，最后一份有效授权被撤销时会被清理。客户端遇到 `invalid_client` 时可重新连接并认证。

## 调用工具

用 `tools/list` 查看当前角色可用的工具和 JSON Schema。用 `tools/call` 提交工具名和 `arguments`。资源路径中的 `id` 用字符串，工具参数内的密钥编号或 TOTP 设备编号按 Schema 使用整数。

| 工具            | 参数示例                                                                       |
| --------------- | ------------------------------------------------------------------------------ |
| `create_client` | `{"name":"报表","redirect_uris":["https://app.example/callback"]}`             |
| `update_client` | `{"id":"CLIENT_ID","name":"新名称"}`                                           |
| `ban_user`      | `{"id":"42","duration":"30m"}` 或 `{"id":"42","until":"2030-01-01T00:00:00Z"}` |

创建应用时 `homepage` 和 `logo` 均可省略，`public` 默认 `false`。Logo 接受 PNG、JPEG、WebP 和 SVG 的标准 Base64 或对应的 Base64 Data URL。Logo 解码后最多 512 KiB，位图宽高各不超过 1024 像素。

更新只修改提交的字段，`homepage: ""` 清空主页，省略 Logo 或传空字符串则保留。用户封禁工具仅管理员可用，两个时间字段必须任选其一。

`structuredContent.http_status` 是对应管理 API 的状态。返回 204 时省略 `body`，API 错误会将 `isError` 设为 `true`。应用密钥和 API Key 只在创建或轮换时返回明文。工具适用的权限和字段详见 [HTTP API](/docs/api)。

邮箱变更或绑定的验证必须由发起操作的同一份 OAuth 授权完成。刷新令牌后仍可继续验证。更改密码、邮箱或移除 TOTP 会撤销授权，需要重新认证。

## 请求失败时

| 状态 | 检查项                                                                               |
| ---- | ------------------------------------------------------------------------------------ |
| 400  | 请求格式或协议版本错误。若工具执行失败，查看 `structuredContent.http_status`         |
| 401  | 令牌缺失、过期或绑定到其他资源。浏览器 Cookie、API Key 和普通 OAuth 令牌不能用于 MCP |
| 403  | 令牌缺少 `mcp` scope，或 `Origin` 与 `AC_PUBLIC_URL` 不一致                          |
| 405  | 已认证的 GET 或 DELETE。MCP 使用无状态 JSON 响应，无独立推送流或会话删除接口         |
| 429  | 动态注册达到来源 IP 的速率限制，每分钟最多 30 次                                     |

动态注册请求上限为 16 KiB，MCP 请求上限为 1 MiB。若没有 `Origin` 请求头，服务仍检查 Bearer 令牌、scope 和资源绑定。
