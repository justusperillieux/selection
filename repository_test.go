package selection_test

import (
	"errors"
	"os"
	"regexp"
	"strings"
	"testing"
)

// NFR-SEL-03
func TestModuleDeclaresGo125(t *testing.T) {
	goMod := readRepositoryFile(t, "go.mod")
	if !regexp.MustCompile(`(?m)^go 1\.25$`).MatchString(goMod) {
		t.Fatalf("go.mod must declare exactly go 1.25:\n%s", goMod)
	}
}

// NFR-SEL-03
func TestReadmeDeclaresGo125(t *testing.T) {
	readme := readRepositoryFile(t, "README.md")
	if !strings.Contains(readme, "Go 1.25 or newer") {
		t.Fatal("README.md must declare Go 1.25 or newer")
	}
}

func TestReadmeInstallsV010(t *testing.T) {
	readme := readRepositoryFile(t, "README.md")
	if !strings.Contains(readme, "go get github.com/justusperillieux/selection@v0.1.0") {
		t.Fatal("README.md must install selection at v0.1.0")
	}
}

// NFR-SEL-01, NFR-SEL-03
func TestCIExercisesEverySupportedGoVersionAndReleaseGate(t *testing.T) {
	workflow := readRepositoryFile(t, ".github/workflows/ci.yml")

	for _, version := range []string{"'1.25.x'", "'oldstable'", "'stable'"} {
		if !strings.Contains(workflow, version) {
			t.Errorf("CI matrix does not include Go %s", version)
		}
	}

	for _, command := range []string{
		"go mod verify",
		"go vet ./...",
		"go test -race -count=1 ./...",
		"go test -run '^$' -fuzz=FuzzRankDeterministic -fuzztime=5s .",
		"golangci/golangci-lint-action@",
	} {
		if !strings.Contains(workflow, command) {
			t.Errorf("CI workflow does not run %q", command)
		}
	}
}

func TestCIUsesNoSecretsOrPrivateModuleSettings(t *testing.T) {
	workflow := readRepositoryFile(t, ".github/workflows/ci.yml")
	for _, forbidden := range []string{"pull_request_target", "secrets.", "GOPRIVATE", "GONOSUMDB"} {
		if strings.Contains(workflow, forbidden) {
			t.Errorf("CI workflow must not contain %q", forbidden)
		}
	}
}

func TestCIRejectsUntidyModuleFiles(t *testing.T) {
	workflow := readRepositoryFile(t, ".github/workflows/ci.yml")
	for _, required := range []string{"go mod tidy", "git diff --exit-code -- go.mod"} {
		if !strings.Contains(workflow, required) {
			t.Errorf("CI workflow must run %q", required)
		}
	}
}

// NFR-SEL-02
func TestCIVerifiesDependencyBoundary(t *testing.T) {
	workflow := readRepositoryFile(t, ".github/workflows/ci.yml")
	for _, required := range []string{
		`go list -deps -f '{{if not .Standard}}{{.ImportPath}}{{end}}' ./...`,
		`test "${dependencies}" = "github.com/justusperillieux/selection"`,
	} {
		if !strings.Contains(workflow, required) {
			t.Errorf("CI workflow is missing dependency gate %q", required)
		}
	}
}

// NFR-SEL-02, NFR-SEL-03
func TestModuleHasNoRequirementsOrLocalOverrides(t *testing.T) {
	goMod := readRepositoryFile(t, "go.mod")
	if regexp.MustCompile(`(?m)^\s*replace\b`).MatchString(goMod) {
		t.Error("go.mod must not contain replace directives")
	}
	if regexp.MustCompile(`(?m)^\s*require\b`).MatchString(goMod) {
		t.Error("go.mod must not require other modules; selection uses only the standard library")
	}
	if _, err := os.Stat("go.work"); err == nil {
		t.Error("go.work must not be committed")
	} else if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("inspect go.work: %v", err)
	}
}

func readRepositoryFile(t *testing.T, name string) string {
	t.Helper()
	contents, err := os.ReadFile(name)
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return string(contents)
}
