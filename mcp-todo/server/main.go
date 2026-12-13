package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	serverName    = "todo-server-go"
	serverVersion = "0.1.0"
)

type addTodoInput struct {
	Title string `json:"title" jsonschema:"待办内容"`
}

type completeTodoInput struct {
	ID int `json:"id" jsonschema:"待办 id"`
}

type emptyInput struct{}

// newMCPServer 声明与 server.ts 相同的工具、资源和提示词。
func newMCPServer(store *todoStore) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    serverName,
		Version: serverVersion,
	}, nil)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "add_todo",
		Title:       "新增待办",
		Description: "创建一条待办事项并返回它",
	}, func(_ context.Context, _ *mcp.CallToolRequest, in addTodoInput) (*mcp.CallToolResult, any, error) {
		// zod 的 .min(1) 无法用 jsonschema tag 表达，改为在 handler 内校验。
		if in.Title == "" {
			return nil, nil, errors.New("title 不能为空")
		}
		return textResult(store.add(in.Title))
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_todos",
		Title:       "列出待办",
		Description: "列出当前所有待办事项",
	}, func(context.Context, *mcp.CallToolRequest, emptyInput) (*mcp.CallToolResult, any, error) {
		return textResult(store.list())
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "complete_todo",
		Title:       "完成待办",
		Description: "按 id 把一条待办标记为已完成",
	}, func(_ context.Context, _ *mcp.CallToolRequest, in completeTodoInput) (*mcp.CallToolResult, any, error) {
		// zod 的 .positive() 同样在 handler 内校验。
		if in.ID <= 0 {
			return nil, nil, errors.New("id 必须为正整数")
		}
		todo, ok := store.complete(in.ID)
		if !ok {
			return nil, nil, fmt.Errorf("未找到 id=%d 的待办", in.ID)
		}
		return textResult(todo)
	})

	// ── 资源：只读数据，给"应用"用 ─────────────────────────────
	server.AddResource(&mcp.Resource{
		URI:         "todos://all",
		Name:        "all-todos",
		Title:       "全部待办",
		Description: "以 JSON 返回全部待办",
		MIMEType:    "application/json",
	}, func(_ context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		text, err := indentJSON(store.list())
		if err != nil {
			return nil, err
		}
		return &mcp.ReadResourceResult{
			Contents: []*mcp.ResourceContents{{
				URI:      req.Params.URI,
				MIMEType: "application/json",
				Text:     text,
			}},
		}, nil
	})

	// ── 提示词模板：给"用户"用 ────────────────────────────────
	server.AddPrompt(&mcp.Prompt{
		Name:        "daily_review",
		Title:       "每日回顾",
		Description: "生成一段用于回顾待办的提示词",
		Arguments: []*mcp.PromptArgument{
			{Name: "focus", Description: "本次回顾关注点"},
		},
	}, func(_ context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		focus, ok := req.Params.Arguments["focus"]
		if !ok {
			focus = "整体进度"
		}
		todos, err := indentJSON(store.list())
		if err != nil {
			return nil, err
		}
		return &mcp.GetPromptResult{
			Messages: []*mcp.PromptMessage{{
				Role: "user",
				Content: &mcp.TextContent{
					Text: fmt.Sprintf("请帮我回顾以下待办：\n%s\n关注点：%s", todos, focus),
				},
			}},
		}, nil
	})

	return server
}

func textResult(v any) (*mcp.CallToolResult, any, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, nil, err
	}
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: string(b)}},
	}, nil, nil
}

func indentJSON(v any) (string, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	addr := "127.0.0.1:" + port

	store := newTodoStore()
	mux := http.NewServeMux()
	mux.Handle("/mcp", newHTTPHandler(store))

	log.Printf("MCP endpoint: http://%s/mcp", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

// newHTTPHandler 暴露无状态 Streamable HTTP 端点：
// 对应 TS 的 sessionIdGenerator: undefined + enableJsonResponse: true。
func newHTTPHandler(store *todoStore) http.Handler {
	return mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return newMCPServer(store)
	}, &mcp.StreamableHTTPOptions{
		Stateless:    true,
		JSONResponse: true,
	})
}
