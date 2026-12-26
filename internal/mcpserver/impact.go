package mcpserver

import (
	"context"
	"errors"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/skosovsky/okf/graph"
	"github.com/skosovsky/okf/internal/conceptgraph"
)

func handleGetImpact(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if r := requireCanonicalToolInput(ctx, "get_impact", request); r != nil {
		return r, nil
	}
	id, err := conceptgraph.ParseTargetID(request.GetString("concept_id", ""))
	if err != nil {
		return toolError(err.Error()), nil
	}
	depth, r := conceptQueryBound(request, "depth", graph.DefaultImpactDepth, graph.MaxImpactDepth)
	if r != nil {
		return r, nil
	}
	limit, r := conceptQueryBound(request, "limit", graph.DefaultImpactLimit, graph.MaxImpactLimit)
	if r != nil {
		return r, nil
	}
	root, r := requireBundlePath(ctx, request)
	if r != nil {
		return r, nil
	}
	b, err := loadBundleContext(ctx, root)
	if err != nil {
		return bundleLoadError("load bundle", err), nil
	}
	if r := parseErrorsResult(root, b.ParseErrors()); r != nil {
		return r, nil
	}
	result, err := graph.ImpactContext(ctx, b, id, depth, limit)
	if errors.Is(err, graph.ErrImpactNotFound) {
		return conceptNotFoundResult(id), nil
	}
	if errors.Is(err, graph.ErrImpactLimit) {
		return stableToolError("resource_limit", "impact exceeds snapshot or reference limits", false), nil
	}
	if err != nil {
		return conceptQueryError("get impact", err), nil
	}
	return jsonStructuredResultContext(ctx, "get impact", result, result), nil
}
