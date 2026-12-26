package docs_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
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
