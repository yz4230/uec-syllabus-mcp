package syllabus

import (
	"fmt"
	"html"
	"io"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/text/unicode/norm"
)

var (
	spaceRE    = regexp.MustCompile(`\s+`)
	breakRE    = regexp.MustCompile(`(?i)<br\s*/?>`)
	tagRE      = regexp.MustCompile(`<[^>]+>`)
	scheduleRE = regexp.MustCompile(`([月火水木金土日])(?:／[A-Za-z]+)?\s*([1-9])`)
)

var dayNames = map[string]string{
	"月": "mon", "火": "tue", "水": "wed", "木": "thu", "金": "fri", "土": "sat", "日": "sun",
}

func cleanText(value string) string {
	return strings.TrimSpace(spaceRE.ReplaceAllString(value, " "))
}

func cleanMultilineHTML(value string) string {
	value = breakRE.ReplaceAllString(value, "\n")
	value = tagRE.ReplaceAllString(value, "")
	value = html.UnescapeString(value)
	lines := strings.Split(value, "\n")
	result := make([]string, 0, len(lines))
	for _, line := range lines {
		line = cleanText(line)
		if line != "" {
			result = append(result, line)
		}
	}
	return strings.Join(result, "\n")
}

func normalizeTerm(value string) string {
	value = cleanText(value)
	return strings.NewReplacer("春ﾀｰﾑ", "春ターム", "夏ﾀｰﾑ", "夏ターム", "秋ﾀｰﾑ", "秋ターム", "冬ﾀｰﾑ", "冬ターム").Replace(value)
}

func ParseSchedule(value string) []ScheduleSlot {
	matches := scheduleRE.FindAllStringSubmatch(value, -1)
	slots := make([]ScheduleSlot, 0, len(matches))
	for _, match := range matches {
		period, _ := strconv.Atoi(match[2])
		slots = append(slots, ScheduleSlot{Day: dayNames[match[1]], Period: period})
	}
	if len(slots) == 0 && strings.Contains(value, "他") {
		return []ScheduleSlot{{Day: "other"}}
	}
	return slots
}

func ParseCatalog(reader io.Reader, year int, definition CatalogDefinition, sourceURL *url.URL) ([]Course, error) {
	document, err := goquery.NewDocumentFromReader(reader)
	if err != nil {
		return nil, fmt.Errorf("parse catalog %s: %w", definition.ID, err)
	}
	courses := make([]Course, 0)
	document.Find("table tr").Each(func(_ int, row *goquery.Selection) {
		cells := row.ChildrenFiltered("td")
		if cells.Length() < 7 {
			return
		}
		code := cleanText(cells.Eq(4).Text())
		link := cells.Eq(5).Find("a[href]").First()
		href, ok := link.Attr("href")
		if code == "" || !ok {
			return
		}
		reference, parseErr := url.Parse(href)
		if parseErr != nil {
			return
		}
		schedule := cleanText(cells.Eq(3).Text())
		courses = append(courses, Course{
			CourseID:        fmt.Sprintf("%d:%s:%s", year, definition.ID, code),
			Year:            year,
			Catalog:         definition,
			TimetableCode:   code,
			Title:           cleanText(link.Text()),
			Term:            normalizeTerm(cells.Eq(1).Text()),
			OfferingTerm:    normalizeTerm(cells.Eq(2).Text()),
			ScheduleText:    schedule,
			ScheduleSlots:   ParseSchedule(schedule),
			InstructorsText: cleanText(cells.Eq(6).Text()),
			SourceURL:       sourceURL.ResolveReference(reference).String(),
		})
	})
	if len(courses) == 0 {
		return nil, fmt.Errorf("parse catalog %s: no course rows found", definition.ID)
	}
	return courses, nil
}

func labelKey(value string) string {
	var builder strings.Builder
	for _, r := range value {
		if unicode.IsSpace(r) {
			continue
		}
		builder.WriteRune(r)
	}
	return builder.String()
}

func ParseSyllabus(reader io.Reader, courseID, timetableCode string, definition CatalogDefinition, year int, sourceURL *url.URL, retrievedAt time.Time) (*Syllabus, error) {
	document, err := goquery.NewDocumentFromReader(reader)
	if err != nil {
		return nil, fmt.Errorf("parse syllabus %s: %w", courseID, err)
	}
	fields := make(map[string]string)
	document.Find("tr").Each(func(_ int, row *goquery.Selection) {
		row.Find("th").Each(func(_ int, heading *goquery.Selection) {
			cell := heading.NextFiltered("td")
			if cell.Length() == 0 {
				return
			}
			raw, htmlErr := cell.Html()
			if htmlErr != nil {
				return
			}
			fields[labelKey(heading.Text())] = cleanMultilineHTML(raw)
		})
	})
	get := func(prefix string) string {
		for key, value := range fields {
			if strings.HasPrefix(key, prefix) {
				return value
			}
		}
		return ""
	}
	title := get("授業科目名")
	if title == "" {
		return nil, fmt.Errorf("parse syllabus %s: course title not found", courseID)
	}
	return &Syllabus{
		CourseID: courseID, TimetableCode: timetableCode, Catalog: definition, TitleJA: title,
		TitleEN: get("英文授業科目名"), AcademicYear: year, YearOffered: get("開講年次"), Term: normalizeTerm(get("開講学期")),
		Faculty: get("開講コース・課程"), TeachingMethod: get("授業の方法"), Credits: get("単位数"),
		ScheduleText: get("曜限"), ScheduleSlots: ParseSchedule(get("曜限")), Category: get("科目区分"), Department: get("開講類・専攻"),
		InstructorsText: get("担当教員名"), Office: get("居室"), Email: get("公開E-mail"), CourseWebsite: get("授業関連Webページ"),
		LastUpdatedAt: get("更新日"), PublicationStatus: get("更新状況"), ThemesAndGoals: get("主題および達成目標"),
		Prerequisites: get("前もって履修しておくべき科目"), RecommendedPreparation: get("前もって履修しておくことが望ましい科目"),
		TextbooksAndMaterials: get("教科書等"), CourseOutline: get("授業内容とその進め方"), DeliveryMode: get("対面授業・遠隔授業の別"),
		PracticalExperience: get("実務経験を活かした授業内容"), PreparationAndReview: get("授業時間外の学習"),
		EvaluationAndGrading: get("成績評価方法および評価基準"), OfficeHours: get("オフィスアワー：授業相談"),
		MessageForStudents: get("学生へのメッセージ"), Others: get("その他"), Keywords: get("キーワード"),
		Source: SourceMetadata{URL: sourceURL.String(), RetrievedAt: retrievedAt},
	}, nil
}

func normalizeSearch(value string) string {
	return strings.ToLower(norm.NFKC.String(cleanText(value)))
}
