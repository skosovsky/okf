// Package conceptgraph enumerates authored references shared by the viewer and impact queries.
package conceptgraph

import (
	"context"

	"github.com/skosovsky/okf/bundle"
)

// Edge keeps field-level endpoints for rendering and exact concept IDs for traversal.
type Edge struct {
	From, To               string
	FromConcept, ToConcept string
	Family, Kind           string
	Exists                 bool
	Raw                    string
}

// VisitFrom yields links including unresolved declarations for display. Consumers
// traversing the graph must check Exists. Resolution belongs to the bundle.
func VisitFrom(ctx context.Context, b *bundle.Bundle, id bundle.ConceptID, visit func(Edge) error) error {
	from, err := id.StringContext(ctx)
	if err != nil {
		return err
	}
	links, err := b.LinksFromContext(ctx, id)
	if err != nil {
		return err
	}
	for _, link := range links {
		to, err := link.Target.StringContext(ctx)
		if err != nil {
			return err
		}
		if err := visit(Edge{From: from, To: to, FromConcept: from, ToConcept: to, Family: "markdown", Kind: "markdown", Exists: link.Exists, Raw: link.Raw}); err != nil {
			return err
		}
	}
	fields, err := b.PathConceptEdgesContext(ctx, id)
	if err != nil {
		return err
	}
	for _, field := range fields {
		to, err := field.Target.StringContext(ctx)
		if err != nil {
			return err
		}
		if err := visit(Edge{From: from, To: to, FromConcept: from, ToConcept: to, Family: "field", Kind: field.FieldPath, Exists: true, Raw: field.Raw}); err != nil {
			return err
		}
	}
	relations, err := b.DeclaredSemanticLinksFromContext(ctx, id)
	if err != nil {
		return err
	}
	for _, rel := range relations {
		source, err := rel.Source.StringContext(ctx)
		if err != nil {
			return err
		}
		target, err := rel.Target.StringContext(ctx)
		if err != nil {
			return err
		}
		to, err := rel.Target.ID.StringContext(ctx)
		if err != nil {
			return err
		}
		if err := visit(Edge{From: source, To: target, FromConcept: from, ToConcept: to, Family: "relation", Kind: rel.Type, Exists: rel.TargetExists}); err != nil {
			return err
		}
	}
	return ctx.Err()
}
