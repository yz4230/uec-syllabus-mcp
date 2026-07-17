package tools

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/yz4230/uec-syllabus-mcp/pkg/syllabus"
)

type Handler struct{ client *syllabus.Client }

func Register(server *mcp.Server, client *syllabus.Client) {
	handler := &Handler{client: client}
	mcp.AddTool(server, ListCatalogsTool, handler.ListCatalogs)
	mcp.AddTool(server, SearchCoursesTool, handler.SearchCourses)
	mcp.AddTool(server, GetSyllabusTool, handler.GetSyllabus)
}

func readOnlyAnnotations() *mcp.ToolAnnotations {
	return &mcp.ToolAnnotations{
		ReadOnlyHint:    true,
		DestructiveHint: new(false),
		IdempotentHint:  true,
		OpenWorldHint:   new(true),
	}
}

func textResult(text string) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}}
}
