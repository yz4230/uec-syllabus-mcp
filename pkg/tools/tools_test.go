package tools_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/yz4230/uec-syllabus-mcp/pkg/syllabus"
	"github.com/yz4230/uec-syllabus-mcp/pkg/tools"
)

const catalogHTML = `<table><tr><td>1</td><td>前学期</td><td>前学期</td><td>月1</td><td>25131106</td><td><a href="33/33_25131106.html">知的学習システム</a></td><td>庄野 逸</td></tr></table>`
const detailHTML = `<table><tr><th>授業科目名<br>/Course title (Japanese)</th><td>知的学習システム</td></tr><tr><th>英文授業科目名<br>/Course title (English)</th><td>Advanced Topics in Machine Learning</td></tr><tr><th>主題および達成目標<br>/Themes and goals</th><td>機械学習を学ぶ。</td></tr></table>`

func TestMCPServerListsSearchesAndGetsSyllabus(t *testing.T) {
	sourceServer := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		response.Header().Set("Content-Type", "text/html; charset=utf-8")
		if strings.Contains(request.URL.Path, "33_25131106.html") {
			_, _ = response.Write([]byte(detailHTML))
			return
		}
		_, _ = response.Write([]byte(catalogHTML))
	}))
	t.Cleanup(sourceServer.Close)
	baseURL, _ := url.Parse(sourceServer.URL + "/")
	syllabusClient := syllabus.NewClient(syllabus.Config{BaseURL: baseURL, CacheTTL: time.Hour, Timeout: time.Second}, sourceServer.Client())
	server := mcp.NewServer(&mcp.Implementation{Name: "uec-syllabus-mcp-server-test", Version: "0.1.0"}, nil)
	tools.Register(server, syllabusClient)
	handler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server }, nil)
	mcpServer := httptest.NewServer(handler)
	t.Cleanup(mcpServer.Close)

	client := mcp.NewClient(&mcp.Implementation{Name: "uec-syllabus-mcp-client-test", Version: "0.1.0"}, nil)
	session, err := client.Connect(context.Background(), &mcp.StreamableClientTransport{Endpoint: mcpServer.URL}, nil)
	if err != nil {
		t.Fatalf("connect MCP client: %v", err)
	}
	t.Cleanup(func() { _ = session.Close() })

	listed, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools() error = %v", err)
	}
	names := map[string]bool{}
	for _, tool := range listed.Tools {
		names[tool.Name] = true
	}
	for _, name := range []string{"list_catalogs", "search_courses", "get_syllabus"} {
		if !names[name] {
			t.Fatalf("tool %q was not registered", name)
		}
	}

	listResult, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "list_catalogs", Arguments: map[string]any{"year": 2026}})
	if err != nil || listResult.IsError {
		t.Fatalf("list_catalogs = %#v, %v", listResult, err)
	}
	var listOutput tools.ListCatalogsOutput
	decodeStructuredContent(t, listResult.StructuredContent, &listOutput)
	if len(listOutput.Catalogs) != 2 {
		t.Fatalf("catalog output = %#v", listOutput)
	}

	searchResult, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "search_courses", Arguments: map[string]any{"query": "知的", "catalog_ids": []string{"33"}}})
	if err != nil || searchResult.IsError {
		t.Fatalf("search_courses = %#v, %v", searchResult, err)
	}
	var searchOutput tools.SearchCoursesOutput
	decodeStructuredContent(t, searchResult.StructuredContent, &searchOutput)
	if len(searchOutput.Courses) != 1 || searchOutput.Courses[0].CourseID != "2026:33:25131106" {
		t.Fatalf("search output = %#v", searchOutput)
	}

	detailResult, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: "get_syllabus", Arguments: map[string]any{"course_id": "2026:33:25131106"}})
	if err != nil || detailResult.IsError {
		t.Fatalf("get_syllabus = %#v, %v", detailResult, err)
	}
	var detailOutput tools.GetSyllabusOutput
	decodeStructuredContent(t, detailResult.StructuredContent, &detailOutput)
	if detailOutput.Syllabus == nil || detailOutput.Syllabus.TitleJA != "知的学習システム" {
		t.Fatalf("detail output = %#v", detailOutput)
	}
}

func decodeStructuredContent(t *testing.T, content any, target any) {
	t.Helper()
	data, err := json.Marshal(content)
	if err != nil {
		t.Fatalf("marshal structured content: %v", err)
	}
	if err := json.Unmarshal(data, target); err != nil {
		t.Fatalf("unmarshal structured content: %v", err)
	}
}
