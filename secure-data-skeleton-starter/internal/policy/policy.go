// Package policy loads policy.json: the numbers your management plan decides.
// PROVIDED. The code reads these values; your report must justify them.
package policy

import (
	"encoding/json"
	"fmt"
	"os"
)

type ReleasePolicy struct {
	K                 int               `json:"k"`
	L                 int               `json:"l"`
	AgeBandWidth      int               `json:"age_band_width"`
	PostalPrefixLen   int               `json:"postal_prefix_len"`
	OccupationGroups  map[string]string `json:"occupation_groups"`
	MaxSuppressionPct float64           `json:"max_suppression_pct"`
}

type BackupPolicy struct {
	RPOHours       int `json:"rpo_hours"`
	RTOMinutes     int `json:"rto_minutes"`
	RetentionCount int `json:"retention_count"`
}

type Policy struct {
	Confirmed bool          `json:"confirmed"`
	Release   ReleasePolicy `json:"release"`
	Backup    BackupPolicy  `json:"backup"`
}

func Load(path string) (*Policy, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var p Policy
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	r, b := p.Release, p.Backup
	switch {
	case r.K < 5:
		return nil, fmt.Errorf("%s: release.k must be at least 5 (project rule)", path)
	case r.L < 2 || r.L > r.K:
		return nil, fmt.Errorf("%s: release.l must be between 2 and k (project rule)", path)
	case r.AgeBandWidth < 1:
		return nil, fmt.Errorf("%s: release.age_band_width must be at least 1", path)
	case r.PostalPrefixLen < 0:
		return nil, fmt.Errorf("%s: release.postal_prefix_len cannot be negative", path)
	case r.MaxSuppressionPct <= 0 || r.MaxSuppressionPct > 40:
		return nil, fmt.Errorf("%s: release.max_suppression_pct must be in (0, 40]: at least 60%% of the rows must be published (project rule)", path)
	case b.RPOHours < 1 || b.RTOMinutes < 1 || b.RetentionCount < 1:
		return nil, fmt.Errorf("%s: backup.rpo_hours, rto_minutes and retention_count must be at least 1", path)
	}
	return &p, nil
}
