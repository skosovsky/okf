package graph

import (
	"context"
	"errors"
	"fmt"

	"github.com/skosovsky/okf/bundle"
	"github.com/skosovsky/okf/internal/conceptgraph"
)

const (
	DefaultImpactDepth  = 2
	MaxImpactDepth      = 8
	DefaultImpactLimit  = 20
	MaxImpactLimit      = 100
	maxImpactConcepts   = 10_000
	maxImpactEdges      = 100_000
	maxImpactFieldBytes = 4096
)

var (
	ErrImpactNotFound = errors.New("impact target concept not found")
	ErrImpactBounds   = errors.New("impact depth must be 1..8 and limit must be 1..100")
	ErrImpactLimit    = errors.New("impact exceeds snapshot or reference limits")
)

// ImpactStep follows an authored reference in its original direction.
// Via names the frontmatter path, relation type or Markdown link.
type ImpactStep struct {
	From string `json:"from"`
	To   string `json:"to"`
	Kind string `json:"kind"`
	Via  string `json:"via"`
}

// ImpactItem gives one shortest chain from a candidate for review to the target.
type ImpactItem struct {
	ConceptID string       `json:"concept_id"`
	Distance  int          `json:"distance"`
	Chain     []ImpactStep `json:"chain"`
}

// ImpactResult distinguishes the row limit from the traversal boundary.
type ImpactResult struct {
	ConceptID string       `json:"concept_id"`
	Depth     int          `json:"depth"`
	Limit     int          `json:"limit"`
	Total     int          `json:"total"`
	Truncated bool         `json:"truncated"`
	HasDeeper bool         `json:"has_deeper"`
	Items     []ImpactItem `json:"items"`
}

// ImpactContext finds distinct concepts that directly or indirectly reference
// target in one captured bundle. References are review hints, not proof of a
// dependency. An error (including cancellation) returns no partial result.
func ImpactContext(ctx context.Context, b *bundle.Bundle, target bundle.ConceptID, depth, limit int) (ImpactResult, error) {
	if err := checkGraphContext(ctx); err != nil {
		return ImpactResult{}, err
	}
	if depth < 1 || depth > MaxImpactDepth || limit < 1 || limit > MaxImpactLimit {
		return ImpactResult{}, ErrImpactBounds
	}
	if b == nil {
		return ImpactResult{}, errors.New("nil bundle")
	}
	if failures := b.ParseErrors(); len(failures) > 0 {
		return ImpactResult{}, fmt.Errorf("incomplete bundle: %w", failures[0])
	}
	if b.Len() > maxImpactConcepts {
		return ImpactResult{}, ErrImpactLimit
	}
	root, err := target.StringContext(ctx)
	if err != nil {
		return ImpactResult{}, err
	}
	if len(root) > maxImpactFieldBytes {
		return ImpactResult{}, ErrImpactLimit
	}
	if !b.Contains(target) {
		return ImpactResult{}, ErrImpactNotFound
	}
	ids, err := b.ConceptIDsContext(ctx)
	if err != nil {
		return ImpactResult{}, err
	}
	incoming := make(map[string][]ImpactStep, len(ids))
	count := 0
	for _, id := range ids {
		err := conceptgraph.VisitFrom(ctx, b, id, func(e conceptgraph.Edge) error {
			count++
			if count > maxImpactEdges || len(e.FromConcept) > maxImpactFieldBytes || len(e.ToConcept) > maxImpactFieldBytes || len(e.Kind) > maxImpactFieldBytes {
				return ErrImpactLimit
			}
			if e.Exists && e.FromConcept != e.ToConcept {
				incoming[e.ToConcept] = append(incoming[e.ToConcept], ImpactStep{From: e.FromConcept, To: e.ToConcept, Kind: e.Family, Via: e.Kind})
			}
			return ctx.Err()
		})
		if err != nil {
			return ImpactResult{}, err
		}
	}
	return traceIncoming(ctx, incoming, root, depth, limit)
}

func traceIncoming(ctx context.Context, incoming map[string][]ImpactStep, root string, depth, limit int) (ImpactResult, error) {
	result := ImpactResult{ConceptID: root, Depth: depth, Limit: limit, Items: []ImpactItem{}}
	parents := map[string]ImpactStep{root: {}}
	frontier := []string{root}
	// Complete each layer before selecting parents or applying the output limit.
	// One extra look at the boundary distinguishes cycles from unseen concepts.
	for distance := 1; len(frontier) > 0; distance++ {
		next := make(map[string]ImpactStep)
		for _, to := range frontier {
			if err := ctx.Err(); err != nil {
				return ImpactResult{}, err
			}
			for _, step := range incoming[to] {
				if err := ctx.Err(); err != nil {
					return ImpactResult{}, err
				}
				if _, seen := parents[step.From]; seen {
					continue
				}
				if distance > depth {
					result.HasDeeper = true
					break
				}
				if prior, found := next[step.From]; !found || preferStep(step, prior) {
					next[step.From] = step
				}
			}
			if result.HasDeeper {
				break
			}
		}
		if result.HasDeeper {
			break
		}
		frontier = frontier[:0]
		for id, step := range next {
			if err := ctx.Err(); err != nil {
				return ImpactResult{}, err
			}
			frontier = append(frontier, id)
			parents[id] = step
		}
		result.Total += len(frontier)
		if len(result.Items) >= limit {
			continue
		}
		if err := sortGraphStringsContext(ctx, frontier); err != nil {
			return ImpactResult{}, err
		}
		for _, id := range frontier[:min(len(frontier), limit-len(result.Items))] {
			if err := ctx.Err(); err != nil {
				return ImpactResult{}, err
			}
			chain := make([]ImpactStep, 0, distance)
			for current := id; current != root; {
				step := parents[current]
				chain = append(chain, step)
				current = step.To
			}
			result.Items = append(result.Items, ImpactItem{ConceptID: id, Distance: distance, Chain: chain})
		}
	}
	if err := ctx.Err(); err != nil {
		return ImpactResult{}, err
	}
	result.Truncated = result.Total > len(result.Items)
	return result, nil
}

func preferStep(candidate, prior ImpactStep) bool {
	if candidate.To != prior.To {
		return candidate.To < prior.To
	}
	if candidate.Kind != prior.Kind {
		return candidate.Kind == "field" || prior.Kind == "markdown"
	}
	return candidate.Via < prior.Via
}
