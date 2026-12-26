package docs_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type searchRoute struct {
	URL   string `json:"url"`
	EN    string `json:"en"`
	RU    string `json:"ru"`
	Terms string `json:"terms"`
}

// Check the curated fallback too. Its routes must work even without a generated index.
func TestGuideSearchRoutes(t *testing.T) {
	t.Parallel()
	// Arrange.
	root := repositoryRoot(t)
	published := map[string]documentationEntry{}
	for _, doc := range loadDocumentationRegistry(t).Documents {
		if doc.Status == "current" && strings.HasPrefix(doc.EN.URL, "/") {
			published[doc.EN.URL] = doc
		}
	}
	// Act.
	var routes []searchRoute
	decodeJSONFile(t, filepath.Join(root, "docs", "_data", "search.yml"), &routes)
	// Assert.
	seen := map[string]bool{}
	for _, route := range routes {
		if seen[route.URL] || route.EN == "" || route.RU == "" || route.Terms == "" {
			t.Errorf("duplicate or incomplete search route: %+v", route)
		}
		seen[route.URL] = true
		url, fragment, hasFragment := strings.Cut(route.URL, "#")
		doc, ok := published[url]
		if !ok || doc.RU.URL != "/ru"+url {
			t.Errorf("%s is missing a current EN/RU route pair", url)
			continue
		}
		if hasFragment {
			for _, edition := range []documentationEdition{doc.EN, doc.RU} {
				ids := explicitSectionIDs(readText(t, filepath.Join(root, edition.Path)))
				if !slices.Contains(ids, fragment) {
					t.Errorf("%s has no target #%s", edition.Path, fragment)
				}
			}
		}
	}
	for _, want := range []string{"/quickstart/#prerequisites", "/reference/#impact", "/reference/#models", "/getting-started-mcp/#client", "/migration/#upgrade-to-03"} {
		if !seen[want] {
			t.Errorf("missing search destination %s", want)
		}
	}
}
