package graph

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/skosovsky/okf/bundle"
)

func impactFixture(t *testing.T) *bundle.Bundle {
	t.Helper()
	root := t.TempDir()
	writeGraphFile(t, root, "index.md", "---\nokf_version: \"0.3\"\n---\n# Bundle\n")
	files := map[string]string{
		"source":            "---\ntype: Note\n---\n[Self](source.md) [Back](tail.md)",
		"a":                 "---\ntype: Note\nsources:\n  - id: original\n    resource: source.md\n---\n[S](source.md) [S](source.md)",
		"b":                 "---\ntype: Note\nrelations:\n  depends_on:\n    - target: source\n---\n[S](source.md)",
		"old":               "---\ntype: Note\nstatus: deprecated\nsuperseded_by: source.md\n---\nOld.",
		"shared":            "---\ntype: Note\n---\n[B](b.md) [A](a.md) [Self](shared.md)",
		"folder/with space": "---\ntype: Note\n---\n[B](../b.md)",
		"tail":              "---\ntype: Note\n---\n[Shared](shared.md)",
		"unrelated":         "---\ntype: Note\n---\nsource [External](https://example.org/source.md) [Broken](missing.md)",
	}
	for id, data := range files {
		writeGraphFile(t, root, id+".md", data+"\n")
	}
	return loadGraphBundle(t, root)
}

func impactID(t *testing.T, raw string) bundle.ConceptID {
	t.Helper()
	id, err := bundle.ParseConceptID(raw)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestImpactShortestIncomingPaths(t *testing.T) {
	// Arrange. Both branches reach shared. The first link in its body goes to b.
	b := impactFixture(t)
	id := impactID(t, "source")
	want := []ImpactItem{
		{"a", 1, []ImpactStep{{"a", "source", "field", "sources[0].resource"}}},
		{"b", 1, []ImpactStep{{"b", "source", "relation", "depends_on"}}},
		{"old", 1, []ImpactStep{{"old", "source", "field", "superseded_by"}}},
		{"folder/with space", 2, []ImpactStep{{"folder/with space", "b", "markdown", "markdown"}, {"b", "source", "relation", "depends_on"}}},
		{"shared", 2, []ImpactStep{{"shared", "a", "markdown", "markdown"}, {"a", "source", "field", "sources[0].resource"}}},
		{"tail", 3, []ImpactStep{{"tail", "shared", "markdown", "markdown"}, {"shared", "a", "markdown", "markdown"}, {"a", "source", "field", "sources[0].resource"}}},
	}
	for _, tc := range []struct {
		depth, limit, total int
		deeper              bool
	}{{1, 1, 3, true}, {2, 20, 5, true}, {3, 3, 6, false}, {8, 100, 6, false}} {
		t.Run(fmt.Sprintf("%d/%d", tc.depth, tc.limit), func(t *testing.T) {
			// Act.
			got, err := ImpactContext(t.Context(), b, id, tc.depth, tc.limit)
			// Assert.
			if err != nil {
				t.Fatal(err)
			}
			if got.ConceptID != "source" || got.Depth != tc.depth || got.Limit != tc.limit || got.Total != tc.total || got.HasDeeper != tc.deeper || got.Truncated != (tc.total > tc.limit) || !reflect.DeepEqual(got.Items, want[:min(tc.limit, tc.total)]) {
				t.Fatalf("unexpected review list: %+v", got)
			}
		})
	}
}

func TestImpactBoundaryAndCancellation(t *testing.T) {
	// Arrange.
	b := impactFixture(t)
	id := impactID(t, "unrelated")
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	// Act.
	empty, err := ImpactContext(t.Context(), b, id, 2, 20)
	// Assert.
	if err != nil || empty.Items == nil || empty.Total != 0 || len(empty.Items) != 0 || empty.HasDeeper || empty.Truncated {
		t.Fatalf("empty result: %+v, %v", empty, err)
	}
	for _, tc := range []struct {
		ctx          context.Context
		id           bundle.ConceptID
		depth, limit int
		want         error
	}{
		{t.Context(), impactID(t, "missing"), 2, 20, ErrImpactNotFound},
		{t.Context(), id, 0, 20, ErrImpactBounds}, {t.Context(), id, 9, 20, ErrImpactBounds},
		{t.Context(), id, 1, 0, ErrImpactBounds}, {t.Context(), id, 1, 101, ErrImpactBounds},
		{canceled, id, 2, 20, context.Canceled},
	} {
		got, err := ImpactContext(tc.ctx, b, tc.id, tc.depth, tc.limit)
		if !errors.Is(err, tc.want) || !reflect.DeepEqual(got, ImpactResult{}) {
			t.Fatalf("got %+v, %v, want no output and %v", got, err, tc.want)
		}
	}
}

func TestImpactRejectsPartialSnapshot(t *testing.T) {
	// Arrange.
	root := t.TempDir()
	writeGraphFile(t, root, "ok.md", "---\ntype: Note\n---\nValid\n")
	writeGraphFile(t, root, "bad.md", "---\ntype: [\n---\nInvalid\n")
	b := loadGraphBundle(t, root)
	// Act.
	got, err := ImpactContext(t.Context(), b, impactID(t, "ok"), 1, 1)
	// Assert.
	if err == nil || !reflect.DeepEqual(got, ImpactResult{}) {
		t.Fatalf("partial snapshot: %+v, %v", got, err)
	}
}

func TestImpactDoesNotLoseShorterPathOrReturnPartialOutput(t *testing.T) {
	// Arrange. A depth-first walk through a and x could hide z behind the depth boundary.
	incoming := map[string][]ImpactStep{
		"root": {{"a", "root", "markdown", "markdown"}, {"y", "root", "markdown", "markdown"}},
		"a":    {{"x", "a", "markdown", "markdown"}},
		"x":    {{"y", "x", "markdown", "markdown"}},
		"y":    {{"z", "y", "markdown", "markdown"}},
		"z":    {{"root", "z", "markdown", "markdown"}},
	}
	// Act.
	got, err := traceIncoming(t.Context(), incoming, "root", 2, 20)
	partial, cancelErr := traceIncoming(newGraphCountdownContext(12), incoming, "root", 2, 20)
	// Assert.
	if err != nil || got.Total != 4 || got.HasDeeper || len(got.Items) != 4 || got.Items[3].ConceptID != "z" || got.Items[3].Distance != 2 {
		t.Fatalf("shortest path lost: %+v, %v", got, err)
	}
	if !errors.Is(cancelErr, context.Canceled) || !reflect.DeepEqual(partial, ImpactResult{}) {
		t.Fatalf("cancelled traversal returned %+v, %v", partial, cancelErr)
	}
}

func TestImpactLegacyFragmentAndUnknownTarget(t *testing.T) {
	// Arrange.
	root := t.TempDir()
	writeGraphFile(t, root, "a.md", "---\ntype: Note\nrelations:\n  depends_on:\n    - target: b#id\n    - target: missing\n---\n")
	writeGraphFile(t, root, "b.md", "---\ntype: Note\nfields:\n  - id: id\n---\n")
	b := loadGraphBundle(t, root)
	// Act.
	got, err := ImpactContext(t.Context(), b, impactID(t, "b"), 1, 1)
	// Assert.
	if err != nil || len(got.Items) != 1 || !reflect.DeepEqual(got.Items[0].Chain, []ImpactStep{{"a", "b", "relation", "depends_on"}}) {
		t.Fatalf("fragment grouping: %+v, %v", got, err)
	}
}
