package okfcli

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/skosovsky/okf/graph"
)

func TestImpactCLI(t *testing.T) {
	// Arrange.
	root := t.TempDir()
	writeFixtureFile(t, filepath.Join(root, "a file.md"), "---\ntype: Note\n---\nA\n")
	writeFixtureFile(t, filepath.Join(root, "b.md"), "---\ntype: Note\n---\n[A](a%20file.md)\n")
	writeFixtureFile(t, filepath.Join(root, "c.md"), "---\ntype: Note\n---\n[B](b.md)\n")
	var stdout, stderr bytes.Buffer
	// Act.
	code := Run([]string{"impact", root, "--id", "a file", "--limit=1", "--json"}, &stdout, &stderr)
	// Assert.
	var result graph.ImpactResult
	if code != 0 || stderr.Len() != 0 || json.Unmarshal(stdout.Bytes(), &result) != nil || result.Total != 2 || len(result.Items) != 1 || result.Items[0].ConceptID != "b" || !result.Truncated || result.HasDeeper {
		t.Fatalf("code=%d, stdout=%s, stderr=%s", code, stdout.String(), stderr.String())
	}
	stdout.Reset()
	code = Run([]string{"impact", root, "--id", "a file", "--depth", "1"}, &stdout, &stderr)
	if code != 0 || !strings.Contains(stdout.String(), `"b" --markdown--> "a file"`) || !strings.Contains(stdout.String(), "has_deeper=true") {
		t.Fatalf("code=%d stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
}

func TestImpactCLIRejectsInvalidArguments(t *testing.T) {
	// Arrange.
	root := t.TempDir()
	writeFixtureFile(t, filepath.Join(root, "source.md"), "---\ntype: Note\n---\nA\n")
	for _, args := range [][]string{nil, {"--id", "missing"}, {"--id", "/source"}, {"--id", "source.md"}, {"--id", "source/"}, {"--id", "source", "--limit=0"}, {"--id", "source", "--limit=101"}, {"--id", "source", "--depth=-1"}, {"--id", "source", "--depth=9"}, {"--id", "source", "--depth=1.5"}, {"--id", "source", "--id=source"}} {
		var stdout, stderr bytes.Buffer
		// Act.
		code := Run(append([]string{"impact", root, "--json"}, args...), &stdout, &stderr)
		// Assert.
		if code == 0 || stdout.Len() != 0 || stderr.Len() == 0 {
			t.Fatalf("args=%q, code=%d, stdout=%s, stderr=%s", args, code, stdout.String(), stderr.String())
		}
	}
}
