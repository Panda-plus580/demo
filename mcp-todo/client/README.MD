# mcp-todo-client（TS 版）

连接 [`../server`](../server)（Go 版 MCP Server）的 TypeScript 客户端，
使用官方 SDK [`@modelcontextprotocol/sdk`](https://github.com/modelcontextprotocol/typescript-sdk)
的 Streamable HTTP 传输。

## 环境要求

- Node.js 20+
- pnpm

## 安装与运行

先启动 Go 服务端：

```bash
cd ../server && go run .    # http://127.0.0.1:3000/mcp
```

再运行客户端：

```bash
pnpm install
pnpm start                                        # 默认 http://127.0.0.1:3000/mcp
```

## 脚本

| 命令             | 说明                    |
| ---------------- | ----------------------- |
| `pnpm start`     | 运行 `client.ts`        |
| `pnpm dev`       | tsx watch 模式          |
| `pnpm typecheck` | `tsc --noEmit` 类型检查 |

## 流程

1. `initialize` 握手（SDK 内部自动完成）
2. 列出工具 `add_todo` / `list_todos` / `complete_todo`
3. 新增两条待办，并完成其中一条
4. 读取资源 `todos://all`
5. 获取提示词 `daily_review`（参数 `focus`）
6. 关闭连接
