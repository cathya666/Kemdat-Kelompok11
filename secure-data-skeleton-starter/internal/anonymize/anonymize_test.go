package anonymize

import (
	"math"
	"testing"

	"onprem_release/internal/model"
	"onprem_release/internal/policy"
)

func TestAgeRange(t *testing.T) {
	tests := []struct {
		age, width int
		want       string
	}{
		{34, 10, "30-39"},
		{34, 20, "20-39"},
		{30, 10, "30-39"},
		{39, 10, "30-39"},
		{40, 10, "40-49"},
		{0, 10, "0-9"},
		{65, 10, "60-69"},
		{34, 5, "30-34"},
	}
	for _, tt := range tests {
		if got := AgeRange(tt.age, tt.width); got != tt.want {
			t.Errorf("AgeRange(%d, %d) = %q, want %q", tt.age, tt.width, got, tt.want)
		}
	}
}

func TestPostalPrefix(t *testing.T) {
	tests := []struct {
		code string
		n    int
		want string
	}{
		{"40257", 3, "402**"},
		{"40257", 2, "40***"},
		{"40257", 5, "40257"},
		{"40257", 8, "40257"},
		{"40257", 0, "*****"},
		{"402", 3, "402"},
		{"40", 3, "40"},
	}
	for _, tt := range tests {
		if got := PostalPrefix(tt.code, tt.n); got != tt.want {
			t.Errorf("PostalPrefix(%q, %d) = %q, want %q", tt.code, tt.n, got, tt.want)
		}
	}
}

func TestOccupationGroup(t *testing.T) {
	groups := map[string]string{"nurse": "health", "teacher": "education"}
	if got := OccupationGroup("nurse", groups); got != "health" {
		t.Errorf("nurse -> %q, want health", got)
	}
	if got := OccupationGroup("pilot", groups); got != "other" {
		t.Errorf("unknown occupation -> %q, want other", got)
	}
}

func testPolicy() policy.ReleasePolicy {
	return policy.ReleasePolicy{
		AgeBandWidth:    10,
		PostalPrefixLen: 3,
		OccupationGroups: map[string]string{
			"nurse": "health", "doctor": "health", "teacher": "education",
		},
	}
}

func p(age int, gender, postal, occ, cond string) model.Participant {
	return model.Participant{Age: age, Gender: gender, PostalCode: postal, Occupation: occ, HealthCondition: cond}
}

func TestAnonymizeKeepsOnlyGroupsThatPassKAndL(t *testing.T) {
	rows := []model.Participant{
		// group A: 5 rows, 3 distinct conditions -> kept (k=5, l=2)
		p(31, "F", "40257", "nurse", "asthma"),
		p(32, "F", "40258", "doctor", "anemia"),
		p(33, "F", "40259", "nurse", "asthma"),
		p(34, "F", "40251", "doctor", "anemia"),
		p(35, "F", "40250", "nurse", "none"),
		// group B: only 3 rows -> fails k
		p(41, "M", "40130", "teacher", "none"),
		p(42, "M", "40131", "teacher", "asthma"),
		p(43, "M", "40132", "teacher", "anemia"),
		// group C: 5 rows but all the same condition -> fails l
		p(51, "M", "45360", "nurse", "diabetes"),
		p(52, "M", "45361", "nurse", "diabetes"),
		p(53, "M", "45362", "doctor", "diabetes"),
		p(54, "M", "45363", "doctor", "diabetes"),
		p(55, "M", "45364", "nurse", "diabetes"),
	}
	out, rep := Anonymize(rows, testPolicy(), 5, 2)

	if len(out) != 5 {
		t.Fatalf("released %d rows, want 5 (only group A)", len(out))
	}
	for _, r := range out {
		if r.AgeRange != "30-39" || r.PostalPrefix != "402**" || r.OccupationGroup != "health" || r.Gender != "F" {
			t.Errorf("row was not generalized as expected: %+v", r)
		}
	}
	want := Report{KTarget: 5, LTarget: 2, KAchieved: 5, LAchieved: 3, RowsIn: 13, RowsOut: 5, GroupsKept: 1, GroupsSuppressed: 2}
	got := rep
	got.SuppressedPct = want.SuppressedPct
	if got != want {
		t.Errorf("report = %+v, want %+v (ignoring suppressed_pct)", rep, want)
	}
	if math.Abs(rep.SuppressedPct-61.5) > 0.05 {
		t.Errorf("suppressed_pct = %v, want about 61.5", rep.SuppressedPct)
	}
}

func TestAnonymizeMergesRowsThatShareGeneralizedValues(t *testing.T) {
	rows := []model.Participant{
		p(31, "F", "40257", "nurse", "asthma"),
		p(38, "F", "40299", "doctor", "anemia"),
	}
	out, rep := Anonymize(rows, testPolicy(), 2, 2)
	if len(out) != 2 || rep.GroupsKept != 1 || rep.KAchieved != 2 || rep.LAchieved != 2 {
		t.Errorf("expected one group of 2 rows, got out=%d report=%+v", len(out), rep)
	}
}

func TestLOneKeepsAHomogeneousGroupLTwoRemovesIt(t *testing.T) {
	rows := []model.Participant{}
	for i := 0; i < 6; i++ {
		rows = append(rows, p(30+i, "F", "99001", "nurse", "asthma"))
	}
	if out, _ := Anonymize(rows, testPolicy(), 5, 1); len(out) != 6 {
		t.Errorf("with l=1 the group should be kept (k-anonymity alone), got %d rows", len(out))
	}
	if out, _ := Anonymize(rows, testPolicy(), 5, 2); len(out) != 0 {
		t.Errorf("with l=2 the group has one sensitive value and must be removed, got %d rows", len(out))
	}
}

func TestAnonymizeEmptyInput(t *testing.T) {
	out, rep := Anonymize(nil, testPolicy(), 5, 2)
	if out == nil || len(out) != 0 {
		t.Errorf("want an empty, non-nil slice, got %#v", out)
	}
	if rep.RowsIn != 0 || rep.RowsOut != 0 || rep.SuppressedPct != 0 {
		t.Errorf("unexpected report for empty input: %+v", rep)
	}
}
