package spec

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func gitHubWriteKit(t *testing.T, kind, config string) *Descriptor {
	t.Helper()
	return mustDecode(t, "schemaVersion: \"3\"\nkind: "+kind+"\nversion: \"1.0.0\"\ncapabilities:\n  - type: "+CapabilityGitHubWrite+"\n"+config)
}

func TestGitHubWriteValidation(t *testing.T) {
	valid := []string{
		"    config: {actions: [pull-request.create, comment.create]}\n",
		"    config: {actions: []}\n",
		"    config: {repos: [github.com/docker/*], actions: [issue.create, issue.edit], stamp: hidden}\n",
		"    config: {actions: [review.comment, review.request-changes, review.approve]}\n",
		"    config: {actions: [pull-request.merge]}\n",
		"    config: {actions: [pull-request.merge], merge: {methods: [squash, rebase]}}\n",
		"    config: {actions: [comment.edit, pull-request.merge], merge: {base: [refs/heads/feature/*], repos: [github.com/docker/sandboxes]}}\n",
		"    config: {repos: ['github.com/${{ kit.args.org }}/*'], actions: [pull-request.edit], stamp: '${{ kit.args.stamp }}'}\n    optional: true\n",
		"    config: {actions: [workflow.dispatch], dispatch: {workflows: [promote.yml], refs: [refs/heads/main]}}\n",
		"    config: {repos: [github.com/docker/*], actions: [workflow.dispatch, run.rerun-failed-jobs], dispatch: {workflows: [promote.yml, release.yaml], refs: [refs/heads/main, refs/tags/v1.0.0], repos: [github.com/docker/narwhal]}, rerun: {workflows: [promote.yml], repos: [github.com/docker/narwhal]}}\n",
		"    config: {actions: [run.rerun-failed-jobs], rerun: {workflows: [ci.yml]}}\n",
		"    config: {actions: [workflow.dispatch], dispatch: {workflows: [promote.yml], refs: [refs/heads/main], repos: ['github.com/${{ kit.args.org }}/narwhal']}}\n    optional: true\n",
	}
	for _, config := range valid {
		for _, kind := range []string{KindWorkload, KindMixin} {
			_, err := Validate(gitHubWriteKit(t, kind, config))
			require.NoError(t, err, "%s: %s", kind, config)
		}
	}

	invalid := []struct{ config, want string }{
		{"", "must state actions"},
		{"    config: {}\n", "must state actions"},
		{"    config: {repos: [github.com/docker/*]}\n", "must state actions"},
		{"    config: {actions: null}\n", "must state actions"},
		{"    config: {actions: [pull-request.approve]}\n", "must be one of"},
		{"    config: {actions: ['${{ kit.args.action }}']}\n", "written out"},
		{"    config: {actions: [comment.create, comment.create]}\n", "twice"},
		{"    config: {actions: [comment.create], repos: []}\n", "repos is empty"},
		{"    config: {actions: [comment.create], repos: null}\n", "must not be null"},
		{"    config: {actions: [comment.create], repos: [GitHub.com/docker/x]}\n", "lowercase DNS host"},
		{"    config: {actions: [comment.create], repos: [github.com]}\n", "host/owner/repo"},
		{"    config: {actions: [comment.create], repos: ['github.com/*/*']}\n", "at most one *"},
		{"    config: {actions: [comment.create], repos: [github.com/a/b, github.com/a/b]}\n", "twice"},
		{"    config: {actions: [comment.create], stamp: loud}\n", `must be one of "visible" or "hidden"`},
		{"    config: {actions: [comment.create], stamp: null}\n", "must not be null"},
		{"    config: {actions: [comment.create], merge: {methods: [squash]}}\n", "which actions does not list"},
		{"    config: {actions: [pull-request.merge], merge: {}}\n", "must state methods, base or repos"},
		{"    config: {actions: [pull-request.merge], merge: null}\n", "must not be null"},
		{"    config: {actions: [pull-request.merge], merge: {methods: []}}\n", "merge.methods is empty"},
		{"    config: {actions: [pull-request.merge], merge: {methods: [fast-forward]}}\n", "must be one of"},
		{"    config: {actions: [pull-request.merge], merge: {base: [main]}}\n", "starts with refs/"},
		{"    config: {actions: [pull-request.merge], merge: {base: null}}\n", "merge.base is empty"},
		{"    config: {actions: [pull-request.merge], merge: {repos: [sandboxes]}}\n", "host/owner/repo"},
		{"    config: {actions: [pull-request.merge], merge: {methods: ['${{ kit.args.method }}']}}\n", "written out"},
		{"    config: {actions: [pull-request.merge], merge: {auto: true}}\n", "unknown field"},
		{"    config: {actions: [comment.create], dismiss: true}\n", "unknown field"},
		{"    config: {actions: [workflow.dispatch], dispatch: {workflows: ['${{ kit.args.workflow }}'], refs: [refs/heads/main]}}\n", "dispatch.workflows value \"${{ kit.args.workflow }}\" is a reference; each value must be written out"},
		{"    config: {actions: [workflow.dispatch], dispatch: {workflows: [promote.yml], refs: ['refs/heads/${{ kit.args.branch }}']}}\n", "dispatch.refs value \"refs/heads/${{ kit.args.branch }}\" is a reference; each value must be written out"},
		{"    config: {actions: [run.rerun-failed-jobs], rerun: {workflows: ['${{ kit.args.workflow }}']}}\n", "rerun.workflows value \"${{ kit.args.workflow }}\" is a reference; each value must be written out"},
		{"    config: {actions: [workflow.dispatch], dispatch: {workflows: [.github/workflows/promote.yml], refs: [refs/heads/main]}}\n", "no path, number or *"},
		{"    config: {actions: [workflow.dispatch], dispatch: {workflows: [workflows/promote.yml], refs: [refs/heads/main]}}\n", "no path, number or *"},
		{"    config: {actions: [workflow.dispatch], dispatch: {workflows: ['12345'], refs: [refs/heads/main]}}\n", "no path, number or *"},
		{"    config: {actions: [workflow.dispatch], dispatch: {workflows: ['*.yml'], refs: [refs/heads/main]}}\n", "no path, number or *"},
		{"    config: {actions: [workflow.dispatch], dispatch: {workflows: [promote.*], refs: [refs/heads/main]}}\n", "no path, number or *"},
		{"    config: {actions: [run.rerun-failed-jobs], rerun: {workflows: [.github/workflows/ci.yml]}}\n", "rerun.workflows value \".github/workflows/ci.yml\" is invalid"},
		{"    config: {actions: [run.rerun-failed-jobs], rerun: {workflows: ['12345']}}\n", "no path, number or *"},
		{"    config: {actions: [workflow.dispatch], dispatch: {workflows: [promote.yml], refs: [main]}}\n", "refs/heads/<branch> or refs/tags/<tag>"},
		{"    config: {actions: [workflow.dispatch], dispatch: {workflows: [promote.yml], refs: ['refs/heads/*']}}\n", "refs/heads/<branch> or refs/tags/<tag>"},
		{"    config: {actions: [workflow.dispatch], dispatch: {workflows: [promote.yml], refs: [refs/pull/1/head]}}\n", "refs/heads/<branch> or refs/tags/<tag>"},
		{"    config: {actions: [workflow.dispatch], dispatch: {workflows: [promote.yml], refs: [heads/main]}}\n", "refs/heads/<branch> or refs/tags/<tag>"},
		{"    config: {actions: [workflow.dispatch], dispatch: {workflows: [promote.yml, promote.yml], refs: [refs/heads/main]}}\n", "dispatch.workflows lists \"promote.yml\" twice"},
		{"    config: {actions: [workflow.dispatch], dispatch: {workflows: [promote.yml], refs: [refs/heads/main, refs/heads/main]}}\n", "dispatch.refs lists \"refs/heads/main\" twice"},
		{"    config: {actions: [run.rerun-failed-jobs], rerun: {workflows: [ci.yml, ci.yml]}}\n", "rerun.workflows lists \"ci.yml\" twice"},
		{"    config: {actions: [workflow.dispatch], dispatch: {workflows: [], refs: [refs/heads/main]}}\n", "dispatch.workflows is empty; name at least one"},
		{"    config: {actions: [workflow.dispatch], dispatch: {workflows: null, refs: [refs/heads/main]}}\n", "dispatch.workflows is empty; name at least one"},
		{"    config: {actions: [workflow.dispatch], dispatch: {workflows: [promote.yml], refs: []}}\n", "dispatch.refs is empty; name at least one"},
		{"    config: {actions: [run.rerun-failed-jobs], rerun: {workflows: []}}\n", "rerun.workflows is empty; name at least one"},
		{"    config: {actions: [workflow.dispatch], dispatch: {workflows: [promote.yml], refs: [refs/heads/main], repos: []}}\n", "dispatch.repos is empty; omit it instead"},
		{"    config: {actions: [workflow.dispatch], dispatch: {workflows: [promote.yml], refs: [refs/heads/main], repos: null}}\n", "dispatch.repos is empty; omit it instead"},
		{"    config: {actions: [run.rerun-failed-jobs], rerun: {workflows: [ci.yml], repos: []}}\n", "rerun.repos is empty; omit it instead"},
		{"    config: {actions: [workflow.dispatch], dispatch: null}\n", "github-write dispatch must not be null"},
		{"    config: {actions: [run.rerun-failed-jobs], rerun: null}\n", "github-write rerun must not be null"},
		{"    config: {actions: [workflow.dispatch]}\n", "actions lists workflow.dispatch, so it must state dispatch"},
		{"    config: {actions: [workflow.dispatch, run.rerun-failed-jobs], dispatch: {workflows: [promote.yml], refs: [refs/heads/main]}}\n", "actions lists run.rerun-failed-jobs, so it must state rerun"},
		{"    config: {actions: [workflow.dispatch], dispatch: {workflows: [promote.yml]}}\n", "github-write dispatch must state workflows and refs"},
		{"    config: {actions: [workflow.dispatch], dispatch: {refs: [refs/heads/main]}}\n", "github-write dispatch must state workflows and refs"},
		{"    config: {actions: [workflow.dispatch], dispatch: promote.yml}\n", "github-write dispatch must state workflows and refs"},
		{"    config: {actions: [run.rerun-failed-jobs], rerun: {repos: [github.com/docker/narwhal]}}\n", "github-write rerun must state workflows"},
		{"    config: {actions: [run.rerun-failed-jobs], rerun: {}}\n", "github-write rerun must state workflows"},
		{"    config: {actions: [comment.create], dispatch: {workflows: [promote.yml], refs: [refs/heads/main]}}\n", "github-write dispatch states rules for workflow.dispatch, which actions does not list"},
		{"    config: {actions: [workflow.dispatch], dispatch: {workflows: [promote.yml], refs: [refs/heads/main]}, rerun: {workflows: [promote.yml]}}\n", "github-write rerun states rules for run.rerun-failed-jobs, which actions does not list"},
		{"    config: {actions: [workflow.dispatch], dispatch: {workflows: [promote.yml], refs: [refs/heads/main], inputs: {a: b}}}\n", "unknown field"},
		{"    config: {actions: [run.rerun-failed-jobs], rerun: {workflows: [ci.yml], jobs: [build]}}\n", "unknown field"},
		{"    config: {actions: [workflow.dispatch], dispatch: {workflows: [promote.yml], refs: [refs/heads/main], repos: [narwhal]}}\n", "host/owner/repo"},
		{"    config: {actions: [run.rerun-failed-jobs], rerun: {workflows: [ci.yml], repos: [narwhal]}}\n", "host/owner/repo"},
	}
	for _, action := range []string{"workflow.cancel", "run.cancel", "run.force-cancel", "run.rerun", "job.rerun", "run.approve", "deployment.approve", "deployment.review"} {
		invalid = append(invalid, struct{ config, want string }{"    config: {actions: [" + action + "]}\n", "must be one of"})
	}
	for _, tt := range invalid {
		_, err := Validate(gitHubWriteKit(t, KindWorkload, tt.config))
		require.ErrorContains(t, err, tt.want, tt.config)
	}

	_, err := Validate(&Descriptor{SchemaVersion: SchemaVersion, Kind: KindWorkload, Capabilities: []Capability{
		{Type: CapabilityGitHubWrite, Config: map[string]any{"actions": []any{GitHubActionCommentCreate}}},
		{Type: CapabilityGitHubWrite, Config: map[string]any{"actions": []any{GitHubActionIssueCreate}}},
	}})
	require.ErrorContains(t, err, "already declared")

	_, err = Validate(&Descriptor{SchemaVersion: SchemaVersion, Kind: KindWorkload, Capabilities: []Capability{
		{Type: CapabilityGitHubWrite, Config: map[string]any{"actions": []string{GitHubActionWorkflowDispatch}}},
	}})
	require.ErrorContains(t, err, "must state dispatch", "a config built in Go names its actions as strings, and the dispatch still needs its rules")
	_, err = Validate(&Descriptor{SchemaVersion: SchemaVersion, Kind: KindWorkload, Capabilities: []Capability{
		{Type: CapabilityGitHubWrite, Config: map[string]any{
			"actions":  []string{GitHubActionWorkflowDispatch},
			"dispatch": map[string]any{"workflows": []string{"${{ kit.args.workflow }}"}, "refs": []string{"refs/heads/main"}},
		}},
	}})
	require.ErrorContains(t, err, "is a reference; each value must be written out", "nor can such a config name a workflow through a reference")
}

func TestGitHubWriteActionsAreTheDocumentedVocabulary(t *testing.T) {
	require.Equal(t, []string{
		"pull-request.create", "pull-request.edit", "issue.create", "issue.edit", "comment.create", "comment.edit",
		"review.comment", "review.request-changes", "review.approve", "pull-request.merge",
		"workflow.dispatch", "run.rerun-failed-jobs",
	}, GitHubWriteActions())
	require.Equal(t, []string{"merge", "squash", "rebase"}, GitHubWriteMergeMethods())
}

func TestGitHubWriteMergeIntersects(t *testing.T) {
	workload := contribute(t, "agent", `schemaVersion: "3"
kind: workload
version: "1.0.0"
capabilities:
  - type: com.docker.sandbox/github-write@1
    optional: true
    config:
      repos: [github.com/docker/*]
      actions: [pull-request.create, comment.create, review.approve, pull-request.merge]
      stamp: hidden
      merge: {methods: [squash, merge], base: [refs/heads/feature/*]}
`)
	mixin := contribute(t, "policy", `schemaVersion: "3"
kind: mixin
version: "1.0.0"
capabilities:
  - type: com.docker.sandbox/github-write@1
    config:
      actions: [comment.create, pull-request.create, pull-request.merge, issue.create]
      merge: {methods: [rebase, squash], repos: [github.com/docker/sandboxes]}
`)
	out := mergeOK(t, workload, mixin).Descriptor
	require.Len(t, out.Capabilities, 1)
	require.False(t, out.Capabilities[0].Optional, "required wins")
	merged, err := GitHubWriteOf(out.Capabilities)
	require.NoError(t, err)
	require.Equal(t, &GitHubWrite{
		Repos:   []string{"github.com/docker/*"},
		Actions: []string{GitHubActionPullRequestCreate, GitHubActionCommentCreate, GitHubActionPullRequestMerge},
		Stamp:   GitHubStampVisible,
		Merge: &GitHubWriteMerge{
			Methods: []string{GitHubMergeMethodSquash},
			Base:    []string{"refs/heads/feature/*"},
			Repos:   []string{"github.com/docker/sandboxes"},
		},
	}, merged, "a kit that did not list review.approve removes it from the set")
	_, err = Validate(out)
	require.NoError(t, err)

	commenter := contribute(t, "commenter", `schemaVersion: "3"
kind: mixin
version: "1.0.0"
capabilities:
  - type: com.docker.sandbox/github-write@1
    config: {actions: [comment.create], stamp: hidden}
`)
	out = mergeOK(t, workload, commenter).Descriptor
	merged, err = GitHubWriteOf(out.Capabilities)
	require.NoError(t, err)
	require.Equal(t, &GitHubWrite{
		Repos:   []string{"github.com/docker/*"},
		Actions: []string{GitHubActionCommentCreate},
		Stamp:   GitHubStampHidden,
	}, merged, "merge rules go with the merge action, and hidden holds only when every kit asks for it")
	_, err = Validate(out)
	require.NoError(t, err)

	reader := contribute(t, "reader", `schemaVersion: "3"
kind: mixin
version: "1.0.0"
capabilities:
  - type: com.docker.sandbox/github-write@1
    config: {actions: []}
`)
	out = mergeOK(t, workload, reader).Descriptor
	merged, err = GitHubWriteOf(out.Capabilities)
	require.NoError(t, err)
	require.Equal(t, []string{}, merged.Actions, "a kit that admits nothing leaves the set admitting nothing")
	_, err = Validate(out)
	require.NoError(t, err, "the merged entry still states actions")

	for _, tt := range []struct{ config, want string }{
		{"{repos: [github.com/moby/*], actions: [comment.create]}", "github-write repos"},
		{"{actions: [pull-request.merge], merge: {methods: [rebase]}}", "nothing in common"},
		{"{actions: [pull-request.merge], merge: {base: [refs/heads/main]}}", "github-write merge.base"},
	} {
		other := contribute(t, "other", "schemaVersion: \"3\"\nkind: mixin\nversion: \"1.0.0\"\ncapabilities:\n  - type: com.docker.sandbox/github-write@1\n    config: "+tt.config+"\n")
		_, err = Merge([]Contribution{workload, other}, MergeOptions{})
		require.ErrorContains(t, err, tt.want, tt.config)
		require.ErrorContains(t, err, "agent capabilities[0] and other capabilities[0]", tt.config)
	}
}

func TestGitHubWriteWorkflowRulesIntersect(t *testing.T) {
	workload := contribute(t, "agent", `schemaVersion: "3"
kind: workload
version: "1.0.0"
capabilities:
  - type: com.docker.sandbox/github-write@1
    config:
      actions: [comment.create, workflow.dispatch, run.rerun-failed-jobs]
      dispatch: {workflows: [promote.yml, release.yml], refs: [refs/heads/main, refs/tags/v1.0.0], repos: [github.com/docker/narwhal]}
      rerun: {workflows: [release.yml, ci.yml, promote.yml]}
`)
	mixin := contribute(t, "policy", `schemaVersion: "3"
kind: mixin
version: "1.0.0"
capabilities:
  - type: com.docker.sandbox/github-write@1
    config:
      actions: [run.rerun-failed-jobs, workflow.dispatch]
      dispatch: {workflows: [release.yml, promote.yml, deploy.yml], refs: [refs/heads/main]}
      rerun: {workflows: [promote.yml, ci.yml], repos: [github.com/docker/narwhal]}
`)
	out := mergeOK(t, workload, mixin).Descriptor
	merged, err := GitHubWriteOf(out.Capabilities)
	require.NoError(t, err)
	require.Equal(t, &GitHubWrite{
		Actions: []string{GitHubActionWorkflowDispatch, GitHubActionRunRerunFailedJobs},
		Dispatch: &GitHubWriteDispatch{
			Workflows: []string{"promote.yml", "release.yml"},
			Refs:      []string{"refs/heads/main"},
			Repos:     []string{"github.com/docker/narwhal"},
		},
		Rerun: &GitHubWriteRerun{
			Workflows: []string{"ci.yml", "promote.yml"},
			Repos:     []string{"github.com/docker/narwhal"},
		},
	}, merged, "workflows and refs both kits name survive, and a list only one kit states binds the merged kit")
	_, err = Validate(out)
	require.NoError(t, err)

	rerunner := contribute(t, "rerunner", `schemaVersion: "3"
kind: mixin
version: "1.0.0"
capabilities:
  - type: com.docker.sandbox/github-write@1
    config: {actions: [run.rerun-failed-jobs, comment.create], rerun: {workflows: [ci.yml]}}
`)
	out = mergeOK(t, workload, rerunner).Descriptor
	merged, err = GitHubWriteOf(out.Capabilities)
	require.NoError(t, err)
	require.Equal(t, &GitHubWrite{
		Actions: []string{GitHubActionCommentCreate, GitHubActionRunRerunFailedJobs},
		Rerun:   &GitHubWriteRerun{Workflows: []string{"ci.yml"}},
	}, merged, "dispatch rules go with the dispatch action")
	_, err = Validate(out)
	require.NoError(t, err)

	for _, tt := range []struct{ config, want string }{
		{"{actions: [workflow.dispatch], dispatch: {workflows: [deploy.yml], refs: [refs/heads/main]}}", "github-write dispatch.workflows to lists with nothing in common"},
		{"{actions: [workflow.dispatch], dispatch: {workflows: [promote.yml], refs: [refs/heads/dev]}}", "github-write dispatch.refs to lists with nothing in common"},
		{"{actions: [run.rerun-failed-jobs], rerun: {workflows: [lint.yml]}}", "github-write rerun.workflows to lists with nothing in common"},
		{"{actions: [workflow.dispatch], dispatch: {workflows: [promote.yml], refs: [refs/heads/main], repos: [github.com/docker/sandboxes]}}", "github-write dispatch.repos"},
	} {
		other := contribute(t, "other", "schemaVersion: \"3\"\nkind: mixin\nversion: \"1.0.0\"\ncapabilities:\n  - type: com.docker.sandbox/github-write@1\n    config: "+tt.config+"\n")
		_, err = Merge([]Contribution{workload, other}, MergeOptions{})
		require.ErrorContains(t, err, tt.want, tt.config)
		require.ErrorContains(t, err, "agent capabilities[0] and other capabilities[0]", tt.config)
	}
}

func TestGitHubWriteSurface(t *testing.T) {
	kit := func(actions ...any) *Descriptor {
		return &Descriptor{SchemaVersion: SchemaVersion, Kind: KindWorkload, Capabilities: []Capability{
			{Type: CapabilityWorkloadIdentity},
			{Type: CapabilityGitHubWrite, Config: map[string]any{"actions": actions}},
		}}
	}
	s := SurfaceOf(kit(GitHubActionCommentCreate))
	require.Len(t, s.Services, 2, "the bounds are permission surface beside the identity they need")
	require.NotEmpty(t, DiffWidenings(s, SurfaceOf(kit(GitHubActionCommentCreate, GitHubActionReviewApprove))), "adding an approval stops for approval")
	require.NotEmpty(t, DiffWidenings(s, SurfaceOf(kit())), "so does narrowing: the user accepted another policy")
}
