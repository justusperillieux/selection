package selection_test

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestModuleDeclaresGo122(t *testing.T) {
	goMod := readRepositoryFile(t, "go.mod")
	if !regexp.MustCompile(`(?m)^go 1\.22$`).MatchString(goMod) {
		t.Fatalf("go.mod must declare exactly go 1.22:\n%s", goMod)
	}
}

func TestReadmeDeclaresGo122(t *testing.T) {
	readme := readRepositoryFile(t, "README.md")
	if !strings.Contains(readme, "Go 1.22 or newer") {
		t.Fatal("README.md must declare Go 1.22 or newer")
	}
}

func TestReadmeInstallsV020(t *testing.T) {
	readme := readRepositoryFile(t, "README.md")
	if !strings.Contains(readme, "github.com/justusperillieux/go-selection@v0.2.0") {
		t.Fatal("README.md must install go-selection at v0.2.0")
	}
}

func TestCIExercisesEverySupportedGoVersionAndReleaseGate(t *testing.T) {
	workflow := readRepositoryFile(t, ".github/workflows/ci.yml")

	for _, version := range []string{"1.22.x", "1.23.x", "1.24.x", "1.25.x", "1.26.x"} {
		if !strings.Contains(workflow, `"`+version+`"`) {
			t.Errorf("CI matrix does not include Go %s", version)
		}
	}

	for _, command := range []string{
		"go mod download",
		"go mod verify",
		"go test -count=1 ./...",
		"go test -race -count=1 ./...",
		"go vet ./...",
		"go test -count=20 ./...",
		"go test -fuzz=FuzzRankDeterministic -fuzztime=5s .",
	} {
		if !strings.Contains(workflow, command) {
			t.Errorf("CI workflow does not run %q", command)
		}
	}
}

func TestCIUsesPrivateModuleTokenWithoutPrintingIt(t *testing.T) {
	workflow := readRepositoryFile(t, ".github/workflows/ci.yml")
	if !strings.Contains(workflow, "GO_MODULES_TOKEN: ${{ secrets.GO_MODULES_TOKEN }}") {
		t.Fatal("CI workflow must source GO_MODULES_TOKEN from Actions secrets")
	}
	if !strings.Contains(workflow, `url."https://x-access-token:${GO_MODULES_TOKEN}@github.com/justusperillieux/".insteadOf`) {
		t.Fatal("CI workflow must configure Git for private justusperillieux modules")
	}
	for _, forbidden := range []string{"echo ${GO_MODULES_TOKEN}", "echo $GO_MODULES_TOKEN", "set -x"} {
		if strings.Contains(workflow, forbidden) {
			t.Fatalf("CI workflow may expose GO_MODULES_TOKEN through %q", forbidden)
		}
	}
}

func TestCIUsesReadOnlyModuleMode(t *testing.T) {
	workflow := readRepositoryFile(t, ".github/workflows/ci.yml")
	if !strings.Contains(workflow, "GOFLAGS: -mod=readonly") {
		t.Fatal("CI workflow must run Go commands with read-only module files")
	}
}

func TestCIVerifiesResolvedPrivateVersionsAndDependencyBoundary(t *testing.T) {
	workflow := readRepositoryFile(t, ".github/workflows/ci.yml")
	for _, required := range []string{
		`go list -m -f '{{if not .Main}}{{.Path}} {{.Version}}{{end}}' all`,
		`github.com/justusperillieux/go-*`,
		`"v0.2.0"`,
		`go list -deps -f '{{if not .Standard}}{{.ImportPath}}{{end}}' ./...`,
		`test "${dependencies}" = "github.com/justusperillieux/go-selection"`,
	} {
		if !strings.Contains(workflow, required) {
			t.Errorf("CI workflow is missing dependency gate %q", required)
		}
	}
}

func TestPrivateModulesArePinnedToV020WithoutLocalOverrides(t *testing.T) {
	goMod := readRepositoryFile(t, "go.mod")
	if regexp.MustCompile(`(?m)^\s*replace\b`).MatchString(goMod) {
		t.Fatal("go.mod must not contain replace directives")
	}
	if _, err := os.Stat("go.work"); err == nil {
		t.Fatal("go.work must not be committed")
	} else if !os.IsNotExist(err) {
		t.Fatalf("inspect go.work: %v", err)
	}

	privateRequirement := regexp.MustCompile(`(?m)^\s*(?:require\s+)?(github\.com/justusperillieux/go-[^\s]+)\s+(v[^\s]+)`)
	for _, match := range privateRequirement.FindAllStringSubmatch(goMod, -1) {
		if match[2] != "v0.2.0" {
			t.Errorf("private module %s uses %s, want v0.2.0", match[1], match[2])
		}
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
