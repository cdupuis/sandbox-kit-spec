package spec

import (
	"regexp"
	"slices"
	"strings"
)

var (
	// gitHubWorkflowFile is a file name under .github/workflows. A
	// numeric workflow id or a path would let a request name a different
	// file than the grant does, so neither is accepted, and neither is *.
	gitHubWorkflowFile = regexp.MustCompile(`^[A-Za-z0-9._-]+\.(yml|yaml)$`)

	// gitHubDispatchRef is a full branch or tag ref with no *. A short
	// name can be a branch and a tag at once, so only a full ref names
	// the one ref a run starts on.
	gitHubDispatchRef = regexp.MustCompile(`^refs/(heads|tags)/[A-Za-z0-9._-]+(/[A-Za-z0-9._-]+)*$`)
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
		GitHubActionWorkflowDispatch, GitHubActionRunRerunFailedJobs,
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
	if w.Merge != nil {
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
	}
	const workflowRule = "a workflow is its file name under .github/workflows, such as promote.yml: no path, number or *"
	const repoRule = "a repository is host/owner/repo with a lowercase DNS host and at most one *"
	if w.Dispatch != nil {
		if err := validateGitHubWritePatterns(path+".config.dispatch.workflows", i, "dispatch.workflows", w.Dispatch.Workflows, gitHubWorkflowFile, workflowRule); err != nil {
			return nil, err
		}
		if err := validateGitHubWritePatterns(path+".config.dispatch.refs", i, "dispatch.refs", w.Dispatch.Refs, gitHubDispatchRef,
			"a ref is refs/heads/<branch> or refs/tags/<tag>, written out with no *"); err != nil {
			return nil, err
		}
		if err := validateGitHubWritePatterns(path+".config.dispatch.repos", i, "dispatch.repos", w.Dispatch.Repos, gitPushRemote, repoRule); err != nil {
			return nil, err
		}
	}
	if w.Rerun != nil {
		if err := validateGitHubWritePatterns(path+".config.rerun.workflows", i, "rerun.workflows", w.Rerun.Workflows, gitHubWorkflowFile, workflowRule); err != nil {
			return nil, err
		}
		if err := validateGitHubWritePatterns(path+".config.rerun.repos", i, "rerun.repos", w.Rerun.Repos, gitPushRemote, repoRule); err != nil {
			return nil, err
		}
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
	for _, field := range []string{"repos", "stamp", "merge", "dispatch", "rerun"} {
		if v, present := n.Config[field]; present && v == nil {
			return fieldErrorf(path+".config."+field, "capabilities[%d]: github-write %s must not be null", i, field)
		}
	}
	if v, present := n.Config["repos"]; present && emptyList(v) {
		return fieldErrorf(path+".config.repos", "capabilities[%d]: github-write repos is empty; omit it to allow every repository", i)
	}
	for _, b := range gitHubWriteBlocks {
		if err := validateGitHubWriteBlock(path, i, n.Config, actions, b); err != nil {
			return err
		}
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

// gitHubWriteBlock is a block that bounds one action. Required lists
// name what the action reaches and are written out; optional lists
// narrow the entry's repos and may be references.
type gitHubWriteBlock struct {
	field, action      string
	required, optional []string
	reach              string
}

var gitHubWriteBlocks = []gitHubWriteBlock{
	{field: "dispatch", action: GitHubActionWorkflowDispatch, required: []string{"workflows", "refs"}, optional: []string{"repos"},
		reach: "the workflows and refs it may start"},
	{field: "rerun", action: GitHubActionRunRerunFailedJobs, required: []string{"workflows"}, optional: []string{"repos"},
		reach: "the workflows whose failed jobs it may rerun"},
}

// validateGitHubWriteBlock requires the block exactly when actions lists
// its action. An action with no block would reach every workflow, and a
// block with no action would read as a grant it is not.
func validateGitHubWriteBlock(path string, i int, config map[string]any, actions any, b gitHubWriteBlock) error {
	blockPath := path + ".config." + b.field
	v, present := config[b.field]
	var listed bool
	switch list := actions.(type) {
	case []any:
		listed = slices.Contains(list, any(b.action))
	case []string:
		listed = slices.Contains(list, b.action)
	}
	switch {
	case listed && !present:
		return fieldErrorf(blockPath, "capabilities[%d]: github-write actions lists %s, so it must state %s with %s", i, b.action, b.field, b.reach)
	case !listed && present:
		return fieldErrorf(blockPath, "capabilities[%d]: github-write %s states rules for %s, which actions does not list", i, b.field, b.action)
	case !present:
		return nil
	}
	obj, ok := v.(map[string]any)
	for _, field := range b.required {
		if _, stated := obj[field]; !ok || !stated {
			return fieldErrorf(blockPath, "capabilities[%d]: github-write %s must state %s", i, b.field, strings.Join(b.required, " and "))
		}
	}
	for _, field := range b.required {
		if v := obj[field]; v == nil || emptyList(v) {
			return fieldErrorf(blockPath+"."+field, "capabilities[%d]: github-write %s.%s is empty; name at least one", i, b.field, field)
		}
	}
	for _, field := range b.optional {
		if v, stated := obj[field]; stated && (v == nil || emptyList(v)) {
			return fieldErrorf(blockPath+"."+field, "capabilities[%d]: github-write %s.%s is empty; omit it instead", i, b.field, field)
		}
	}
	for _, field := range b.required {
		if err := gitHubWriteWrittenOut(blockPath+"."+field, i, b.field+"."+field, obj[field]); err != nil {
			return err
		}
	}
	return nil
}

// gitHubWriteWrittenOut refuses a reference where the entry names what
// it admits. It is a presence rule because a parameterized entry's
// values are otherwise not judged until they are bound, by which time
// the user has approved a grant that did not name them.
func gitHubWriteWrittenOut(path string, i int, field string, v any) error {
	values, _ := v.([]any)
	switch v := v.(type) {
	case string:
		values = []any{v}
	case []string:
		for _, s := range v {
			values = append(values, s)
		}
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
// enforces: the actions, merge methods, workflows and dispatch refs both
// list, and the visible stamp when either asks for it. Two different
// pattern lists have no single-list intersection, so they are refused
// and the authors asked to agree on one. A block of rules survives only
// while the merged actions still list the action it bounds.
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
	if slices.Contains(out.Actions, GitHubActionPullRequestMerge) && (a.Merge != nil || b.Merge != nil) {
		if out.Merge, err = mergeGitHubWriteMerge(a.Merge, b.Merge); err != nil {
			return GitHubWrite{}, err
		}
	}
	if slices.Contains(out.Actions, GitHubActionWorkflowDispatch) && (a.Dispatch != nil || b.Dispatch != nil) {
		var da, db GitHubWriteDispatch
		if a.Dispatch != nil {
			da = *a.Dispatch
		}
		if b.Dispatch != nil {
			db = *b.Dispatch
		}
		dispatch := GitHubWriteDispatch{}
		if dispatch.Workflows, err = gitHubWriteIntersect("dispatch.workflows", da.Workflows, db.Workflows); err != nil {
			return GitHubWrite{}, err
		}
		if dispatch.Refs, err = gitHubWriteIntersect("dispatch.refs", da.Refs, db.Refs); err != nil {
			return GitHubWrite{}, err
		}
		if dispatch.Repos, err = gitHubWriteSameOrSingle("dispatch.repos", da.Repos, db.Repos); err != nil {
			return GitHubWrite{}, err
		}
		out.Dispatch = &dispatch
	}
	if slices.Contains(out.Actions, GitHubActionRunRerunFailedJobs) && (a.Rerun != nil || b.Rerun != nil) {
		var ra, rb GitHubWriteRerun
		if a.Rerun != nil {
			ra = *a.Rerun
		}
		if b.Rerun != nil {
			rb = *b.Rerun
		}
		rerun := GitHubWriteRerun{}
		if rerun.Workflows, err = gitHubWriteIntersect("rerun.workflows", ra.Workflows, rb.Workflows); err != nil {
			return GitHubWrite{}, err
		}
		if rerun.Repos, err = gitHubWriteSameOrSingle("rerun.repos", ra.Repos, rb.Repos); err != nil {
			return GitHubWrite{}, err
		}
		out.Rerun = &rerun
	}
	return out, nil
}

func mergeGitHubWriteMerge(a, b *GitHubWriteMerge) (*GitHubWriteMerge, error) {
	var ma, mb GitHubWriteMerge
	if a != nil {
		ma = *a
	}
	if b != nil {
		mb = *b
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
			return nil, gitHubWriteMergeError{field: "merge.methods", disjoint: true}
		}
	}
	var err error
	if merge.Base, err = gitHubWriteSameOrSingle("merge.base", ma.Base, mb.Base); err != nil {
		return nil, err
	}
	if merge.Repos, err = gitHubWriteSameOrSingle("merge.repos", ma.Repos, mb.Repos); err != nil {
		return nil, err
	}
	return &merge, nil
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
		return "both bound github-write " + e.field + " to lists with nothing in common; the merged kit would admit none of them, so one kit has to adopt the other's list"
	}
	return "both bound github-write " + e.field + " to different lists; the merged kit cannot write to the intersection of two patterns, so one kit has to adopt the other's list"
}

// gitHubWriteIntersect intersects two lists of written-out values, which
// unlike patterns have an exact intersection. A list only one kit states
// binds the merged kit alone.
func gitHubWriteIntersect(field string, a, b []string) ([]string, error) {
	switch {
	case len(a) == 0:
		return slices.Clone(b), nil
	case len(b) == 0:
		return slices.Clone(a), nil
	}
	out := []string{}
	for _, v := range slices.Sorted(slices.Values(a)) {
		if slices.Contains(b, v) {
			out = append(out, v)
		}
	}
	if len(out) == 0 {
		return nil, gitHubWriteMergeError{field: field, disjoint: true}
	}
	return out, nil
}

func gitHubWriteSameOrSingle(field string, a, b []string) ([]string, error) {
	out, err := sameOrSingle(field, a, b)
	if err != nil {
		return nil, gitHubWriteMergeError{field: field}
	}
	return out, nil
}
