package radio

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "write the reports in testdata/reports again")

// TestReports compares what the rules do to the saved sample with the reports in testdata/reports, so
// that a change to a rule shows which stations it adds and removes. To accept a change:
//
//	go test ./internal/radio -update
func TestReports(t *testing.T) {
	_, decisions := Clean(US(), readSample(t))

	for _, region := range []string{"US-CA", "US-UT", "US-WY"} {
		t.Run(region, func(t *testing.T) {
			got := report(region, decisions)
			file := filepath.Join("testdata", "reports", region+".md")

			if *update {
				if err := os.WriteFile(file, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}

			want, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			if got != string(want) {
				t.Errorf("%s is out of date. Run 'go test ./internal/radio -update' and review the difference", file)
			}
		})
	}
}

func readSample(t *testing.T) []DirectoryStation {
	t.Helper()

	file, err := os.Open(filepath.Join("testdata", "us-sample.json"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()

	stations, err := ReadDirectory(file)
	if err != nil {
		t.Fatal(err)
	}
	return stations
}

// report describes what each rule kept and dropped in a region, and why.
func report(region string, decisions []Decision) string {
	byRule := map[Rule][]Decision{}
	left := 0
	for _, decision := range decisions {
		if decision.Region == region {
			byRule[decision.DroppedBy] = append(byRule[decision.DroppedBy], decision)
			left++
		}
	}

	var text strings.Builder
	fmt.Fprintf(&text, "# %s\n\nWritten by `go test ./internal/radio -update`, from the saved sample.\n\n", region)
	fmt.Fprintf(&text, "%d stations listed, %d kept, %d dropped.\n\n", left, len(byRule[""]), left-len(byRule[""]))

	text.WriteString("| Rule | Dropped | Left |\n| --- | --- | --- |\n")
	rules := []Rule{RuleWorking, RuleHTTPS, RuleLocal, RuleDuplicate}
	for _, rule := range rules {
		left -= len(byRule[rule])
		fmt.Fprintf(&text, "| %s | %d | %d |\n", rule, len(byRule[rule]), left)
	}

	section := func(title string, decisions []Decision) {
		fmt.Fprintf(&text, "\n## %s (%d)\n\n", title, len(decisions))
		for _, decision := range decisions {
			fmt.Fprintf(&text, "- %s: %s\n", displayName(decision.Listed), decision.Reason)
		}
	}
	section("Kept", byRule[""])
	for _, rule := range rules {
		section("Dropped by "+string(rule), byRule[rule])
	}
	return text.String()
}
