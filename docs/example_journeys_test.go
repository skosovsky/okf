package docs_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/skosovsky/okf/graph"
	"github.com/skosovsky/okf/internal/mcpserver"
	"github.com/skosovsky/okf/internal/okfcli"
)

// Only execute reviewed argument vectors. Markdown is never passed to a shell.
func TestPublishedProjectWalkthrough(t *testing.T) {
	for _, tc := range []struct{ lang, dir, query, old string }{
		{"en", "", "48 hours operator", "previous rule required"},
		{"ru", "ru", "48 часов оператор", "прежнему правилу повторяли"},
	} {
		t.Run(tc.lang, func(t *testing.T) {
			// Arrange.
			repo := repositoryRoot(t)
			root := filepath.Join(repo, "examples", "project-knowledge", tc.lang)
			guide := readText(t, filepath.Join(repo, "docs", tc.dir, "quickstart.md"))
			skill := readText(t, filepath.Join(repo, "docs", tc.dir, "skill.md"))
			output := filepath.Join(t.TempDir(), "my-knowledge.html")
			readme := readText(t, filepath.Join(repo, map[string]string{"en": "README.md", "ru": "README.ru.md"}[tc.lang]))
			reference := readText(t, filepath.Join(repo, "docs", tc.dir, "reference.md"))
			for _, arg := range []string{
				`git clone --depth 1 https://github.com/skosovsky/okf.git "$demo_dir/src"`,
				`cd "$demo_dir/src"`, `go build -o "$demo_dir/okf" ./cmd/okf`,
				`"$demo_dir/okf" search examples/project-knowledge/` + tc.lang + ` --query "` + tc.query + `" --limit 5`,
				`"$demo_dir/okf" impact examples/project-knowledge/` + tc.lang + ` --id source-material --depth 2`,
			} {
				if !strings.Contains(readme, arg) {
					t.Errorf("missing README step %q", arg)
				}
			}
			if !strings.Contains(reference, "notes=examples/project-knowledge/"+tc.lang) || !strings.Contains(reference, `okf search "$notes" --query "`+tc.query+`"`) {
				t.Error("CLI reference does not use the tested folder and query")
			}
			validation := "--spec 0.3 --strict --check-links --check-orphans --as-of 2026-11-27 --max-warnings=1"
			if !strings.Contains(skill, "okf validate --path knowledge "+validation) || !strings.Contains(skill, "retry-policy-current.md") || !strings.Contains(skill, "48") {
				t.Error("skill must use the reviewed rule, validation profile and reference date")
			}
			if !strings.Contains(guide, "examples/project-knowledge/"+tc.lang) {
				t.Error("missing localized bundle path")
			}
			for _, step := range []struct {
				args []string
				want string
			}{
				{append([]string{"validate", "--path", root}, strings.Fields(validation)...), "Result: PASS (0 errors, 1 warnings"},
				{[]string{"view", root, "--output", output, "--as-of", "2026-11-27", "--lang", tc.lang}, ""},
				{[]string{"search", root, "--query", tc.query, "--limit", "5"}, "retry-policy-current.md"},
				{[]string{"search", root, "--query", tc.old, "--current-only"}, `Current replacement: "retry-policy-current"`},
				{[]string{"impact", root, "--id", "source-material", "--depth", "2"}, `"operator-handoff" --markdown--> "retry-policy-current"`},
			} {
				var args []string
				for _, word := range step.args {
					switch word {
					case root:
						word = `"$demo_dir/my-knowledge"`
					case output:
						word = `"$demo_dir/my-knowledge.html"`
					case tc.query, tc.old:
						word = `"` + word + `"`
					}
					args = append(args, word)
				}
				command := `"$demo_dir/okf" ` + strings.Join(args, " ")
				if !strings.Contains("\n"+guide+"\n", "\n"+command+"\n") {
					t.Errorf("missing tested command %s", command)
				}
				var stdout, stderr bytes.Buffer
				// Act.
				code := okfcli.Run(step.args, &stdout, &stderr)
				// Assert.
				if code != 0 || !strings.Contains(stdout.String(), step.want) {
					t.Errorf("%s: code=%d stdout=%q stderr=%q", command, code, stdout.String(), stderr.String())
				}
			}
			data, err := os.ReadFile(output)
			if err != nil || !bytes.Contains(data, []byte(`<html lang="`+tc.lang+`">`)) || !bytes.Contains(data, []byte("operator-handoff")) {
				t.Errorf("localized viewer: %v", err)
			}
		})
	}
}

// Replay the JSON blocks through registered, schema-checked read-only handlers.
func TestMCPWalkthrough(t *testing.T) {
	// Arrange.
	repo := repositoryRoot(t)
	tools, err := mcpserver.ServerTools()
	if err != nil {
		t.Fatal(err)
	}
	for _, lang := range []string{"en", "ru"} {
		t.Run(lang, func(t *testing.T) {
			dir := map[string]string{"en": "", "ru": "ru"}[lang]
			guide := readText(t, filepath.Join(repo, "docs", dir, "getting-started-mcp.md"))
			blocks := regexp.MustCompile("(?s)```json\\n(.*?)\\n```").FindAllStringSubmatch(guide, -1)
			calls := []string{"search_sections", "read_concept", "read_concept", "get_impact"}
			if len(blocks) != len(calls) {
				t.Fatalf("expected %d example calls, got %d", len(calls), len(blocks))
			}
			for i, name := range calls {
				var args map[string]any
				if err := json.Unmarshal([]byte(blocks[i][1]), &args); err != nil {
					t.Fatal(err)
				}
				args["bundle_path"] = filepath.Join(repo, "examples", "project-knowledge", lang)
				var result *mcp.CallToolResult
				// Act.
				for _, tool := range tools {
					if tool.Tool.Name == name && tool.Tool.Annotations.ReadOnlyHint != nil && *tool.Tool.Annotations.ReadOnlyHint {
						result, err = tool.Handler(t.Context(), mcp.CallToolRequest{Params: mcp.CallToolParams{Name: name, Arguments: args}})
						break
					}
				}
				// Assert.
				if err != nil || result == nil || result.IsError {
					t.Fatalf("call %d %s: %v, %+v", i, name, err, result)
				}
				data, err := json.Marshal(result.StructuredContent)
				if err != nil {
					t.Fatal(err)
				}
				switch i {
				case 0:
					if !bytes.Contains(data, []byte("retry-policy-current.md")) {
						t.Error("search missed the current rule")
					}
				case 1, 2:
					var note struct{ ID, Body string }
					want := []string{"", "retry-policy-current", "source-material"}[i]
					if json.Unmarshal(data, &note) != nil || note.ID != want || !strings.Contains(note.Body, "48") {
						t.Errorf("expected current answer in %s, got %+v", want, note)
					}
				case 3:
					var impact graph.ImpactResult
					if json.Unmarshal(data, &impact) != nil || impact.Total != 3 || impact.Truncated || impact.HasDeeper || len(impact.Items) != 3 || impact.Items[2].ConceptID != "operator-handoff" || impact.Items[2].Distance != 2 {
						t.Errorf("unexpected impact: %+v", impact)
					}
				}
			}
		})
	}
}

// Validate the guided 0.2 -> 0.3 path through the CLI without executing the
// shell or passing an unreviewed plan into a user directory.
func TestPublishedUpgradeExample(t *testing.T) {
	// Arrange.
	root := repositoryRoot(t)
	for _, dir := range []string{"", "ru"} {
		guide := readText(t, filepath.Join(root, "docs", dir, "migration.md"))
		for _, arg := range []string{
			`okf init "$upgrade_demo/legacy" --spec 0.2`,
			`okf migrate-v03 "$upgrade_demo/legacy" > "$upgrade_demo/plan.json"`,
			`jq -er '.preview.BaseRevision'`, `jq -er '.plan_digest'`,
			`okf migrate-v03 "$upgrade_demo/legacy" --write --base-revision "$revision" --plan-digest "$digest"`,
			`okf validate --path "$upgrade_demo/legacy" --spec 0.3`,
		} {
			if !strings.Contains(guide, arg) {
				t.Errorf("migration %s missing %q", dir, arg)
			}
		}
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("migration writes require the supported store/fs backend")
	}
	run := func(args ...string) string {
		t.Helper()
		var stdout, stderr bytes.Buffer
		if code := okfcli.Run(args, &stdout, &stderr); code != 0 {
			t.Fatalf("%s: exit %d, stdout=%s, stderr=%s", args[0], code, stdout.String(), stderr.String())
		}
		return stdout.String()
	}
	folder := filepath.Join(t.TempDir(), "legacy")
	run("init", folder, "--spec", "0.2")
	var report struct {
		Preview struct {
			BaseRevision string
			Writes       []struct{ Path string }
		}
		Digest string `json:"plan_digest"`
	}

	// Act.
	plan := run("migrate-v03", folder)
	if err := json.Unmarshal([]byte(plan), &report); err != nil {
		t.Fatal(err)
	}
	before := run("validate", "--path", folder, "--spec", "0.2")
	run("migrate-v03", folder, "--write", "--base-revision", report.Preview.BaseRevision, "--plan-digest", report.Digest)
	after := run("validate", "--path", folder, "--spec", "0.3")

	// Assert.
	if !strings.Contains(before, "declared=0.2") || len(report.Preview.Writes) != 1 || report.Preview.Writes[0].Path != "index.md" {
		t.Fatalf("unexpected preview: %s (before %s)", plan, before)
	}
	if !strings.Contains(after, "declared=0.3") || !strings.Contains(after, "Result: PASS") {
		t.Fatal(after)
	}
}

// Keep the architecture demo and both language editions on the current format.
func TestRepositoryDemoVersion(t *testing.T) {
	// Arrange.
	root := repositoryRoot(t)
	const version = "0.3"
	index := readText(t, filepath.Join(root, "knowledge", "index.md"))
	demo := readText(t, filepath.Join(root, "docs", "demo", "knowledge.html"))

	// Act.
	_, data, found := strings.Cut(demo, `<script id="okf-data" type="application/json">`)
	payload, _, closed := strings.Cut(data, "</script>")
	var snapshot struct {
		Version string `json:"spec_version"`
	}
	if !found || !closed || json.Unmarshal([]byte(payload), &snapshot) != nil {
		t.Fatal("missing or invalid knowledge snapshot")
	}

	// Assert.
	if !strings.HasPrefix(index, "---\nokf_version: \""+version+"\"\n") || snapshot.Version != version {
		t.Errorf("knowledge/index.md and demo must use OKF %s, exported %s", version, snapshot.Version)
	}
	for _, lang := range []string{"", "ru"} {
		dir := filepath.Join(root, "docs", lang)
		for _, page := range []string{"index.md", "knowledge.md"} {
			text := readText(t, filepath.Join(dir, page))
			if !strings.Contains(text, "OKF "+version) || strings.Contains(text, "OKF 0.2") {
				t.Errorf("%s must identify the architecture bundle as OKF %s", filepath.Join(lang, page), version)
			}
		}
	}
}
