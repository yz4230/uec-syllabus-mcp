package syllabus

import "time"

const SupportedYear = 2026

type CatalogDefinition struct {
	ID    string `json:"catalog_id"`
	Name  string `json:"name"`
	Level string `json:"level"`
}

var CatalogDefinitions = []CatalogDefinition{
	{ID: "31", Name: "情報理工学域", Level: "undergraduate"},
	{ID: "33", Name: "情報理工学研究科（博士前期課程）", Level: "master"},
}

type ScheduleSlot struct {
	Day    string `json:"day"`
	Period int    `json:"period,omitempty"`
}

type Course struct {
	CourseID        string            `json:"course_id"`
	Year            int               `json:"year"`
	Catalog         CatalogDefinition `json:"catalog"`
	TimetableCode   string            `json:"timetable_code"`
	Title           string            `json:"title"`
	Term            string            `json:"term"`
	OfferingTerm    string            `json:"offering_term"`
	ScheduleText    string            `json:"schedule_text"`
	ScheduleSlots   []ScheduleSlot    `json:"schedule_slots"`
	InstructorsText string            `json:"instructors_text"`
	SourceURL       string            `json:"source_url"`
}

type Catalog struct {
	CatalogID      string   `json:"catalog_id"`
	Name           string   `json:"name"`
	Level          string   `json:"level"`
	CourseCount    int      `json:"course_count"`
	AvailableTerms []string `json:"available_terms"`
	SourceURL      string   `json:"source_url"`
}

type SourceMetadata struct {
	URL         string    `json:"url"`
	RetrievedAt time.Time `json:"retrieved_at"`
	Stale       bool      `json:"stale"`
}

type Syllabus struct {
	CourseID               string            `json:"course_id"`
	TimetableCode          string            `json:"timetable_code"`
	Catalog                CatalogDefinition `json:"catalog"`
	TitleJA                string            `json:"title_ja"`
	TitleEN                string            `json:"title_en,omitempty"`
	AcademicYear           int               `json:"academic_year"`
	YearOffered            string            `json:"year_offered,omitempty"`
	Term                   string            `json:"term,omitempty"`
	Faculty                string            `json:"faculty,omitempty"`
	TeachingMethod         string            `json:"teaching_method,omitempty"`
	Credits                string            `json:"credits,omitempty"`
	ScheduleText           string            `json:"schedule_text,omitempty"`
	ScheduleSlots          []ScheduleSlot    `json:"schedule_slots,omitempty"`
	Category               string            `json:"category,omitempty"`
	Department             string            `json:"department,omitempty"`
	InstructorsText        string            `json:"instructors_text,omitempty"`
	Office                 string            `json:"office,omitempty"`
	Email                  string            `json:"email,omitempty"`
	CourseWebsite          string            `json:"course_website,omitempty"`
	LastUpdatedAt          string            `json:"last_updated_at,omitempty"`
	PublicationStatus      string            `json:"publication_status,omitempty"`
	ThemesAndGoals         string            `json:"themes_and_goals,omitempty"`
	Prerequisites          string            `json:"prerequisites,omitempty"`
	RecommendedPreparation string            `json:"recommended_preparation,omitempty"`
	TextbooksAndMaterials  string            `json:"textbooks_and_materials,omitempty"`
	CourseOutline          string            `json:"course_outline,omitempty"`
	DeliveryMode           string            `json:"delivery_mode,omitempty"`
	PracticalExperience    string            `json:"practical_experience,omitempty"`
	PreparationAndReview   string            `json:"preparation_and_review,omitempty"`
	EvaluationAndGrading   string            `json:"evaluation_and_grading,omitempty"`
	OfficeHours            string            `json:"office_hours,omitempty"`
	MessageForStudents     string            `json:"message_for_students,omitempty"`
	Others                 string            `json:"others,omitempty"`
	Keywords               string            `json:"keywords,omitempty"`
	Source                 SourceMetadata    `json:"source"`
}
