package mcpserver

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/skosovsky/okf/graph"
	"github.com/skosovsky/okf/internal/okfcli"
)

func TestImpactMCPMatchesCLIAndTextFallback(t *testing.T) {
	// Arrange.
	root := t.TempDir()
	writeTestFile(t, root, "index.md", "---\nokf_version: \"0.3\"\n---\n# Notes\n")
	writeTestFile(t, root, "source.md", "---\ntype: Note\n---\nOriginal\n")
	writeTestFile(t, root, "first.md", "---\ntype: Note\nsources:\n  - resource: source.md\n---\nFirst\n")
	writeTestFile(t, root, "second.md", "---\ntype: Note\n---\n[First](first.md)\n")
	handler := contractToolHandler("get_impact", handleGetImpact)
	var out, stderr bytes.Buffer
	// Act.
	result := callHandler(t, handler, map[string]any{"bundle_path": root, "concept_id": "source"})
	code := okfcli.Run([]string{"impact", root, "--id", "source", "--json"}, &out, &stderr)
	// Assert.
	if result.IsError || code != 0 {
		t.Fatalf("MCP %s, CLI %s", resultText(t, result), stderr.String())
	}
	var cli, fallback graph.ImpactResult
	if json.Unmarshal(out.Bytes(), &cli) != nil || json.Unmarshal([]byte(resultText(t, result)), &fallback) != nil ||
		!reflect.DeepEqual(cli, fallback) || !reflect.DeepEqual(cli, result.StructuredContent) ||
		cli.Total != 2 || cli.Depth != 2 || cli.Limit != 20 || len(cli.Items) != 2 || cli.Items[1].Distance != 2 {
		t.Fatalf("inconsistent answers, CLI %s MCP %s", out.String(), resultText(t, result))
	}
	limited := callHandler(t, handler, map[string]any{"bundle_path": root, "concept_id": "source", "depth": float64(1), "limit": 1})
	if limited.IsError {
		t.Fatal(resultText(t, limited))
	}
	got := limited.StructuredContent.(graph.ImpactResult)
	if got.Total != 1 || got.Truncated || !got.HasDeeper {
		t.Fatalf("unexpected limited response: %+v", got)
	}
}

func TestImpactMCPRejectsInvalidInputs(t *testing.T) {
	// Arrange.
	root := t.TempDir()
	writeTestFile(t, root, "source.md", "---\ntype: Note\n---\nOriginal\n")
	handler := contractToolHandler("get_impact", handleGetImpact)
	for _, extra := range []map[string]any{{"depth": 0}, {"depth": 9}, {"depth": 1.25}, {"depth": json.Number("1")}, {"limit": 0}, {"limit": 101}, {"limit": nil}, {"apply": true}, {"concept_id": "/source"}, {"concept_id": "source.md"}, {"concept_id": "missing"}} {
		args := map[string]any{"bundle_path": root, "concept_id": "source"}
		for k, v := range extra {
			args[k] = v
		}
		// Act.
		response := callHandler(t, handler, args)
		// Assert.
		if !response.IsError {
			t.Fatalf("accepted %#v", extra)
		}
		validateContractValue(t, "error", response.StructuredContent)
	}
}

func TestImpactMCPAndCLIDistinguishReservedFilesFromFolders(t *testing.T) {
	// Arrange.
	root := t.TempDir()
	writeTestFile(t, root, "index.md", "---\nokf_version: \"0.3\"\n---\n# Root\n\n* [Guide](guide.md) — Read this.\n* [Policy](index/log/policy.md) — Guidance.\n")
	writeTestFile(t, root, "index/log/policy.md", "---\ntype: Note\n---\nPolicy\n")
	writeTestFile(t, root, "guide.md", "---\ntype: Note\n---\n[Policy](index/log/policy.md)\n")
	handler := contractToolHandler("get_impact", handleGetImpact)
	for _, id := range []string{"index/log/policy", "index/log", "index", "index//log/policy", "../guide", ".hidden/guide", "C:/guide"} {
		var out, stderr bytes.Buffer
		// Act.
		m := callHandler(t, handler, map[string]any{"bundle_path": root, "concept_id": id})
		code := okfcli.Run([]string{"impact", root, "--id", id, "--json"}, &out, &stderr)
		// Assert.
		if id != "index/log/policy" {
			if !m.IsError || code == 0 || out.Len() > 0 {
				t.Errorf("unexpected success for %q", id)
			}
			continue
		}
		var cli graph.ImpactResult
		if m.IsError || code != 0 || json.Unmarshal(out.Bytes(), &cli) != nil || !reflect.DeepEqual(m.StructuredContent, cli) || len(cli.Items) != 1 || cli.Items[0].ConceptID != "guide" {
			t.Fatalf("MCP %s, CLI %s %s", resultText(t, m), out.String(), stderr.String())
		}
	}
}
