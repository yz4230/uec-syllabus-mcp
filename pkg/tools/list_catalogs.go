package tools

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/yz4230/uec-syllabus-mcp/pkg/syllabus"
)

var ListCatalogsTool = &mcp.Tool{
	Name:        "list_catalogs",
	Title:       "List UEC Syllabus Catalogs",
	Description: "List the supported UEC syllabus catalogs for 2026, including undergraduate and master's catalogs, course counts, and available terms. Use this before search_courses when the catalog ID is unknown.",
	Annotations: readOnlyAnnotations(),
}

type ListCatalogsInput struct {
	Year int `json:"year,omitempty" jsonschema:"Academic year; defaults to and currently supports only 2026"`
}

type ListCatalogsOutput struct {
	Year        int                `json:"year"`
	Catalogs    []syllabus.Catalog `json:"catalogs"`
	RetrievedAt time.Time          `json:"retrieved_at"`
}

func (h *Handler) ListCatalogs(ctx context.Context, _ *mcp.CallToolRequest, input *ListCatalogsInput) (*mcp.CallToolResult, *ListCatalogsOutput, error) {
	if input == nil {
		input = &ListCatalogsInput{}
	}
	catalogs, retrievedAt, err := h.client.ListCatalogs(ctx, input.Year)
	if err != nil {
		return nil, nil, err
	}
	year := input.Year
	if year == 0 {
		year = syllabus.SupportedYear
	}
	var builder strings.Builder
	fmt.Fprintf(&builder, "Available UEC syllabus catalogs for %d:\n", year)
	for _, catalog := range catalogs {
		fmt.Fprintf(&builder, "- [%s] %s: %d courses; terms: %s\n", catalog.CatalogID, catalog.Name, catalog.CourseCount, strings.Join(catalog.AvailableTerms, ", "))
	}
	return textResult(builder.String()), &ListCatalogsOutput{Year: year, Catalogs: catalogs, RetrievedAt: retrievedAt}, nil
}
