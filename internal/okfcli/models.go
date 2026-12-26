package okfcli

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/skosovsky/okf/bundle"
	"github.com/skosovsky/okf/retrieval"
	"gopkg.in/yaml.v3"
)

type modelReport struct {
	Total    int           `json:"total"`
	Problems int           `json:"problems"`
	Items    []modelReview `json:"items"`
}

type modelReview struct {
	ConceptID string `json:"concept_id"`
	Status    string `json:"status"`
	Model     string `json:"model,omitempty"`
	Reviewed  string `json:"reviewed,omitempty"`
	Actual    string `json:"actual,omitempty"`
}

func cmdCheckModels(args []string, stdout io.Writer) (int, error) {
	parsed, err := parseArgs(args, []flagSpec{{Name: "--json", Kind: boolFlag}})
	if err != nil {
		return 0, err
	}
	root, err := parsed.onePositional("<bundle>")
	if err != nil {
		return 0, err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	b, err := retrieval.Load(ctx, root)
	if errors.Is(err, retrieval.ErrLimit) {
		return 0, errors.New("model check exceeds snapshot limits")
	}
	if err != nil {
		return 0, err
	}
	report, err := checkModelPins(ctx, b)
	if err != nil {
		return 0, err
	}
	code := 0
	if report.Problems > 0 {
		code = 2
	}
	if parsed.boolValue("--json") {
		return code, json.NewEncoder(stdout).Encode(report)
	}
	for _, item := range report.Items {
		if _, err := fmt.Fprintf(stdout, "%s  %s  %s\n", item.Status, renderTextString(item.ConceptID), renderOptionalTextString(item.Model)); err != nil {
			return 0, err
		}
		if item.Status == "changed" || item.Status == "unpinned" {
			if _, err := fmt.Fprintf(stdout, "  reviewed %s\n  actual   %s\n", renderOptionalTextString(item.Reviewed), item.Actual); err != nil {
				return 0, err
			}
		}
	}
	_, err = fmt.Fprintf(stdout, "Model links: %d checked, %d need review\n", report.Total, report.Problems)
	return code, err
}

// Model linkage is an optional convention. It must not affect OKF validation.
func checkModelPins(ctx context.Context, b *bundle.Bundle) (modelReport, error) {
	version, err := b.VersionResolutionContext(ctx, "")
	if err != nil {
		return modelReport{}, err
	}
	if version.Effective != bundle.OKFVersion03 || (version.Declared != "" && version.Declared != bundle.OKFVersion03) {
		return modelReport{}, errors.New("check-models requires an OKF 0.3 bundle")
	}
	if failures := b.ParseErrors(); len(failures) > 0 {
		return modelReport{}, fmt.Errorf("incomplete bundle: %w", failures[0])
	}
	ids, err := b.ConceptIDsContext(ctx)
	if err != nil {
		return modelReport{}, err
	}
	report := modelReport{Items: []modelReview{}}
	for _, id := range ids {
		concept, ok, err := b.GetContext(ctx, id)
		if err != nil {
			return modelReport{}, err
		}
		if !ok {
			return modelReport{}, errors.New("missing concept in model snapshot")
		}
		link, err := concept.Document.Frontmatter.SemanticValueStateContext(ctx, "semantic_model")
		if err != nil {
			return modelReport{}, err
		}
		pin, err := concept.Document.Frontmatter.SemanticValueStateContext(ctx, "semantic_model_version")
		if err != nil {
			return modelReport{}, err
		}
		if !link.Present && !pin.Present {
			continue
		}
		row, err := reviewModel(ctx, b, concept, link, pin)
		if err != nil {
			return modelReport{}, err
		}
		if row.Status != "match" {
			report.Problems++
		}
		report.Items = append(report.Items, row)
	}
	if err := ctx.Err(); err != nil {
		return modelReport{}, err
	}
	report.Total = len(report.Items)
	return report, nil
}

func modelScalar(state bundle.SemanticValueState) string {
	node := state.Value
	if state.Ambiguous || node == nil || node.Kind != yaml.ScalarNode || node.ShortTag() != "!!str" {
		return ""
	}
	return node.Value
}

func reviewModel(ctx context.Context, b *bundle.Bundle, c bundle.Concept, link, pin bundle.SemanticValueState) (modelReview, error) {
	row := modelReview{ConceptID: c.ID.String(), Status: "invalid"}
	raw := modelScalar(link)
	if strings.TrimSpace(raw) == "" {
		return row, nil
	}
	if pin.Present {
		digest, ok := strings.CutPrefix(modelScalar(pin), "sha256:")
		if !ok || len(digest) != 2*sha256.Size {
			return row, nil
		}
		if _, err := hex.DecodeString(digest); err != nil {
			return row, nil
		}
		row.Reviewed = "sha256:" + strings.ToLower(digest)
	}

	// Never open a path from metadata. Use the exact model bytes captured by the
	// same no-follow snapshot as the concept, even if the on-disk model changed.
	resolved, ok, err := b.ResolveMarkdownTargetV03Context(ctx, c.Path, raw)
	if err != nil {
		return modelReview{}, err
	}
	row.Status = "unavailable"
	if !ok || !resolved.Exists || (resolved.Kind != bundle.PathValueRelative && resolved.Kind != bundle.PathValueBundleRelative) {
		return row, nil
	}
	_, digest, ok := b.CapturedFileMetadata(resolved.Path)
	if !ok {
		return row, nil
	}
	row.Model = resolved.Path
	row.Actual = "sha256:" + hex.EncodeToString(digest[:])
	switch {
	case !pin.Present:
		row.Status = "unpinned"
	case row.Reviewed == row.Actual:
		row.Status = "match"
	default:
		row.Status = "changed"
	}
	return row, ctx.Err()
}
