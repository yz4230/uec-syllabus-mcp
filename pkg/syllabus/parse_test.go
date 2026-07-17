package syllabus

import (
	"net/url"
	"strings"
	"testing"
	"time"
)

const catalogFixture = `<html><body><table><tr><th>No.</th></tr><tr>
<td>1</td><td>春ﾀｰﾑ</td><td>春ﾀｰﾑ</td><td>月1, 木2</td><td>25131106</td>
<td><a href="33/33_25131106.html">知的学習システム</a></td><td>庄野 逸</td></tr></table></body></html>`

const syllabusFixture = `<html><body><table>
<tr><th>授業科目名<br>/Course title (Japanese)</th><td colspan="3">知的学習システム</td></tr>
<tr><th>英文授業科目名<br>/Course title (English)</th><td colspan="3">Advanced Topics in Machine Learning</td></tr>
<tr><th>開講年次<br>/Year offered</th><td>全学年</td><th>単位数<br>/Credits</th><td>2</td></tr>
<tr><th>開講学期<br>/Semester(s) offered</th><td>前学期</td><th>開講コース・課程<br>/Faculty offering the course</th><td>博士前期課程</td></tr>
<tr><th>曜限<br>/Day, Period</th><td colspan="3">月／Mon 1</td></tr>
<tr><th>主題および達成目標<br>/Themes and goals</th><td>機械学習の基礎。<br>データサイエンスを学ぶ。</td></tr>
<tr><th>キーワード<br>/Keywords</th><td>機械学習, Deep Learning</td></tr>
</table></body></html>`

func TestParseCatalog(t *testing.T) {
	base, _ := url.Parse("https://example.test/2026/GakkiIchiran_33_0.html")
	courses, err := ParseCatalog(strings.NewReader(catalogFixture), 2026, CatalogDefinitions[1], base)
	if err != nil || len(courses) != 1 {
		t.Fatalf("ParseCatalog() = %#v, %v", courses, err)
	}
	course := courses[0]
	if course.CourseID != "2026:33:25131106" || course.Term != "春ターム" || len(course.ScheduleSlots) != 2 {
		t.Fatalf("course = %#v", course)
	}
}

func TestParseSyllabus(t *testing.T) {
	source, _ := url.Parse("https://example.test/2026/33/33_25131106.html")
	got, err := ParseSyllabus(strings.NewReader(syllabusFixture), "2026:33:25131106", "25131106", CatalogDefinitions[1], 2026, source, time.Now())
	if err != nil {
		t.Fatalf("ParseSyllabus() error = %v", err)
	}
	if got.TitleEN != "Advanced Topics in Machine Learning" || got.Credits != "2" || !strings.Contains(got.ThemesAndGoals, "\n") {
		t.Fatalf("syllabus = %#v", got)
	}
}
