package domain

import "time"

type Severity string

const (
	SeverityLow    Severity = "low"
	SeverityMedium Severity = "medium"
	SeverityHigh   Severity = "high"
)

type ObservationStatus string

const (
	ObservationNew       ObservationStatus = "new"
	ObservationReviewed  ObservationStatus = "reviewed"
	ObservationScheduled ObservationStatus = "scheduled"
	ObservationClosed    ObservationStatus = "closed"
)

type InspectionStatus string

const (
	InspectionPlanned    InspectionStatus = "planned"
	InspectionInProgress InspectionStatus = "in_progress"
	InspectionCompleted  InspectionStatus = "completed"
)

type AdvisoryLevel string

const (
	AdvisoryInfo    AdvisoryLevel = "info"
	AdvisoryCaution AdvisoryLevel = "caution"
	AdvisoryDanger  AdvisoryLevel = "danger"
)

type AdvisoryStatus string

const (
	AdvisoryDraft     AdvisoryStatus = "draft"
	AdvisoryPublished AdvisoryStatus = "published"
)

type Trail struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Region     string    `json:"region"`
	Difficulty string    `json:"difficulty"`
	Open       bool      `json:"open"`
	UpdatedAt  time.Time `json:"updated_at"`
}
type Observation struct {
	ID         string            `json:"id"`
	TrailID    string            `json:"trail_id"`
	Reporter   string            `json:"reporter"`
	Note       string            `json:"note"`
	Severity   Severity          `json:"severity"`
	Tags       []string          `json:"tags"`
	Latitude   float64           `json:"latitude"`
	Longitude  float64           `json:"longitude"`
	Status     ObservationStatus `json:"status"`
	ReviewNote string            `json:"review_note,omitempty"`
	CreatedAt  time.Time         `json:"created_at"`
	ReviewedAt *time.Time        `json:"reviewed_at,omitempty"`
}
type ChecklistItem struct {
	Name    string `json:"name"`
	Passed  bool   `json:"passed"`
	Comment string `json:"comment"`
}
type Inspection struct {
	ID             string           `json:"id"`
	TrailID        string           `json:"trail_id"`
	ObservationIDs []string         `json:"observation_ids"`
	Ranger         string           `json:"ranger"`
	VisitDate      time.Time        `json:"visit_date"`
	Findings       string           `json:"findings"`
	Checklist      []ChecklistItem  `json:"checklist"`
	Status         InspectionStatus `json:"status"`
	CreatedAt      time.Time        `json:"created_at"`
	CompletedAt    *time.Time       `json:"completed_at,omitempty"`
}
type Advisory struct {
	ID          string         `json:"id"`
	TrailID     string         `json:"trail_id"`
	Headline    string         `json:"headline"`
	Body        string         `json:"body"`
	Level       AdvisoryLevel  `json:"level"`
	Status      AdvisoryStatus `json:"status"`
	PublishedAt *time.Time     `json:"published_at,omitempty"`
	ExpiresAt   time.Time      `json:"expires_at"`
	CreatedAt   time.Time      `json:"created_at"`
}
type TrailSummary struct {
	Trail             Trail         `json:"trail"`
	Risk              string        `json:"risk"`
	OpenObservations  []Observation `json:"open_observations"`
	RecentInspections []Inspection  `json:"recent_inspections"`
	ActiveAdvisories  []Advisory    `json:"active_advisories"`
	LastUpdated       time.Time     `json:"last_updated"`
}
