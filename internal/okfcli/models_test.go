package okfcli

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/skosovsky/okf/retrieval"
)

func TestCheckModelPins(t *testing.T) {
	// Arrange.
	const body = "version: demo\n"
	pin := fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(body)))
	file := "semantic_model: /models/with%20space.yaml\n"
	version := "semantic_model_version: " + pin + "\n"
	for _, tc := range []struct {
		name, meta, status string
		exit               int
	}{
		{"match", file + version, "match", 0},
		{"relative", "semantic_model: ../models/with%20space.yaml#metric:jobs\n" + version, "match", 0},
		{"changed", file + "semantic_model_version: sha256:" + strings.Repeat("0", 64) + "\n", "changed", 2},
		{"only model", file, "unpinned", 2},
		{"only version", version, "invalid", 2},
		{"empty model", "semantic_model: ''\n" + version, "invalid", 2},
		{"malformed pin", file + "semantic_model_version: sha256:1234\n", "invalid", 2},
		{"non-string pin", file + "semantic_model_version: [a, b]\n", "invalid", 2},
		{"external", "semantic_model: https://example.org/remote.yaml\n" + version, "unavailable", 2},
		{"missing", "semantic_model: unknown.yaml\n" + version, "unavailable", 2},
		{"escape", "semantic_model: ../../outside.yaml\n" + version, "unavailable", 2},
		{"ordinary", "description: just context\n", "", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			for _, dir := range []string{"notes", "models"} {
				if err := os.Mkdir(filepath.Join(root, dir), 0700); err != nil {
					t.Fatal(err)
				}
			}
			writeFixtureFile(t, filepath.Join(root, "index.md"), "---\nokf_version: \"0.3\"\n---\n")
			writeFixtureFile(t, filepath.Join(root, "notes", "metric.md"), "---\ntype: Metric\n"+tc.meta+"---\n# Jobs\n")
			writeFixtureFile(t, filepath.Join(root, "models", "with space.yaml"), body)
			var out, stderr bytes.Buffer
			// Act.
			code := Run([]string{"check-models", root, "--json"}, &out, &stderr)
			// Assert.
			var report modelReport
			wantProblems := 0
			if tc.status != "" && tc.status != "match" {
				wantProblems = 1
			}
			if code != tc.exit || stderr.Len() != 0 || json.Unmarshal(out.Bytes(), &report) != nil || report.Items == nil || len(report.Items) != report.Total || report.Problems != wantProblems {
				t.Fatalf("code=%d out=%s err=%s", code, out.String(), stderr.String())
			}
			if tc.status == "" {
				if report.Total != 0 {
					t.Fatal("ordinary concept included")
				}
				return
			}
			if report.Total != 1 || report.Items[0].Status != tc.status || report.Items[0].ConceptID != "notes/metric" {
				t.Fatalf("unexpected report %+v", report)
			}
			if tc.status == "match" && (report.Items[0].Actual != pin || report.Items[0].Model != "models/with space.yaml") {
				t.Fatalf("wrong digest or model: %+v", report)
			}
			if strings.Contains(out.String(), root) || strings.Contains(out.String(), "https://") {
				t.Error("raw location leaked into result")
			}
		})
	}
}

func TestReviewedModelUsesCapturedBytes(t *testing.T) {
	// Arrange.
	root := t.TempDir()
	file := filepath.Join(root, "model.yaml")
	writeFixtureFile(t, file, "before")
	pin := fmt.Sprintf("sha256:%x", sha256.Sum256([]byte("before")))
	writeFixtureFile(t, filepath.Join(root, "index.md"), "---\nokf_version: \"0.3\"\n---\n")
	writeFixtureFile(t, filepath.Join(root, "note.md"), "---\ntype: Note\nsemantic_model: model.yaml\nsemantic_model_version: "+pin+"\n---\n")
	b, err := retrieval.Load(t.Context(), root)
	if err != nil {
		t.Fatal(err)
	}
	writeFixtureFile(t, file, "after")
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	// Act.
	report, err := checkModelPins(t.Context(), b)
	interrupted, cancelErr := checkModelPins(canceled, b)
	var out, stderr bytes.Buffer
	code := Run([]string{"check-models", root}, &out, &stderr)
	// Assert.
	if err != nil || report.Total != 1 || report.Items[0].Status != "match" || report.Items[0].Actual != pin {
		t.Fatalf("snapshot: %+v, %v", report, err)
	}
	if !errors.Is(cancelErr, context.Canceled) || interrupted.Items != nil {
		t.Fatalf("cancellation: %+v, %v", interrupted, cancelErr)
	}
	if code != 2 || !strings.Contains(out.String(), "changed") || !strings.Contains(out.String(), pin) || stderr.Len() != 0 {
		t.Fatalf("code=%d out=%s stderr=%s", code, out.String(), stderr.String())
	}
}

func TestCheckModelsRejectsIncompatibleOrPartialBundles(t *testing.T) {
	for _, text := range []string{"---\nokf_version: \"0.2\"\n---\n", "---\nokf_version: \"0.3\"\n---\n"} {
		// Arrange.
		root := t.TempDir()
		writeFixtureFile(t, filepath.Join(root, "index.md"), text)
		if strings.Contains(text, "0.3") {
			writeFixtureFile(t, filepath.Join(root, "bad.md"), "---\ntype: [\n---\n")
		}
		var out, stderr bytes.Buffer
		// Act.
		code := Run([]string{"check-models", root, "--json"}, &out, &stderr)
		// Assert.
		if code != 1 || out.Len() != 0 || stderr.Len() == 0 {
			t.Fatalf("input=%q, code=%d, out=%s, err=%s", text, code, out.String(), stderr.String())
		}
	}
}

func TestPublishedSemanticModelPin(t *testing.T) {
	// Arrange.
	root := filepath.Join("..", "..", "examples", "model-review")
	var out, stderr bytes.Buffer
	// Act.
	code := Run([]string{"check-models", root, "--json"}, &out, &stderr)
	// Assert.
	var report modelReport
	if code != 0 || json.Unmarshal(out.Bytes(), &report) != nil || report.Total != 1 || report.Problems != 0 || len(report.Items) != 1 || report.Items[0].Status != "match" || report.Items[0].ConceptID != "jobs" {
		t.Fatalf("example failed, code=%d stdout=%s stderr=%s", code, out.String(), stderr.String())
	}
}
