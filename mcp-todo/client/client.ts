import { Client } from "@modelcontextprotocol/sdk/client/index.js";
import { StreamableHTTPClientTransport } from "@modelcontextprotocol/sdk/client/streamableHttp.js";

interface Todo {
  id: number;
  title: string;
  done: boolean;
}

const url = new URL(process.env.MCP_URL ?? "http://127.0.0.1:3000/mcp");

// name/version 会通过 initialize 发给服务端
const client = new Client({ name: "todo-client", version: "0.1.0" });

type ToolResult = Awaited<ReturnType<Client["callTool"]>>;

function textOf(result: ToolResult): string {
  if (!("content" in result) || !Array.isArray(result.content)) {
    return "";
  }
  return result.content
    .flatMap((block) => (block.type === "text" ? [block.text] : []))
    .join("\n");
}

function toolFailed(result: ToolResult): boolean {
  return "isError" in result && result.isError === true;
}

async function callTool(
  name: string,
  args: Record<string, unknown> = {}
): Promise<ToolResult> {
  const result = await client.callTool({ name, arguments: args });
  const text = textOf(result);
  if (toolFailed(result)) {
    throw new Error(`${name} 失败：${text}`);
  }
  console.log(`[client] ${name} =>`, text);
  return result;
}

function parseTodo(result: ToolResult): Todo {
  return JSON.parse(textOf(result)) as Todo;
}

async function main(): Promise<void> {
  const transport = new StreamableHTTPClientTransport(url);
  let connected = false;

  try {
    // 内部自动完成 initialize + notifications/initialized
    await client.connect(transport);
    connected = true;
    console.log(`[client] connected to ${url.href}`);
    console.log("[client] server:", client.getServerVersion());

    // 发现能力
    const { tools } = await client.listTools();
    console.log("[client] tools:", tools.map((tool) => tool.name).join(", "));

    // 调用工具
    parseTodo(await callTool("add_todo", { title: "从 client 创建的待办" }));
    const second = parseTodo(await callTool("add_todo", { title: "待完成" }));
    await callTool("complete_todo", { id: second.id });
    await callTool("list_todos");

    // 读资源
    const resource = await client.readResource({ uri: "todos://all" });
    const contents = resource.contents[0];
    if (!contents) {
      throw new Error("todos://all 返回了空内容");
    }
    console.log(
      "[client] resource =>",
      "text" in contents ? contents.text : JSON.stringify(contents)
    );

    // 取提示词
    const prompt = await client.getPrompt({
      name: "daily_review",
      arguments: { focus: "优先级" },
    });
    console.log("[client] prompt =>", prompt.messages);
  } finally {
    if (connected) {
      await client.close();
      console.log("[client] closed");
    }
  }
}

main().catch((error: unknown) => {
  console.error("[client] failed:", error);
  process.exitCode = 1;
});
