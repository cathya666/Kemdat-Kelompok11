// Package anonymize turns raw participants into a k-anonymous, l-diverse release.
package anonymize

import (
	"onprem_release/internal/model"
	"onprem_release/internal/policy"
)

// Released is one row of the public release. PROVIDED.
// There is NO name and NO phone: direct identifiers never leave the server.
type Released struct {
	AgeRange        string `json:"age_range"`
	Gender          string `json:"gender"`
	PostalPrefix    string `json:"postal_prefix"`
	OccupationGroup string `json:"occupation_group"`
	HealthCondition string `json:"health_condition"`
}

// Report tells the reviewer what the release achieved. PROVIDED.
type Report struct {
	KTarget          int     `json:"k_target"`
	LTarget          int     `json:"l_target"`
	KAchieved        int     `json:"k_achieved"`
	LAchieved        int     `json:"l_achieved"`
	RowsIn           int     `json:"rows_in"`
	RowsOut          int     `json:"rows_out"`
	GroupsKept       int     `json:"groups_kept"`
	GroupsSuppressed int     `json:"groups_suppressed"`
	SuppressedPct    float64 `json:"suppressed_pct"`
}

// TASK R1 — generalize an age into a band of the given width, aligned at 0.
//   AgeRange(34, 10) = "30-39"      AgeRange(34, 20) = "20-39"      AgeRange(0, 10) = "0-9"
func AgeRange(age, width int) string {
	return "" // TODO
}

// TASK R2 — keep the first n characters of a postal code and mask the rest with "*".
//   PostalPrefix("40257", 3) = "402**"     PostalPrefix("40257", 0) = "*****"
// A code that is not longer than n is returned unchanged ("402", 3 -> "402").
func PostalPrefix(code string, n int) string {
	return "" // TODO
}

// TASK R3 — map an occupation to its group using the policy map;
// an occupation that is not in the map becomes "other".
func OccupationGroup(occupation string, groups map[string]string) string {
	return "" // TODO
}

// TASK R4 — build the release.
//
//  1. Generalize every participant into a Released row using rp.AgeBandWidth,
//     rp.PostalPrefixLen and rp.OccupationGroups (gender and health condition are kept).
//  2. Group the rows that share the same generalized quasi-identifiers
//     (age range, gender, postal prefix, occupation group). The health condition
//     is NOT part of the group key: it is the sensitive attribute.
//  3. Keep a group only if it has at least k rows (k-anonymity) AND at least l
//     DISTINCT health conditions (l-diversity). Otherwise suppress (drop) the whole group.
//  4. Return the kept rows and a Report:
//       KAchieved = size of the smallest kept group, LAchieved = fewest distinct conditions in a kept group,
//       RowsIn / RowsOut, GroupsKept / GroupsSuppressed,
//       SuppressedPct = (RowsIn-RowsOut)/RowsIn*100 rounded to 1 decimal (0 when RowsIn is 0).
//  5. The returned slice is never nil (use []Released{}), and sorted so the result is the same every time.
//
// Hints: a map whose key is a struct, len(), sort.Slice, math.Round.
// Run `go test ./internal/anonymize` until every test passes.
func Anonymize(rows []model.Participant, rp policy.ReleasePolicy, k, l int) ([]Released, Report) {
	return nil, Report{} // TODO
}
