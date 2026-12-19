package spec

import (
	"regexp"
	"slices"
	"strings"
)

// GitHubWriteActions lists every action a github-write entry may name,
// in the order the capability page tables them.
func GitHubWriteActions() []string {
	return []string{
		GitHubActionPullRequestCreate, GitHubActionPullRequestEdit,
		GitHubActionIssueCreate, GitHubActionIssueEdit,
		GitHubActionCommentCreate, GitHubActionCommentEdit,
		GitHubActionReviewComment, GitHubActionReviewRequestChanges, GitHubActionReviewApprove,
		GitHubActionPullRequestMerge,
	}
}

// GitHubWriteMergeMethods lists the merge methods a github-write entry
// may name.
func GitHubWriteMergeMethods() []string {
	return []string{GitHubMergeMethodMerge, GitHubMergeMethodSquash, GitHubMergeMethodRebase}
}

// validateGitHubWriteNeed decodes and checks one github-write entry.
func validateGitHubWriteNeed(path string, i int, n Capability) (*GitHubWrite, error) {
	if err := validateGitHubWritePresence(path, i, n); err != nil {
		return nil, err
	}
	var w GitHubWrite
	if err := DecodeCapabilityConfig(n, &w); err != nil {
		return nil, configErrorf(path, i, err)
	}
	if err := validateGitHubWritePatterns(path+".config.repos", i, "repos", w.Repos, gitPushRemote,
		"a repository is host/owner/repo with a lowercase DNS host and at most one *"); err != nil {
		return nil, err
	}
	if err := validateGitHubWriteLiterals(path+".config.actions", i, "actions", w.Actions, GitHubWriteActions()); err != nil {
		return nil, err
	}
	if err := validateEnum(path+".config.stamp", i, "github-write stamp", w.Stamp, GitHubStampVisible, GitHubStampHidden); err != nil {
		return nil, err
	}
	if w.Merge == nil {
		return &w, nil
	}
	if !slices.Contains(w.Actions, GitHubActionPullRequestMerge) {
		return nil, fieldErrorf(path+".config.merge", "capabilities[%d]: github-write merge states rules for %s, which actions does not list", i, GitHubActionPullRequestMerge)
	}
	if err := validateGitHubWriteLiterals(path+".config.merge.methods", i, "merge.methods", w.Merge.Methods, GitHubWriteMergeMethods()); err != nil {
		return nil, err
	}
	if err := validateGitHubWritePatterns(path+".config.merge.base", i, "merge.base", w.Merge.Base, gitPushRef,
		"a base pattern starts with refs/ and has at most one *"); err != nil {
		return nil, err
	}
	if err := validateGitHubWritePatterns(path+".config.merge.repos", i, "merge.repos", w.Merge.Repos, gitPushRemote,
		"a repository is host/owner/repo with a lowercase DNS host and at most one *"); err != nil {
		return nil, err
	}
	return &w, nil
}

// validateGitHubWritePresence judges what the entry states before values
// are known. Actions is the one list whose emptiness means something, so
// it must be stated; every other list is omitted rather than emptied.
func validateGitHubWritePresence(path string, i int, n Capability) error {
	actions, stated := n.Config["actions"]
	if !stated || actions == nil {
		return fieldErrorf(path+".config.actions", "capabilities[%d]: github-write must state actions; list what the sandbox may write, or [] for nothing", i)
	}
	if err := gitHubWriteWrittenOut(path+".config.actions", i, "actions", actions); err != nil {
		return err
	}
	for _, field := range []string{"repos", "stamp", "merge"} {
		if v, present := n.Config[field]; present && v == nil {
			return fieldErrorf(path+".config."+field, "capabilities[%d]: github-write %s must not be null", i, field)
		}
	}
	if v, present := n.Config["repos"]; present && emptyList(v) {
		return fieldErrorf(path+".config.repos", "capabilities[%d]: github-write repos is empty; omit it to allow every repository", i)
	}
	merge, present := n.Config["merge"]
	if !present {
		return nil
	}
	obj, ok := merge.(map[string]any)
	if !ok || len(obj) == 0 {
		return fieldErrorf(path+".config.merge", "capabilities[%d]: github-write merge must state methods, base or repos", i)
	}
	for _, field := range []string{"methods", "base", "repos"} {
		if v, present := obj[field]; present && (v == nil || emptyList(v)) {
			return fieldErrorf(path+".config.merge."+field, "capabilities[%d]: github-write merge.%s is empty; omit it instead", i, field)
		}
	}
	return gitHubWriteWrittenOut(path+".config.merge.methods", i, "merge.methods", obj["methods"])
}

// gitHubWriteWrittenOut refuses a reference where the entry names what
// it admits. It is a presence rule because a parameterized entry's
// values are otherwise not judged until they are bound, by which time
// the user has approved a grant that did not name them.
func gitHubWriteWrittenOut(path string, i int, field string, v any) error {
	values, _ := v.([]any)
	if s, ok := v.(string); ok {
		values = []any{s}
	}
	for _, item := range values {
		if s, ok := item.(string); ok && (ContainsArgRef(s) || ContainsEnvRef(s)) {
			return fieldErrorf(path, "capabilities[%d]: github-write %s value %q is a reference; each value must be written out", i, field, s)
		}
	}
	return nil
}

func validateGitHubWritePatterns(path string, i int, field string, values []string, pattern *regexp.Regexp, rule string) error {
	seen := map[string]bool{}
	for _, v := range values {
		if !ContainsArgRef(v) && !ContainsEnvRef(v) && (!pattern.MatchString(v) || strings.Count(v, "*") > 1) {
			return fieldErrorf(path, "capabilities[%d]: github-write %s value %q is invalid: %s", i, field, v, rule)
		}
		if seen[v] {
			return fieldErrorf(path, "capabilities[%d]: github-write %s lists %q twice", i, field, v)
		}
		seen[v] = true
	}
	return nil
}

// validateGitHubWriteLiterals checks a list whose values are written out:
// a reference is refused, so the entry a user approves names each action
// and merge method it admits.
func validateGitHubWriteLiterals(path string, i int, field string, values, allowed []string) error {
	seen := map[string]bool{}
	for _, v := range values {
		if !slices.Contains(allowed, v) {
			return fieldErrorf(path, "capabilities[%d]: github-write %s value %q must be one of %s, written out", i, field, v, joinQuoted(allowed))
		}
		if seen[v] {
			return fieldErrorf(path, "capabilities[%d]: github-write %s lists %q twice", i, field, v)
		}
		seen[v] = true
	}
	return nil
}

// MergeGitHubWrites intersects two policies into the one the merged kit
// enforces: the actions and merge methods both list, and the visible
// stamp when either asks for it. Two different pattern lists have no
// single-list intersection, so they are refused and the authors asked to
// agree on one. Merge rules survive only while the merged actions still
// list the merge.
func MergeGitHubWrites(a, b GitHubWrite) (GitHubWrite, error) {
	out := GitHubWrite{
		Actions: intersectOrdered(GitHubWriteActions(), a.Actions, b.Actions),
		Stamp:   mergeGitHubStamp(a.Stamp, b.Stamp),
	}
	repos, err := gitHubWriteSameOrSingle("repos", a.Repos, b.Repos)
	if err != nil {
		return GitHubWrite{}, err
	}
	out.Repos = repos
	if !slices.Contains(out.Actions, GitHubActionPullRequestMerge) || (a.Merge == nil && b.Merge == nil) {
		return out, nil
	}
	var ma, mb GitHubWriteMerge
	if a.Merge != nil {
		ma = *a.Merge
	}
	if b.Merge != nil {
		mb = *b.Merge
	}
	merge := GitHubWriteMerge{}
	switch {
	case len(ma.Methods) == 0:
		merge.Methods = slices.Clone(mb.Methods)
	case len(mb.Methods) == 0:
		merge.Methods = slices.Clone(ma.Methods)
	default:
		merge.Methods = intersectOrdered(GitHubWriteMergeMethods(), ma.Methods, mb.Methods)
		if len(merge.Methods) == 0 {
			return GitHubWrite{}, gitHubWriteMergeError{field: "merge.methods", disjoint: true}
		}
	}
	if merge.Base, err = gitHubWriteSameOrSingle("merge.base", ma.Base, mb.Base); err != nil {
		return GitHubWrite{}, err
	}
	if merge.Repos, err = gitHubWriteSameOrSingle("merge.repos", ma.Repos, mb.Repos); err != nil {
		return GitHubWrite{}, err
	}
	out.Merge = &merge
	return out, nil
}

// mergeGitHubStamp keeps the stamp hidden only when every contribution
// asks for that: an omitted stamp is the visible default.
func mergeGitHubStamp(a, b string) string {
	if a == GitHubStampHidden && b == GitHubStampHidden {
		return GitHubStampHidden
	}
	if a == "" && b == "" {
		return ""
	}
	return GitHubStampVisible
}

// intersectOrdered returns the values of order both lists hold. The
// result is never nil, so an empty intersection encodes as an empty list
// rather than an absent one.
func intersectOrdered(order, a, b []string) []string {
	out := []string{}
	for _, v := range order {
		if slices.Contains(a, v) && slices.Contains(b, v) {
			out = append(out, v)
		}
	}
	return out
}

type gitHubWriteMergeError struct {
	field    string
	disjoint bool
}

func (e gitHubWriteMergeError) Error() string {
	if e.disjoint {
		return "both bound github-write " + e.field + " to lists with nothing in common; the merged kit could not merge at all, so one kit has to adopt the other's list"
	}
	return "both bound github-write " + e.field + " to different lists; the merged kit cannot write to the intersection of two patterns, so one kit has to adopt the other's list"
}

func gitHubWriteSameOrSingle(field string, a, b []string) ([]string, error) {
	out, err := sameOrSingle(field, a, b)
	if err != nil {
		return nil, gitHubWriteMergeError{field: field}
	}
	return out, nil
}
