// Package model defines the canonical, source-agnostic Job struct.
package model

import "time"

// Job is the canonical representation of a job posting,
// independent of any particular data source.
type Job struct {
	SourceID    string    `json:"source_id"`
	Source      string    `json:"source"`
	Title       string    `json:"title"`
	Employer    string    `json:"employer"`
	Field       []string  `json:"field"`
	Location    string    `json:"location"`
	PLZ         string    `json:"plz"`
	Lat         float64   `json:"lat"`
	Lon         float64   `json:"lon"`
	Career      string    `json:"career"`
	Pay         []string  `json:"pay"`
	Contract    string    `json:"contract"`
	PublishedAt string    `json:"published_at"` // YYYY-MM-DD
	Deadline    string    `json:"deadline"`     // YYYY-MM-DD
	ApplyVia    string    `json:"apply_via"`
	DescHTML    string    `json:"desc_html"`
	URL         string    `json:"url"`
	FetchedAt   time.Time `json:"fetched_at"`
	// P1: scoring — zero values when --score not used
	Score   int      `json:"score,omitempty"`
	Matched []string `json:"matched,omitempty"`
}
