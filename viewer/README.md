# Offline knowledge viewer

For a runnable source-linked demo, use the [quickstart](../docs/quickstart.md)
and `scripts/build-viewer-demo.sh OUTPUT.html` from the repository root.

`okf view <bundle> --output viewer.html` exports a single read-only HTML file.
The [operational viewer recipe](../skills/open-knowledge-format/references/operational-workflows.md#export-and-inspect-an-offline-viewer) covers root/version/reference-time selection, output collision, local inspection, and missing-tool fallback.
The file embeds its CSS, JavaScript, concept projection, and relationship data.
It opens from disk without a server, network fetch, CDN, external fonts, or
runtime other than a browser. The UI contains a searchable list, a type filter,
deep links (`#<URL-encoded ConceptID>`), concept details, provenance, typed
incoming/outgoing edges, and an optional local SVG diagram. The diagram uses a
deterministic radial layout; it never runs a force simulation.

Press `/` to find notes by ID, type, title and visible text. All words must
occur, in any order. Search lowercases NFC text and matches substrings.
Use the review, retirement or verification filter, then press Enter to
open the first result. Reset keeps the current note. On a narrow screen,
open search from the header and press Escape to return to the note.

**What to review** follows incoming references. Start with two hops, then
select a depth from 1 to 8. Each row explains one shortest path. The first
20 results can be expanded to 100. Open an intermediate note to examine a
branch. As with `okf impact`, a path indicates a possible review task.
The diagram and **All links** show adjacent links, including unresolved ones.

Flags:

- `--lang en|ru` selects the initial interface language (default `en`).
  Unsupported languages fail before creating or replacing output.
- `--output FILE` is required. Existing files require `--overwrite`.
- `--max-nodes N` limits the bundle to N concepts (default 10,000). Export
  fails before publication when the limit is exceeded.
- `--spec auto|0.1|0.2|0.3` asserts the version declaration.
- `--temporal-profile instant-0b87c52|date-3fcbb9f` chooses the pinned 0.2
  temporal contract. The pinned date contract remains the default; instant is
  selected explicitly.
- `--as-of` evaluates staleness at an explicit reference time: RFC3339 with
  offset for instant, YYYY-MM-DD for date. Without it, the UI says
  `unevaluated`. No browser clock changes this state.

The JSON projection includes exporter and spec revision, reference basis,
separate trust/status/staleness fields, rendered Markdown, sources, and typed
edges. The HTML/CSS/JS assets here are original work with no third-party UI
libraries. Markdown uses the repository's Go Goldmark dependency; raw HTML and
unsafe URLs are suppressed, image requests are omitted, and the export uses a
content security policy that disallows network connections and permits only
the embedded script by hash. External source links open only on a user click.

Output is staged in a sibling temporary file and published atomically.
Concept Markdown and `.okf/` store paths are never valid output targets.

## Sources and deep-link contract

The Sources panel follows the document's effective provenance rules. A YAML
`sources` key replaces legacy `# Citations` by presence, including an empty,
null, malformed, or duplicate replacement. Only valid structured entries are
projected; invalid replacements never reactivate legacy citations. If `sources`
is absent, parser-owned legacy citation entries appear in document order.
Their available title and resource are preserved without inventing a source ID,
URL, verification, or trust. Text-only entries have an empty resource and display
their text. The original Citations section remains in the rendered body.

An existing ConceptID always takes precedence when resolving the decoded hash,
including IDs beginning with `fn:` or `fnref:`. Percent-encoded deep links and
browser Back/Forward use the same route. Actual Goldmark footnote links and
backlinks scroll within the current card without changing its concept route;
an existing footnote anchor hash preserves that card. Unknown hashes retain the
existing fallback to the first concept. In OKF 0.3, a prose marker without a
Markdown footnote definition links to its matching Sources row when the label
identifies one source. The row receives focus when the reader follows the link.
Repeated footnote references use Goldmark's numbered `fnref1:`, `fnref2:`, etc.
backlink anchors and receive the same local scrolling behavior.

## Interface language contract

`Options.Language` selects the export language; its empty value means `en`.
`Render(ctx, projection)` remains the English default.
`RenderWithOptions(ctx, projection, RenderOptions{Language: "ru"})` selects
Russian. Only `en`, `ru`, and the empty default are accepted. Language is a
presentation option and does not change the semantic projection JSON.

The embedded EN/RU selector changes all interface labels, known state values
and relationship labels while retaining the current concept, search, type
filter and graph toggle. Reload uses the language selected at export; no
storage or network is used. Authored Markdown, identifiers, source text and
unknown custom values are preserved. `html lang` and the document title follow
the active language.
