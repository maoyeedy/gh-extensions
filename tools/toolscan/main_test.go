package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestCommandsListsOnlyExternalInvocations(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		src  string
		want []string
	}{
		{
			"plain and piped calls",
			"go vet ./...\ngh extension list | awk '{print}'\n",
			[]string{"awk", "gh", "go"},
		},
		{"command substitution", "out=$(git rev-parse HEAD)\n", []string{"git"}},
		{"command -v probe", "command -v oxipng >/dev/null || exit 1\n", []string{"oxipng"}},
		{"builtins and keywords", "set -eu\ncd x\nprintf '%s' y\n[[ -f a ]] && echo b\n", nil},
		{"functions defined in the file", "helper() { sort; }\nhelper\n", []string{"sort"}},
		{"script paths and expansions", "scripts/build.sh\n\"$here/x.sh\"\n$tool run\n", nil},
		{
			"heredoc body is data",
			"cat >f <<EOF\nOutput x.txt\nSet Shell bash\nEOF\n",
			[]string{"cat"},
		},
		{
			"quoted program text is data",
			"perl -e 'open(my $in, \"<\", $p); print 1;'\n",
			[]string{"perl"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := commands(tt.src, tt.name)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, tt.want) {
				t.Fatalf("commands() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCheckFlagsManifestDriftBothWays(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		script   string
		manifest string
		want     []string // substrings of the error; nil means no drift
	}{
		{"in sync", "go test\n", "go required build\n", nil},
		{
			"indirect tool is not unused",
			"vhs t.tape\n",
			"vhs optional snap\nttyd optional via:vhs snap\n",
			nil,
		},
		{
			"undeclared command",
			"go test\nvhs t.tape\n",
			"go required build\n",
			[]string{"vhs (used in scripts/a.sh) is not declared"},
		},
		{
			"declared but unused",
			"go test\n",
			"go required build\nmagick optional shots\n",
			[]string{"magick is declared in tools.txt but nothing invokes it"},
		},
		{
			"justfile recipe bodies count",
			"",
			"go required build\n",
			[]string{"just (used in justfile) is not declared"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			mustWrite(t, filepath.Join(root, "scripts", "a.sh"), tt.script)
			mustWrite(t, filepath.Join(root, "tools.txt"), tt.manifest)
			if tt.name == "justfile recipe bodies count" {
				mustWrite(
					t,
					filepath.Join(root, "justfile"),
					"default:\n    just --list\n\ntest:\n    go test ./...\n",
				)
			}
			var out strings.Builder
			err := run([]string{"check", "tools.txt"}, root, &out)
			if tt.want == nil {
				if err != nil {
					t.Fatalf("check: %v, want no drift", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("check passed, want drift %v", tt.want)
			}
			for _, w := range tt.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("error %q does not mention %q", err, w)
				}
			}
		})
	}
}

func TestCheckFlagsMisePinDrift(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		mise string
		want string // substring of the error; "" means no drift
	}{
		{"matching pins", "[tools]\ngo = \"1.27.4\"\ngolangci-lint = \"2.15.0\"\n", ""},
		{
			"go differs from go.mod",
			"[tools]\ngo = \"1.26.0\"\n",
			"mise.toml pins go 1.26.0, repo pins 1.27.4",
		},
		{
			"golangci-lint differs from pin",
			"[tools]\ngolangci-lint = \"2.14.0\"\n",
			"pins golangci-lint 2.14.0, repo pins 2.15.0",
		},
		{
			"undeclared tool",
			"[tools]\nvhs = \"0.12.1\"\n",
			"mise.toml pins vhs, which tools.txt does not declare",
		},
		{"other sections ignored", "[env]\nFOO = \"1\"\n[tools]\ngo = \"1.27.4\"\n", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			mustWrite(t, filepath.Join(root, "scripts", "a.sh"), "go test\ngolangci-lint run\n")
			mustWrite(
				t,
				filepath.Join(root, "tools.txt"),
				"go required x\ngolangci-lint required x\n",
			)
			mustWrite(t, filepath.Join(root, "go.mod"), "module m\n\ngo 1.27.4\n")
			mustWrite(t, filepath.Join(root, ".golangci-lint-version"), "v2.15.0\n")
			mustWrite(t, filepath.Join(root, "mise.toml"), tt.mise)
			err := run([]string{"check", "tools.txt"}, root, &strings.Builder{})
			switch {
			case tt.want == "" && err != nil:
				t.Fatalf("check: %v, want no drift", err)
			case tt.want != "" && (err == nil || !strings.Contains(err.Error(), tt.want)):
				t.Fatalf("check error = %v, want it to mention %q", err, tt.want)
			}
		})
	}
}

func TestCheckMiseDriftNamesTheRepair(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "scripts", "a.sh"), "go test\n")
	mustWrite(t, filepath.Join(root, "tools.txt"), "go required x\n")
	mustWrite(t, filepath.Join(root, "go.mod"), "module m\n\ngo 1.27.4\n")
	mustWrite(t, filepath.Join(root, "mise.toml"), "[tools]\ngo = \"1.26.0\"\n")
	err := run([]string{"check", "tools.txt"}, root, &strings.Builder{})
	if err == nil || !strings.Contains(err.Error(), "just mise-sync") {
		t.Fatalf("check error = %v, want it to name `just mise-sync`", err)
	}
}

func TestSyncMiseRewritesOnlyDerivedPins(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		mise    string
		want    string
		changes int // versions rewritten
	}{
		{
			"stale go and golangci-lint pins are rewritten, hand-held pins are not",
			"# header\n[tools]\ngh = \"2.106.0\"\ngo = \"1.26.0\"\ngolangci-lint = \"2.14.0\"\njust = \"1.59.0\"\n",
			"# header\n[tools]\ngh = \"2.106.0\"\ngo = \"1.27.4\"\ngolangci-lint = \"2.15.0\"\njust = \"1.59.0\"\n",
			2,
		},
		{
			"matching pins are left byte for byte",
			"[tools]\ngo = \"1.27.4\"\n",
			"[tools]\ngo = \"1.27.4\"\n",
			0,
		},
		{
			"an absent go pin is not added back",
			"[tools]\ngh = \"2.106.0\"\n",
			"[tools]\ngh = \"2.106.0\"\n",
			0,
		},
		{
			"keys outside [tools] keep their value",
			"[env]\ngo = \"9.9.9\"\n[tools]\ngo = \"1.26.0\"\n",
			"[env]\ngo = \"9.9.9\"\n[tools]\ngo = \"1.27.4\"\n",
			1,
		},
		{
			"crlf line endings survive",
			"[tools]\r\ngo = \"1.26.0\"\r\n",
			"[tools]\r\ngo = \"1.27.4\"\r\n",
			1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			mustWrite(t, filepath.Join(root, "go.mod"), "module m\n\ngo 1.27.4\n")
			mustWrite(t, filepath.Join(root, ".golangci-lint-version"), "v2.15.0\n")
			mustWrite(t, filepath.Join(root, "mise.toml"), tt.mise)
			var out strings.Builder
			if err := run([]string{"sync"}, root, &out); err != nil {
				t.Fatalf("sync: %v", err)
			}
			got, err := os.ReadFile(filepath.Join(root, "mise.toml"))
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.want {
				t.Errorf("mise.toml after sync = %q, want %q", got, tt.want)
			}
			if n := strings.Count(out.String(), " -> "); n != tt.changes {
				t.Errorf("sync reported %d changes (%q), want %d", n, out.String(), tt.changes)
			}
		})
	}
}

func mustWrite(t *testing.T, path, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}
