package checks

import (
	"go/parser"
	"go/token"
	"path"
	"strconv"
	"strings"
	"testing"
)

const modulePath = "github.com/toomanyeduardos/rolabox-backend"

// TestPackageRules checks which package imports which, in every Go file of the repo, tests included.
func TestPackageRules(t *testing.T) {
	files := readRepo(t, func(name string) bool { return path.Ext(name) == ".go" })
	if len(files) == 0 {
		t.Fatal("found no Go files")
	}

	for name, text := range files {
		file, err := parser.ParseFile(token.NewFileSet(), name, text, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, spec := range file.Imports {
			imported, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				t.Fatal(err)
			}
			imported, ours := strings.CutPrefix(imported, modulePath+"/")
			if !ours {
				continue
			}
			if problem := importProblem(path.Dir(name), imported); problem != "" {
				t.Errorf("%s imports %s: %s", name, imported, problem)
			}
		}
	}
}

// importProblem says which rule is broken when one package of this repo imports another, or returns ""
// when it is allowed. Packages are named by their folder, such as "internal/radio".
func importProblem(importer, imported string) string {
	from, to := partOf(importer), partOf(imported)

	switch {
	case to == "cmd":
		return "nothing imports a package in cmd/ (ADR-001 rule 3)"
	case from == "internal/platform" && to != from:
		return "platform imports no other package of this repo (ADR-001 rule 1)"
	case isFeature(from) && to != from && to != "internal/platform":
		return "a feature imports only its own packages and platform (ADR-001 rule 2)"
	default:
		return ""
	}
}

// partOf returns the part of the repo that a package belongs to: "cmd", or a folder directly inside
// internal/, such as "internal/radio".
func partOf(pkg string) string {
	folders := strings.Split(pkg, "/")
	if folders[0] == "internal" && len(folders) > 1 {
		return "internal/" + folders[1]
	}
	return folders[0]
}

// isFeature reports whether a part is a feature: any folder in internal/ but these two.
func isFeature(part string) bool {
	return strings.HasPrefix(part, "internal/") && part != "internal/platform" && part != "internal/checks"
}

func TestImportProblem(t *testing.T) {
	tests := []struct {
		name     string
		importer string
		imported string
		wantRule string // empty when the import is allowed
	}{
		{"platform uses itself", "internal/platform/httpserver", "internal/platform/config", ""},
		{"platform uses a feature", "internal/platform/config", "internal/radio", "ADR-001 rule 1"},
		{"a feature uses platform", "internal/radio", "internal/platform/config", ""},
		{"a feature uses itself", "internal/radio", "internal/radio/us", ""},
		{"a feature uses another feature", "internal/radio", "internal/podcasts", "ADR-001 rule 2"},
		{"a similar name is another feature", "internal/radio", "internal/radiotools", "ADR-001 rule 2"},
		{"a feature uses the checks", "internal/radio", "internal/checks", "ADR-001 rule 2"},
		{"a program uses a feature", "cmd/api", "internal/radio", ""},
		{"a program uses platform", "cmd/api", "internal/platform/config", ""},
		{"a feature uses a program", "internal/radio", "cmd/api", "ADR-001 rule 3"},
		{"a program uses another program", "cmd/admin", "cmd/api/routes", "ADR-001 rule 3"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := importProblem(tt.importer, tt.imported)

			if tt.wantRule == "" && got != "" {
				t.Errorf("got %q, want it allowed", got)
			}
			if !strings.Contains(got, tt.wantRule) {
				t.Errorf("got %q, want it to name %s", got, tt.wantRule)
			}
		})
	}
}
