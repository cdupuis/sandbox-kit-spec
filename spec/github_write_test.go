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
}

func TestGitHubWriteActionsAreTheDocumentedVocabulary(t *testing.T) {
	require.Equal(t, []string{
		"pull-request.create", "pull-request.edit", "issue.create", "issue.edit", "comment.create", "comment.edit",
		"review.comment", "review.request-changes", "review.approve", "pull-request.merge",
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
