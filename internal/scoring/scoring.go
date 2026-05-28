// Package scoring provides keyword-based title scoring and sorting for job listings.
package scoring

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/devcany/reticle-jobs/internal/model"
)

// Load reads a keywords.json file and returns the weight map.
// Returns a clear error if the file is missing or malformed.
func Load(path string) (map[string]int, error) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("keywords file not found: %s", path)
		}
		return nil, fmt.Errorf("open keywords file %s: %w", path, err)
	}
	defer f.Close()

	var weights map[string]int
	if err := json.NewDecoder(f).Decode(&weights); err != nil {
		return nil, fmt.Errorf("parse keywords file %s: %w", path, err)
	}
	if len(weights) == 0 {
		return nil, fmt.Errorf("keywords file %s is empty", path)
	}
	return weights, nil
}

// Score applies weighted keyword matching against each job's Title.
// Matching is case-insensitive; each keyword counts at most once per title.
// Returns a new slice with Score and Matched populated; original jobs unchanged.
func Score(jobs []model.Job, weights map[string]int) []model.Job {
	scored := make([]model.Job, len(jobs))
	copy(scored, jobs)

	for i := range scored {
		titleLower := strings.ToLower(scored[i].Title)
		var matched []string
		total := 0

		for kw, w := range weights {
			if strings.Contains(titleLower, strings.ToLower(kw)) {
				total += w
				matched = append(matched, kw)
			}
		}
		scored[i].Score = total
		scored[i].Matched = matched
	}
	return scored
}

// Sort sorts jobs descending by Score; ties broken by PublishedAt descending (newest first).
// Sorts in place.
func Sort(jobs []model.Job) {
	sort.SliceStable(jobs, func(i, j int) bool {
		if jobs[i].Score != jobs[j].Score {
			return jobs[i].Score > jobs[j].Score
		}
		// PublishedAt is YYYY-MM-DD — lexicographic sort works correctly.
		return jobs[i].PublishedAt > jobs[j].PublishedAt
	})
}
