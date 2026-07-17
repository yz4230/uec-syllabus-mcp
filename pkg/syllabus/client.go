package syllabus

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type catalogCacheEntry struct {
	courses     []Course
	retrievedAt time.Time
}

type syllabusCacheEntry struct {
	syllabus    *Syllabus
	retrievedAt time.Time
}

type Client struct {
	config     Config
	httpClient *http.Client
	mu         sync.RWMutex
	catalogs   map[string]catalogCacheEntry
	syllabi    map[string]syllabusCacheEntry
}

type SearchOptions struct {
	Year          int
	CatalogIDs    []string
	Query         string
	Terms         []string
	OfferingTerms []string
	Days          []string
	Periods       []int
	Instructor    string
	Limit         int
	Cursor        string
}

type SearchResult struct {
	Courses    []Course `json:"courses"`
	Total      int      `json:"total"`
	NextCursor string   `json:"next_cursor,omitempty"`
}

func NewClient(config Config, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: config.Timeout}
	}
	return &Client{config: config, httpClient: httpClient, catalogs: make(map[string]catalogCacheEntry), syllabi: make(map[string]syllabusCacheEntry)}
}

func validateYear(year int) (int, error) {
	if year == 0 {
		year = SupportedYear
	}
	if year != SupportedYear {
		return 0, fmt.Errorf("unsupported year %d; only %d is currently available", year, SupportedYear)
	}
	return year, nil
}

func catalogDefinition(id string) (CatalogDefinition, bool) {
	for _, definition := range CatalogDefinitions {
		if definition.ID == id {
			return definition, true
		}
	}
	return CatalogDefinition{}, false
}

func (c *Client) catalogURL(year int, id string) *url.URL {
	reference, _ := url.Parse(fmt.Sprintf("%d/GakkiIchiran_%s_0.html", year, id))
	return c.config.BaseURL.ResolveReference(reference)
}

func (c *Client) fetch(ctx context.Context, target *url.URL) (io.ReadCloser, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", "uec-syllabus-mcp/0.1.0")
	response, err := c.httpClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("fetch %s: %w", target.Redacted(), err)
	}
	if response.StatusCode != http.StatusOK {
		response.Body.Close()
		return nil, fmt.Errorf("fetch %s: unexpected HTTP status %s", target.Redacted(), response.Status)
	}
	return response.Body, nil
}

func (c *Client) loadCatalog(ctx context.Context, year int, definition CatalogDefinition) ([]Course, time.Time, error) {
	key := fmt.Sprintf("%d:%s", year, definition.ID)
	now := time.Now()
	c.mu.RLock()
	entry, ok := c.catalogs[key]
	c.mu.RUnlock()
	if ok && now.Sub(entry.retrievedAt) < c.config.CacheTTL {
		return entry.courses, entry.retrievedAt, nil
	}
	target := c.catalogURL(year, definition.ID)
	body, err := c.fetch(ctx, target)
	if err != nil {
		if ok {
			return entry.courses, entry.retrievedAt, nil
		}
		return nil, time.Time{}, err
	}
	defer body.Close()
	courses, err := ParseCatalog(body, year, definition, target)
	if err != nil {
		if ok {
			return entry.courses, entry.retrievedAt, nil
		}
		return nil, time.Time{}, err
	}
	entry = catalogCacheEntry{courses: courses, retrievedAt: now}
	c.mu.Lock()
	c.catalogs[key] = entry
	c.mu.Unlock()
	return courses, now, nil
}

func (c *Client) ListCatalogs(ctx context.Context, year int) ([]Catalog, time.Time, error) {
	year, err := validateYear(year)
	if err != nil {
		return nil, time.Time{}, err
	}
	catalogs := make([]Catalog, 0, len(CatalogDefinitions))
	var newest time.Time
	for _, definition := range CatalogDefinitions {
		courses, retrievedAt, err := c.loadCatalog(ctx, year, definition)
		if err != nil {
			return nil, time.Time{}, err
		}
		if retrievedAt.After(newest) {
			newest = retrievedAt
		}
		seen := make(map[string]bool)
		terms := make([]string, 0)
		for _, course := range courses {
			if !seen[course.Term] {
				seen[course.Term] = true
				terms = append(terms, course.Term)
			}
		}
		catalogs = append(catalogs, Catalog{CatalogID: definition.ID, Name: definition.Name, Level: definition.Level, CourseCount: len(courses), AvailableTerms: terms, SourceURL: c.catalogURL(year, definition.ID).String()})
	}
	return catalogs, newest, nil
}

func containsString(values []string, candidate string) bool {
	if len(values) == 0 {
		return true
	}
	candidate = normalizeSearch(candidate)
	for _, value := range values {
		if normalizeSearch(value) == candidate {
			return true
		}
	}
	return false
}

func matchesSchedule(slots []ScheduleSlot, days []string, periods []int) bool {
	if len(days) == 0 && len(periods) == 0 {
		return true
	}
	for _, slot := range slots {
		dayOK := len(days) == 0 || containsString(days, slot.Day)
		periodOK := len(periods) == 0
		for _, period := range periods {
			if slot.Period == period {
				periodOK = true
			}
		}
		if dayOK && periodOK {
			return true
		}
	}
	return false
}

func courseScore(course Course, query string) int {
	if query == "" {
		return 0
	}
	query = normalizeSearch(query)
	fields := []string{course.Title, course.InstructorsText, course.TimetableCode}
	best := -1
	for _, field := range fields {
		field = normalizeSearch(field)
		switch {
		case field == query:
			best = max(best, 3)
		case strings.HasPrefix(field, query):
			best = max(best, 2)
		case strings.Contains(field, query):
			best = max(best, 1)
		}
	}
	return best
}

func decodeCursor(cursor string) (int, error) {
	if cursor == "" {
		return 0, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return 0, fmt.Errorf("invalid cursor")
	}
	offset, err := strconv.Atoi(string(raw))
	if err != nil || offset < 0 {
		return 0, fmt.Errorf("invalid cursor")
	}
	return offset, nil
}

func encodeCursor(offset int) string {
	return base64.RawURLEncoding.EncodeToString([]byte(strconv.Itoa(offset)))
}

func (c *Client) Search(ctx context.Context, options SearchOptions) (*SearchResult, error) {
	year, err := validateYear(options.Year)
	if err != nil {
		return nil, err
	}
	if options.Limit == 0 {
		options.Limit = 20
	}
	if options.Limit < 1 || options.Limit > 50 {
		return nil, fmt.Errorf("limit must be between 1 and 50")
	}
	validDays := map[string]bool{"mon": true, "tue": true, "wed": true, "thu": true, "fri": true, "sat": true, "sun": true, "other": true}
	for _, day := range options.Days {
		if !validDays[strings.ToLower(day)] {
			return nil, fmt.Errorf("unknown day %q; use mon, tue, wed, thu, fri, sat, sun, or other", day)
		}
	}
	for _, period := range options.Periods {
		if period < 1 || period > 9 {
			return nil, fmt.Errorf("period must be between 1 and 9, got %d", period)
		}
	}
	offset, err := decodeCursor(options.Cursor)
	if err != nil {
		return nil, err
	}
	definitions := CatalogDefinitions
	if len(options.CatalogIDs) > 0 {
		definitions = make([]CatalogDefinition, 0, len(options.CatalogIDs))
		for _, id := range options.CatalogIDs {
			definition, ok := catalogDefinition(id)
			if !ok {
				return nil, fmt.Errorf("unknown catalog_id %q; use 31 or 33", id)
			}
			definitions = append(definitions, definition)
		}
	}
	type scoredCourse struct {
		course Course
		score  int
		order  int
	}
	matches := make([]scoredCourse, 0)
	order := 0
	for _, definition := range definitions {
		courses, _, err := c.loadCatalog(ctx, year, definition)
		if err != nil {
			return nil, err
		}
		for _, course := range courses {
			score := courseScore(course, options.Query)
			if score < 0 || !containsString(options.Terms, course.Term) || !containsString(options.OfferingTerms, course.OfferingTerm) ||
				(options.Instructor != "" && !strings.Contains(normalizeSearch(course.InstructorsText), normalizeSearch(options.Instructor))) ||
				!matchesSchedule(course.ScheduleSlots, options.Days, options.Periods) {
				continue
			}
			matches = append(matches, scoredCourse{course: course, score: score, order: order})
			order++
		}
	}
	if options.Query != "" {
		sort.SliceStable(matches, func(i, j int) bool { return matches[i].score > matches[j].score })
	}
	result := &SearchResult{Total: len(matches), Courses: []Course{}}
	if offset >= len(matches) {
		return result, nil
	}
	end := min(offset+options.Limit, len(matches))
	for _, match := range matches[offset:end] {
		result.Courses = append(result.Courses, match.course)
	}
	if end < len(matches) {
		result.NextCursor = encodeCursor(end)
	}
	return result, nil
}

func ParseCourseID(courseID string) (int, CatalogDefinition, string, error) {
	parts := strings.Split(courseID, ":")
	if len(parts) != 3 {
		return 0, CatalogDefinition{}, "", fmt.Errorf("course_id must have the form year:catalog_id:timetable_code")
	}
	year, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, CatalogDefinition{}, "", fmt.Errorf("invalid year in course_id")
	}
	year, err = validateYear(year)
	if err != nil {
		return 0, CatalogDefinition{}, "", err
	}
	definition, ok := catalogDefinition(parts[1])
	if !ok {
		return 0, CatalogDefinition{}, "", fmt.Errorf("unknown catalog_id %q", parts[1])
	}
	if parts[2] == "" || strings.ContainsAny(parts[2], "/\\") {
		return 0, CatalogDefinition{}, "", fmt.Errorf("invalid timetable code")
	}
	return year, definition, parts[2], nil
}

func (c *Client) GetSyllabus(ctx context.Context, courseID string) (*Syllabus, error) {
	year, definition, code, err := ParseCourseID(courseID)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	c.mu.RLock()
	entry, ok := c.syllabi[courseID]
	c.mu.RUnlock()
	if ok && now.Sub(entry.retrievedAt) < c.config.CacheTTL {
		return entry.syllabus, nil
	}
	reference, _ := url.Parse(fmt.Sprintf("%d/%s/%s_%s.html", year, definition.ID, definition.ID, code))
	target := c.config.BaseURL.ResolveReference(reference)
	body, err := c.fetch(ctx, target)
	if err != nil {
		if ok {
			copy := *entry.syllabus
			copy.Source.Stale = true
			return &copy, nil
		}
		return nil, err
	}
	defer body.Close()
	result, err := ParseSyllabus(body, courseID, code, definition, year, target, now)
	if err != nil {
		if ok {
			copy := *entry.syllabus
			copy.Source.Stale = true
			return &copy, nil
		}
		return nil, err
	}
	c.mu.Lock()
	c.syllabi[courseID] = syllabusCacheEntry{syllabus: result, retrievedAt: now}
	c.mu.Unlock()
	return result, nil
}
