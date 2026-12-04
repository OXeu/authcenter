# AuthCenter 接入指南

AuthCenter 负责登录和授权。业务应用用 OAuth 2.0 获取用户同意后可访问的资料，也可以用 OpenID Connect 验证用户身份。管理员和自动化脚本可通过 HTTP API 或 MCP 管理应用和账号。

## 快速开始

将地址改成你的 AuthCenter 实例，查看可用的 OAuth 端点。此请求无需登录。

```sh
AUTH_URL=https://auth.example
curl -fsS "$AUTH_URL/.well-known/oauth-authorization-server"
```

返回 HTTP 200 和 JSON，其中包括以下字段。

```json
{
  "issuer": "https://auth.example",
  "authorization_endpoint": "https://auth.example/oauth/authorize",
  "token_endpoint": "https://auth.example/oauth/token",
  "userinfo_endpoint": "https://auth.example/oauth/userinfo"
}
```

## 选择接入方式

| 你想做什么                 | 从哪里开始                      | 使用的凭据                              |
| -------------------------- | ------------------------------- | --------------------------------------- |
| 让用户登录业务应用         | [OpenID Connect](/docs/oidc)    | 在“应用”登记客户端，申请 `openid`       |
| 在用户同意后读取其资料     | [OAuth 与管理 API](/docs/api)   | 通过授权码换取 access token             |
| 用脚本创建或修改应用       | [OAuth 与管理 API](/docs/api)   | 在“API 密钥”创建相应权限的 API Key      |
| 让 MCP 客户端代为管理      | [MCP](/docs/mcp)                | 完成 MCP 客户端的 OAuth 授权            |
| 部署 AuthCenter            | [运行配置](/docs/configuration) | AuthCenter 项目专用的 ConfigCenter 密钥 |
| 配置登录或处理账号安全问题 | [登录与安全](/docs/security)    | 浏览器会话或相应权限的 API Key          |

注册应用只需名称和至少一个回调地址，主页和 Logo 可以稍后补上。默认创建机密客户端，创建时请保存返回的密钥。公开客户端使用 S256 PKCE，无需密钥。

Logo 支持 PNG、JPEG、WebP 和 SVG，文件大小最多 512 KiB，位图宽高各不超过 1024 像素。
