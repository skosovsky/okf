package okfcli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	"github.com/skosovsky/okf/bundle"
	"github.com/skosovsky/okf/graph"
	"github.com/skosovsky/okf/retrieval"
)

func cmdImpact(args []string, stdout io.Writer) (int, error) {
	parsed, err := parseArgs(args, []flagSpec{
		{Name: "--id", Kind: stringFlag},
		{Name: "--depth", Kind: stringFlag},
		{Name: "--limit", Kind: stringFlag},
		{Name: "--json", Kind: boolFlag},
	})
	if err != nil {
		return 0, err
	}
	root, err := parsed.onePositional("<bundle>")
	if err != nil {
		return 0, err
	}
	raw := parsed.value("--id", "")
	id, err := bundle.ParseConceptID(raw)
	if err != nil || id.String() != raw || strings.TrimSpace(raw) != raw || strings.HasSuffix(raw, ".md") {
		return 0, fmt.Errorf("--id requires an exact bundle-relative concept ID without .md (for example, --id source-material)")
	}
	depth, err := strconv.Atoi(parsed.value("--depth", strconv.Itoa(graph.DefaultImpactDepth)))
	if err != nil || depth < 1 || depth > graph.MaxImpactDepth {
		return 0, graph.ErrImpactBounds
	}
	limit, err := strconv.Atoi(parsed.value("--limit", strconv.Itoa(graph.DefaultImpactLimit)))
	if err != nil || limit < 1 || limit > graph.MaxImpactLimit {
		return 0, graph.ErrImpactBounds
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	b, err := retrieval.Load(ctx, root)
	if errors.Is(err, retrieval.ErrLimit) {
		return 0, graph.ErrImpactLimit
	}
	if err != nil {
		return 0, err
	}
	result, err := graph.ImpactContext(ctx, b, id, depth, limit)
	if errors.Is(err, graph.ErrImpactNotFound) {
		return 0, fmt.Errorf("%w: %s (use okf search to find its ID)", err, raw)
	}
	if err != nil {
		return 0, err
	}
	if parsed.boolValue("--json") {
		return 0, json.NewEncoder(stdout).Encode(result)
	}
	return 0, writeImpact(stdout, result)
}

func writeImpact(out io.Writer, result graph.ImpactResult) error {
	for _, item := range result.Items {
		var line strings.Builder
		fmt.Fprintf(&line, "%d  %s", item.Distance, renderTextString(item.ConceptID))
		for _, step := range item.Chain {
			via := step.Kind
			if step.Kind != "markdown" {
				via += "/" + renderTextString(step.Via)
			}
			fmt.Fprintf(&line, " --%s--> %s", via, renderTextString(step.To))
		}
		if _, err := fmt.Fprintln(out, line.String()); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(out, "Review %d of %d concepts for %s (depth=%d, truncated=%t, has_deeper=%t)\n", len(result.Items), result.Total, renderTextString(result.ConceptID), result.Depth, result.Truncated, result.HasDeeper)
	return err
}
