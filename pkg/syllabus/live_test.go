package syllabus

import (
	"context"
	"os"
	"testing"
)

func TestLiveUECSyllabus(t *testing.T) {
	if os.Getenv("UEC_SYLLABUS_LIVE_TEST") == "" {
		t.Skip("set UEC_SYLLABUS_LIVE_TEST=1 to access the public UEC syllabus")
	}
	config, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	client := NewClient(config, nil)
	catalogs, _, err := client.ListCatalogs(context.Background(), SupportedYear)
	if err != nil || len(catalogs) != 2 {
		t.Fatalf("ListCatalogs() = %#v, %v", catalogs, err)
	}
	result, err := client.Search(context.Background(), SearchOptions{Year: SupportedYear, CatalogIDs: []string{"33"}, Query: "知的学習システム", Limit: 5})
	if err != nil || len(result.Courses) == 0 {
		t.Fatalf("Search() = %#v, %v", result, err)
	}
	detail, err := client.GetSyllabus(context.Background(), result.Courses[0].CourseID)
	if err != nil || detail.TitleJA == "" || detail.CourseOutline == "" {
		t.Fatalf("GetSyllabus() = %#v, %v", detail, err)
	}
}
