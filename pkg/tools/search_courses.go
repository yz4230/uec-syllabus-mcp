package tools

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/yz4230/uec-syllabus-mcp/pkg/syllabus"
)

var SearchCoursesTool = &mcp.Tool{
	Name:        "search_courses",
	Title:       "Search UEC Courses",
	Description: "Search 2026 UEC courses by title, instructor, timetable code, catalog, term, day, or period. Returns course IDs for use with get_syllabus.",
	Annotations: readOnlyAnnotations(),
}

type SearchCoursesInput struct {
	Year          int      `json:"year,omitempty" jsonschema:"Academic year; defaults to and currently supports only 2026"`
	CatalogIDs    []string `json:"catalog_ids,omitempty" jsonschema:"Catalog IDs to search: 31 for undergraduate and 33 for master's; both when omitted"`
	Query         string   `json:"query,omitempty" jsonschema:"Partial course title, instructor name, or timetable code"`
	Terms         []string `json:"terms,omitempty" jsonschema:"Broad terms such as 前学期, 後学期, 春ターム, 夏ターム, 秋ターム, or 冬ターム"`
	OfferingTerms []string `json:"offering_terms,omitempty" jsonschema:"Exact offering terms such as 後学期集中"`
	Days          []string `json:"days,omitempty" jsonschema:"Days: mon, tue, wed, thu, fri, sat, sun, or other"`
	Periods       []int    `json:"periods,omitempty" jsonschema:"Class periods from 1 to 9"`
	Instructor    string   `json:"instructor,omitempty" jsonschema:"Partial instructor name"`
	Limit         int      `json:"limit,omitempty" jsonschema:"Maximum results from 1 to 50; defaults to 20"`
	Cursor        string   `json:"cursor,omitempty" jsonschema:"Opaque cursor returned by a previous search_courses call"`
}

type SearchCoursesOutput struct {
	Courses    []syllabus.Course `json:"courses"`
	Total      int               `json:"total"`
	NextCursor string            `json:"next_cursor,omitempty"`
}

func (h *Handler) SearchCourses(ctx context.Context, _ *mcp.CallToolRequest, input *SearchCoursesInput) (*mcp.CallToolResult, *SearchCoursesOutput, error) {
	if input == nil {
		input = &SearchCoursesInput{}
	}
	result, err := h.client.Search(ctx, syllabus.SearchOptions{
		Year: input.Year, CatalogIDs: input.CatalogIDs, Query: input.Query, Terms: input.Terms,
		OfferingTerms: input.OfferingTerms, Days: input.Days, Periods: input.Periods,
		Instructor: input.Instructor, Limit: input.Limit, Cursor: input.Cursor,
	})
	if err != nil {
		return nil, nil, err
	}
	var builder strings.Builder
	fmt.Fprintf(&builder, "Found %d matching courses; returning %d.\n", result.Total, len(result.Courses))
	for index, course := range result.Courses {
		fmt.Fprintf(&builder, "%d. [%s] %s — %s — %s — %s\n", index+1, course.CourseID, course.Title, course.InstructorsText, course.ScheduleText, course.OfferingTerm)
	}
	return textResult(builder.String()), &SearchCoursesOutput{Courses: result.Courses, Total: result.Total, NextCursor: result.NextCursor}, nil
}
