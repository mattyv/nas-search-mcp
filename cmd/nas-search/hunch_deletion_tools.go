package main

import (
	"context"
	"errors"

	"github.com/mattyv/nas-search-mcp/internal/memoryapi"
	"github.com/mattyv/nas-search-mcp/internal/policy"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type deletionSelector struct {
	Scope  string `json:"scope,omitempty"`
	Key    string `json:"key,omitempty" jsonschema:"one exact key, mutually exclusive with prefix"`
	Prefix string `json:"prefix,omitempty" jsonschema:"literal case-sensitive folder prefix ending in /, mutually exclusive with key"`
}

type deletionFolder struct {
	Scope  string `json:"scope,omitempty"`
	Prefix string `json:"prefix" jsonschema:"literal case-sensitive folder prefix ending in /, for example smoketest/"`
}

func registerHunchDeletionTools(server *mcp.Server, store memoryapi.Store, roots []string, defaultScope string, approval *hunchApproval) {
	tool := func(name, desc string, read bool) *mcp.Tool {
		return &mcp.Tool{Name: name, Description: desc + " One scope only. Maximum 50 keys and 200 links. Outside dependents block deletion. Existing backups remain." + memEvidenceNote,
			Annotations: &mcp.ToolAnnotations{ReadOnlyHint: read, DestructiveHint: boolPtr(!read), OpenWorldHint: boolPtr(false)}}
	}
	run := func(ctx context.Context, in deletionSelector, request bool) (*mcp.CallToolResult, map[string]any, error) {
		scope, err := writeScope(in.Scope, defaultScope, roots)
		if err != nil {
			return nil, nil, err
		}
		if !policy.HunchDeleteSelector(in.Key, in.Prefix) {
			return nil, nil, memInvalid("choose one exact key or one nonempty folder prefix ending in /")
		}
		// Even destructive tools only invoke the preview operation through the socket.
		result, err := store.Hunch(ctx, roots, memoryapi.HunchRequest{Op: "delete_preview", Scope: scope, Key: in.Key, Prefix: in.Prefix})
		if err != nil {
			return nil, nil, memError(err)
		}
		p := result.DeletePreview
		if p == nil || len(p.Items) == 0 || p.Digest == "" {
			return nil, nil, errors.New("deletion preview unavailable")
		}
		blockers, revisions := 0, 0
		for _, item := range p.Items {
			blockers += len(item.Blockers)
			revisions += item.Revisions
		}
		out := map[string]any{"state": "preview", "scope": scope, "items": p.Items, "count": len(p.Items), "revisions": revisions}
		if p.Prefix != "" {
			out["prefix"] = p.Prefix
		} else {
			out["key"] = p.Key
		}
		if !policy.HunchDeleteReady(p.Digest, p.Digest, blockers) {
			out["state"] = "blocked"
			out["message"] = "Nothing deleted. Review the listed external dependents before requesting deletion."
		} else if request {
			link, err := approval.prepare(ctx, p)
			if err != nil {
				return nil, nil, err
			}
			for key, v := range link {
				out[key] = v
			}
		}
		return nil, out, nil
	}
	mcp.AddTool(server, tool("hunch_delete_preview", "Preview all revisions and direct dependencies affected by deleting one exact key or a folder prefix. Supply either key or prefix. No writes or approval request.", true),
		func(ctx context.Context, _ *mcp.CallToolRequest, in deletionSelector) (*mcp.CallToolResult, map[string]any, error) {
			return run(ctx, in, false)
		})
	const review = " Show the owner the approval link. They must sign in and type the exact selection in the private memory editor. This call never deletes records."
	mcp.AddTool(server, tool("hunch_delete", "Request approval to permanently delete all live revisions of one exact Hunch key."+review, false),
		func(ctx context.Context, _ *mcp.CallToolRequest, in hunchRecallInput) (*mcp.CallToolResult, map[string]any, error) {
			return run(ctx, deletionSelector{Scope: in.Scope, Key: in.Key}, true)
		})
	mcp.AddTool(server, tool("hunch_delete_prefix", "Request approval to permanently delete all live Hunch revisions under one folder prefix."+review, false),
		func(ctx context.Context, _ *mcp.CallToolRequest, in deletionFolder) (*mcp.CallToolResult, map[string]any, error) {
			return run(ctx, deletionSelector{Scope: in.Scope, Prefix: in.Prefix}, true)
		})
}
