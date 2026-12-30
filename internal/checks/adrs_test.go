package checks

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const (
	adrFolder = "docs/adr"
	maxADRs   = 12
)

var (
	adrFileName = regexp.MustCompile(`^(\d{3})-.+\.md$`)
	adrStatus   = regexp.MustCompile(`(?m)^- \*\*Status:\*\* (.+)$`)
	adrRule     = regexp.MustCompile(`(?m)^(\d+)\. (.*)$`)

	// A row of the index: | [001](001-go-and-packages.md) | Area | Accepted |
	indexRow = regexp.MustCompile(`(?m)^\| \[(\d{3})\]\(([^)]+)\) \|.*\| *([^|]+?) *\|$`)

	// The first group is there to recognize the Android app's ADRs, which have the same numbers.
	citation = regexp.MustCompile(`(app's\s+)?ADR-(\d{3}),?\s+rules?\s+(\d+)`)
)

// adr is what the checks need to know about one ADR.
type adr struct {
	file   string
	status string
	rules  map[string]bool // each rule's number, and whether it is in force
}

func TestADRs(t *testing.T) {
	adrs := map[string]adr{}
	for name, text := range readRepo(t, func(name string) bool { return path.Dir(name) == adrFolder }) {
		match := adrFileName.FindStringSubmatch(path.Base(name))
		if match == nil {
			continue
		}
		if other, taken := adrs[match[1]]; taken {
			t.Errorf("%s and %s have the same number", other.file, path.Base(name))
		}
		adrs[match[1]] = parseADR(path.Base(name), text)
	}
	if len(adrs) == 0 {
		t.Fatal("found no ADRs")
	}

	if len(adrs) > maxADRs {
		t.Errorf("there are %d ADRs, and the limit is %d (ADR-000 rule 6)", len(adrs), maxADRs)
	}

	files := readRepo(t, func(string) bool { return true })
	for _, problem := range indexProblems(adrs, files[adrFolder+"/README.md"]) {
		t.Errorf("%s (ADR-000 rule 5)", problem)
	}
	for name, text := range files {
		for _, problem := range citationProblems(adrs, text) {
			t.Errorf("%s: %s (ADR-000 rule 7)", name, problem)
		}
	}
}

func parseADR(file, text string) adr {
	parsed := adr{file: file, rules: map[string]bool{}}
	if match := adrStatus.FindStringSubmatch(text); match != nil {
		parsed.status = match[1]
	}

	_, rules, _ := strings.Cut(text, "\n## Rules\n")
	for _, match := range adrRule.FindAllStringSubmatch(rules, -1) {
		parsed.rules[match[1]] = !strings.HasPrefix(match[2], "(Removed")
	}
	return parsed
}

// indexProblems compares the ADRs with the table in their README.
func indexProblems(adrs map[string]adr, readme string) []string {
	var problems []string
	listed := map[string]bool{}

	for _, row := range indexRow.FindAllStringSubmatch(readme, -1) {
		number, file, status := row[1], row[2], row[3]
		listed[number] = true

		switch found, exists := adrs[number]; {
		case !exists || found.file != file:
			problems = append(problems, fmt.Sprintf("the index lists %s, which doesn't exist", file))
		case found.status != status:
			problems = append(problems, fmt.Sprintf("the index says %s is %q, and the ADR says %q", file, status, found.status))
		}
	}
	for number, found := range adrs {
		if !listed[number] {
			problems = append(problems, fmt.Sprintf("%s isn't in the index", found.file))
		}
	}

	slices.Sort(problems)
	return problems
}

// citationProblems finds mentions of an ADR's rule that doesn't exist or is no longer in force.
func citationProblems(adrs map[string]adr, text string) []string {
	var problems []string
	for _, match := range citation.FindAllStringSubmatch(text, -1) {
		if match[1] != "" {
			continue
		}
		number, rule := match[2], match[3]

		inForce, exists := adrs[number].rules[rule]
		switch {
		case !exists:
			problems = append(problems, fmt.Sprintf("cites rule %s of ADR-%s, which doesn't exist", rule, number))
		case !inForce:
			problems = append(problems, fmt.Sprintf("cites rule %s of ADR-%s, which was removed", rule, number))
		}
	}
	return problems
}

func TestParseADR(t *testing.T) {
	text := "# Title\n\n- **Status:** Accepted\n\n1. Not a rule\n\n## Rules\n\n1. `[enforced]` One.\n2. (Removed 2027-01-01: why)\n"

	got := parseADR("001-example.md", text)

	if got.status != "Accepted" {
		t.Errorf("status = %q, want Accepted", got.status)
	}
	if len(got.rules) != 2 || !got.rules["1"] || got.rules["2"] {
		t.Errorf("rules = %v, want rule 1 in force and rule 2 not", got.rules)
	}
}

func TestIndexProblems(t *testing.T) {
	adrs := map[string]adr{"001": {file: "001-example.md", status: "Accepted"}}
	tests := []struct {
		name   string
		readme string
		want   []string
	}{
		{"listed", "| [001](001-example.md) | Area | Accepted |", nil},
		{"not listed", "", []string{"001-example.md isn't in the index"}},
		{
			"another status", "| [001](001-example.md) | Area | Deprecated |",
			[]string{`the index says 001-example.md is "Deprecated", and the ADR says "Accepted"`},
		},
		{
			"listed, but doesn't exist", "| [001](001-example.md) | Area | Accepted |\n| [002](002-gone.md) | Area | Accepted |",
			[]string{"the index lists 002-gone.md, which doesn't exist"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := indexProblems(adrs, tt.readme); !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCitationProblems(t *testing.T) {
	adrs := map[string]adr{"001": {rules: map[string]bool{"1": true, "2": false}}}

	// Built in pieces, or the check of the whole repo would read these examples as real mentions.
	cite := func(number, rule string) string { return "ADR-" + number + " rule " + rule }

	tests := []struct {
		name string
		text string
		want int
	}{
		{"a rule in force", cite("001", "1"), 0},
		{"a removed rule", cite("001", "2"), 1},
		{"a rule that doesn't exist", cite("001", "3"), 1},
		{"an ADR that doesn't exist", cite("009", "1"), 1},
		{"split over two lines", strings.Replace(cite("001", "3"), " rule", "\nrule", 1), 1},
		{"one of the Android app's ADRs", "the app's " + cite("009", "1"), 0},
		{"an ADR without a rule", "ADR-001 explains why", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := citationProblems(adrs, tt.text); len(got) != tt.want {
				t.Errorf("got %q, want %d problems", got, tt.want)
			}
		})
	}
}
