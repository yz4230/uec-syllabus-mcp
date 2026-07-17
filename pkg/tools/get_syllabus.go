package tools

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/yz4230/uec-syllabus-mcp/pkg/syllabus"
)

var GetSyllabusTool = &mcp.Tool{
	Name:        "get_syllabus",
	Title:       "Get a UEC Syllabus",
	Description: "Fetch the full syllabus for a course_id returned by search_courses, including goals, prerequisites, schedule, materials, grading, and source metadata.",
	Annotations: readOnlyAnnotations(),
}

type GetSyllabusInput struct {
	CourseID string `json:"course_id" jsonschema:"Course ID returned by search_courses, for example 2026:33:25131106"`
}

type GetSyllabusOutput struct {
	Syllabus *syllabus.Syllabus `json:"syllabus"`
}

func (h *Handler) GetSyllabus(ctx context.Context, _ *mcp.CallToolRequest, input *GetSyllabusInput) (*mcp.CallToolResult, *GetSyllabusOutput, error) {
	if input == nil {
		input = &GetSyllabusInput{}
	}
	result, err := h.client.GetSyllabus(ctx, input.CourseID)
	if err != nil {
		return nil, nil, err
	}
	var builder strings.Builder
	fmt.Fprintf(&builder, "# %s\n\ncourse_id: %s\nsource_url: %s\n", result.TitleJA, result.CourseID, result.Source.URL)
	if result.TitleEN != "" {
		fmt.Fprintf(&builder, "english_title: %s\n", result.TitleEN)
	}
	if result.ThemesAndGoals != "" {
		fmt.Fprintf(&builder, "\n## Themes and goals\n%s\n", result.ThemesAndGoals)
	}
	if result.CourseOutline != "" {
		fmt.Fprintf(&builder, "\n## Course outline\n%s\n", result.CourseOutline)
	}
	if result.EvaluationAndGrading != "" {
		fmt.Fprintf(&builder, "\n## Evaluation and grading\n%s\n", result.EvaluationAndGrading)
	}
	return textResult(builder.String()), &GetSyllabusOutput{Syllabus: result}, nil
}
