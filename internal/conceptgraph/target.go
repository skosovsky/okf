package conceptgraph

import (
	"errors"
	"strings"

	"github.com/skosovsky/okf/bundle"
)

// ParseTargetID requires a literal snapshot key, never a path to open.
// OKF §3.1 reserves index.md and log.md as files, not directory names.
func ParseTargetID(raw string) (bundle.ConceptID, error) {
	id, err := bundle.ParseConceptID(raw)
	if err != nil || raw != id.String() || raw != strings.TrimSpace(raw) ||
		strings.HasSuffix(raw, ".md") || strings.Contains(raw, ":") ||
		strings.HasPrefix(raw, ".") || strings.Contains(raw, "/.") ||
		id.Name() == "index" || id.Name() == "log" {
		return bundle.ConceptID{}, errors.New("concept_id requires an exact bundle-relative concept ID without .md")
	}
	return id, nil
}
