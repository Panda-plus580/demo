# mcp-todo-server（Go 版）

使用官方 SDK [`github.com/modelcontextprotocol/go-sdk`](https://pkg.go.dev/github.com/modelcontextprotocol/go-sdk/mcp)，
通过 Streamable HTTP 暴露同一套能力。

## 环境要求

- Go 1.26.7+；`go.mod` 的 `go` 指令即为实际构建版本。
- `go version` 与 `go env GOROOT` 必须是同一版本。

## 运行

```bash
go run .              # 默认 http://127.0.0.1:3000/mcp
```

## 对外能力

| 类型   | 名称            | 说明                    |
| ------ | --------------- | ----------------------- |
| 工具   | `add_todo`      | 新增待办，返回该条 JSON |
| 工具   | `list_todos`    | 返回全部待办            |
| 工具   | `complete_todo` | 按 id 标记完成          |
| 资源   | `todos://all`   | 只读，返回全部待办 JSON |
| 提示词 | `daily_review`  | 生成回顾待办的提示词    |
