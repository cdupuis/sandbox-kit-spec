# `com.docker.sandbox/github-write@1`

Bounds on what the sandbox may write to GitHub through its API: which
repositories, which kinds of write, and how each write is marked. Every
body the bounds admit carries a stamp naming the sandbox, and every
write, admitted or refused, is recorded. The capability constrains the
sandbox rather than granting it a credential; reaching GitHub is the
network policy's business and authenticating to it is `credential@1`'s.
Pushes over Git are `git-push@1`'s.

- **Shape**: singleton; `actions` required; `dispatch` and `rerun`
  required exactly when `actions` lists the action each bounds; every
  other field optional.
- **Permission surface**: **yes** — the bounds are part of what made the
  grant acceptable, `review.approve` and `pull-request.merge` let
  the sandbox satisfy a repository's review and merge rules, and
  `workflow.dispatch` and `run.rerun-failed-jobs` run a repository's
  workflows with its secrets.
- **Requires**: `workload-identity@1` in the effective descriptor. The
  stamp is that identity's; a sandbox without one has nothing to mark a
  write with.

## Config

```yaml
capabilities:
  - type: com.docker.sandbox/workload-identity@1
  - type: com.docker.sandbox/github-write@1
    description: Open pull requests and comment as this sandbox
    config:
      repos: [github.com/docker/*]
      actions: [pull-request.create, comment.create]
      stamp: visible         # visible | hidden
```

| Field | Meaning |
|---|---|
| `repos` | `host/owner/repo` patterns the sandbox may write to, in `git-push@1`'s remote grammar. The host is the forge's, `github.com`, whichever API host serves the write. Omitted: any repository. |
| `actions` | The kinds of write the sandbox may perform, from the table below. An empty list admits none. |
| `stamp` | `visible` adds a line of visible text naming the sandbox to each stamped body; `hidden` leaves it out. The hidden block is added either way. Omitted: `visible`. |
| `merge` | Rules for `pull-request.merge`, stated only alongside that action. |
| `merge.methods` | Merge methods the sandbox may use: `merge`, `squash`, `rebase`. Omitted: any. |
| `merge.base` | Fully qualified ref patterns, in `git-push@1`'s ref grammar, the pull request's base branch must match: `refs/heads/main`. Omitted: any. |
| `merge.repos` | Patterns that narrow `repos` for merges. Omitted: every repository `repos` admits. |
| `dispatch` | Rules for `workflow.dispatch`, stated exactly when `actions` lists it. |
| `dispatch.workflows` | Required. Workflow file names the sandbox may start: `promote.yml`. |
| `dispatch.refs` | Required. Full refs the sandbox may start them on: `refs/heads/main` or `refs/tags/v1.2.0`. |
| `dispatch.repos` | Patterns that narrow `repos` for dispatches. Omitted: every repository `repos` admits. |
| `rerun` | Rules for `run.rerun-failed-jobs`, stated exactly when `actions` lists it. |
| `rerun.workflows` | Required. Workflow file names whose runs' failed jobs the sandbox may rerun. |
| `rerun.repos` | Patterns that narrow `repos` for reruns. Omitted: every repository `repos` admits. |

| Action | Covers |
|---|---|
| `pull-request.create` | Opening a pull request |
| `pull-request.edit` | Changing a pull request's title, body, base or state |
| `issue.create` | Opening an issue |
| `issue.edit` | Changing an issue's title, body, labels, assignees or state |
| `comment.create` | Commenting on an issue or a pull request's conversation |
| `comment.edit` | Changing an issue comment or a review comment |
| `review.comment` | A review that comments, a review comment, a reply to one, and changing a review's summary |
| `review.request-changes` | A review that requests changes |
| `review.approve` | A review that approves |
| `pull-request.merge` | Merging a pull request |
| `workflow.dispatch` | Starting a workflow that `dispatch` names, on a ref it names |
| `run.rerun-failed-jobs` | Rerunning the failed jobs of a run of a workflow that `rerun` names |

`review.approve` and `pull-request.merge` are granted by name only. An
approval can satisfy a required-review rule and a merge changes a
protected branch, so a Kit that wants either lists it, and no other
action stands in for it.

No action covers cancelling a run, rerunning a whole run or a single
job, approving a fork's run, or reviewing a deployment; see
[Workflows](#workflows).

- The entry **MUST** state `actions`; a policy that names no list has <!-- tck: github-write@1/actions-stated -->
  not said whether it admits anything.
- Every action **MUST** be one of the spellings above, written out <!-- tck: github-write@1/actions-enumerated -->
  rather than supplied through a reference, so the grant a user reads
  names what it admits.
- A list **MUST NOT** repeat an action. <!-- tck: github-write@1/actions-unique -->
- Every pattern **MUST** match its grammar, and a pattern list <!-- tck: github-write@1/pattern-grammar -->
  **MUST NOT** be empty or repeat a pattern; omit the field to leave
  that dimension unbounded.
- `stamp` and each merge method **MUST** be one of the listed spellings; <!-- tck: github-write@1/values-enumerated -->
  `stamp` may also be a reference.
- `merge` **MUST** state at least one rule. <!-- tck: github-write@1/merge-states-rule -->
- `merge` **MUST NOT** be stated unless `actions` lists <!-- tck: github-write@1/merge-needs-action -->
  `pull-request.merge`.
- An entry that lists `workflow.dispatch` or `run.rerun-failed-jobs` <!-- tck: github-write@1/workflow-rules-stated -->
  **MUST** state the block that bounds it: `dispatch` with `workflows`
  and `refs`, or `rerun` with `workflows`. A grant to start or rerun
  workflows names which.
- `dispatch` and `rerun` **MUST NOT** be stated unless `actions` lists <!-- tck: github-write@1/workflow-rules-need-action -->
  the action each bounds.
- Every workflow and every dispatch ref **MUST** be written out, in a <!-- tck: github-write@1/workflow-names-literal -->
  list that is not empty and repeats no value. A workflow is a file
  name directly under `.github/workflows` ending in `.yml` or `.yaml`.
  A dispatch ref is a full `refs/heads/` or `refs/tags/` ref. Neither is
  a path, a bare number, a `*` or a reference.
- The entry **MUST NOT** state a field this page does not define. <!-- tck: github-write@1/fields-closed -->

## The stamp

A stamp is an HTML comment appended to the Markdown body of a write,
after a blank line. GitHub stores it with the body and does not render
it:

```text
<!-- sbx-identity
Sandbox-Id: spiffe://sbx.docker.com/org/acme/user/kim/sandbox/0b7c9f2e-5d1a-4c3b-8e6f-123456789abc
Sandbox-Kit: sha256:4f5c…
-->
```

The first line is exactly `<!-- sbx-identity`, the last exactly `-->`,
and each line between them is a `Key: value` trailer. `Sandbox-Id` and
`Sandbox-Kit` are the trailers `workload-identity@1` writes on commits,
with the same values. A runtime may add trailers of its own, such as a
signature over the write; a reader ignores the keys it does not know.

Under `stamp: visible` the block is preceded by one line that begins
`<sub>Sandbox-Id:` and shows the same identifier to a person reading
the rendered page. That line is a courtesy, not evidence: only the
block, checked against the runtime's ledger, says who wrote the text.

## Workflows

```yaml
capabilities:
  - type: com.docker.sandbox/workload-identity@1
  - type: com.docker.sandbox/github-write@1
    description: Start the promotion from main and rerun its failed jobs
    config:
      repos: [github.com/docker/*]
      actions: [pull-request.create, workflow.dispatch, run.rerun-failed-jobs]
      dispatch:
        workflows: [promote.yml]
        refs: [refs/heads/main]
        repos: [github.com/docker/narwhal]
      rerun:
        workflows: [promote.yml]
        repos: [github.com/docker/narwhal]
```

GitHub's [Create a workflow dispatch
event](https://docs.github.com/en/rest/actions/workflows#create-a-workflow-dispatch-event)
endpoint, `POST /repos/{owner}/{repo}/actions/workflows/{workflow_id}/dispatches`,
takes the workflow by its number or by its file name. The runtime
admits the file name only, compared with `dispatch.workflows` exactly.
A number names a file the request does not show. `gh workflow run`
looks the workflow up and posts its number, so it is refused; post
with the file name instead:

```sh
gh api repos/docker/narwhal/actions/workflows/promote.yml/dispatches \
  -f ref=refs/heads/main
```

The body's `ref` is, in GitHub's words, "a branch or tag name". A
repository can hold a branch and a tag both called `main`, and a short
`ref` does not say which one the workflow runs from. The runtime
therefore admits a `ref` only when it is one of `dispatch.refs`
exactly. `main` is refused even when
`refs/heads/main` is listed, so a Kit that promotes from `main`
dispatches with `ref: refs/heads/main`. `gh workflow run` sends the
default branch's short name when `--ref` is not given.

A dispatch has no Markdown body, so nothing is stamped. Its `inputs`
pass unchanged. They are the workflow's own parameters, and text added
to one would change what the workflow runs with. The runtime's record
of the dispatch is what attributes the run to the sandbox.

`POST /repos/{owner}/{repo}/actions/runs/{run_id}/rerun-failed-jobs`
names a run, not a workflow, so the runtime reads the run first and
judges its workflow file against `rerun.workflows`. GitHub reruns the
failed jobs and the jobs that depend on them, with the privileges of
the actor who started the run ([Re-running workflows and
jobs](https://docs.github.com/en/actions/how-tos/manage-workflow-runs/re-run-workflows-and-jobs)).
GitHub's documentation does not say whether a rerun job that uses an
environment with required reviewers waits for their approval again.
A Kit that must not get past a reviewer leaves out of
`rerun.workflows` every workflow with a job that uses such an
environment.

The runtime refuses the requests below whatever the entry declares.
Each one ends a run, reruns jobs that already passed, or decides an
approval that belongs to a person or a protection rule.

| Request | Endpoint, below `/repos/{owner}/{repo}/actions` |
|---|---|
| Cancel a run | `POST runs/{run_id}/cancel` |
| Force-cancel a run | `POST runs/{run_id}/force-cancel` |
| Rerun a whole run | `POST runs/{run_id}/rerun` |
| Rerun one job | `POST jobs/{job_id}/rerun` |
| Approve a fork pull request's run | `POST runs/{run_id}/approve` |
| Approve or reject pending deployments | `POST runs/{run_id}/pending_deployments` |
| Review a custom deployment protection rule | `POST runs/{run_id}/deployment_protection_rule` |

## Runtime behavior

A conforming runtime, for a sandbox granted this capability:

- **MUST** refuse every write to the GitHub API that no declared action <!-- tck: github-write@1/undeclared-refused -->
  covers or whose repository is outside `repos`, before GitHub applies
  it. A write is any request that is not a read: one the runtime cannot
  classify is refused, not forwarded.
- **MUST** refuse a GraphQL request that carries a mutation or a <!-- tck: github-write@1/graphql-mutations-refused -->
  subscription, or that it cannot parse. Queries pass. A mutation names
  no repository or action the bounds could be judged against.
- **MUST** refuse an approving review unless `review.approve` is <!-- tck: github-write@1/approve-merge-named -->
  declared and a merge unless `pull-request.merge` is, and **MUST NOT**
  treat any other action as implying either.
- **SHOULD** show `review.approve` and `pull-request.merge` to the user <!-- tck: github-write@1/approve-merge-shown -->
  by name when it asks for the grant, apart from the other actions.
- **MUST** refuse a merge whose method, base branch or repository is <!-- tck: github-write@1/merge-bounded -->
  outside `merge`, and one that does not name the head commit it
  expects, so a merge cannot take in a commit pushed after it was
  decided.
- **MUST** add the identity's trailers to the message of the commit a <!-- tck: github-write@1/merge-attributed -->
  merge creates, as `workload-identity@1` does for commits made in the
  sandbox, and record the resulting commit. A merge by a method that
  creates no commit whose message the runtime can write, as a rebase
  on GitHub does, is refused.
- **MUST** refuse review dismissals and branch-protection changes, <!-- tck: github-write@1/protection-refused -->
  whatever the entry declares.
- **MUST** refuse a workflow dispatch unless its path names the <!-- tck: github-write@1/dispatch-bounded -->
  workflow by a file name `dispatch.workflows` lists, its `ref` is one
  of `dispatch.refs` exactly, and its repository is inside
  `dispatch.repos` when that is stated. A workflow named by its number
  and a short ref are refused.
- **MUST NOT** stamp or otherwise change a dispatch's body. <!-- tck: github-write@1/dispatch-inputs-unchanged -->
- **MUST** refuse a rerun of a run's failed jobs unless the run's <!-- tck: github-write@1/rerun-bounded -->
  workflow file is one `rerun.workflows` lists and its repository is
  inside `rerun.repos` when that is stated. The runtime reads the run's
  workflow from GitHub before forwarding the rerun, and refuses the
  rerun when it cannot.
- **MUST** refuse cancelling or force-cancelling a run, rerunning a <!-- tck: github-write@1/run-control-refused -->
  whole run or a single job, approving a run, and reviewing a pending
  deployment or a deployment protection rule, whatever the entry
  declares.
- **MUST** stamp every body of an admitted write with the sandbox's <!-- tck: github-write@1/body-stamped -->
  `Sandbox-Id`, in the form above.
- **SHOULD** add `Sandbox-Kit` to the stamp when the kit digest is <!-- tck: github-write@1/kit-stamped -->
  known.
- **MUST** add the visible line under `stamp: visible`. <!-- tck: github-write@1/stamp-mode-honored -->
- **MUST NOT** add the visible line under `stamp: hidden`. <!-- tck: github-write@1/hidden-stamp-honored -->
- **MUST** remove every stamp and visible line already in a body before <!-- tck: github-write@1/foreign-stamp-removed -->
  adding its own, so a body never carries a stamp the runtime did not
  write for that request.
- **MUST** refuse a write whose body it cannot read or cannot stamp <!-- tck: github-write@1/unstampable-refused -->
  within GitHub's size limit. A body is never truncated to make room.
- **MUST** tell the client which rule refused a write, in the response, <!-- tck: github-write@1/refusal-explained -->
  so the agent can act on it.
- **MUST** record every admitted write GitHub accepted and every <!-- tck: github-write@1/outcomes-recorded -->
  refusal where the runtime's ledger can show it, naming the repository
  and the action.
- **MUST NOT** record the text of a body; a digest identifies it. <!-- tck: github-write@1/body-not-recorded -->
- **MUST** refuse a required entry when it cannot intercept the <!-- tck: github-write@1/unavailable-refuses-required -->
  sandbox's GitHub API requests, or when the sandbox has no workload
  identity to stamp them with. An optional entry is skipped and
  recorded.

Interception is at the runtime's egress. A write made outside it, such
as an edit in GitHub's web interface, is outside this capability: the
stamp says what the sandbox wrote, not what the text is now. A runtime
that can close only part of the path refuses the entry rather than
enforcing part of it.

The sandbox writes with the credential the runtime already presents for
it, usually the person's. GitHub therefore attributes each write to
that person; the stamp and the ledger are what tell the sandbox's
writes from theirs.

## Composition

A workload, mixin or enclosing set can declare the capability.
Contributions intersect, so a mixin can only narrow what the workload
allows: the merged `actions` are those every contribution lists, and so
are the merged `merge.methods`, `dispatch.workflows`, `dispatch.refs`
and `rerun.workflows`. A `merge`, `dispatch` or `rerun` block survives
only while the merged `actions` still list its action. `visible` wins
over `hidden`. Two different `repos`, `merge.base`, `merge.repos`,
`dispatch.repos` or `rerun.repos` lists have no single-list
intersection and are refused, as are two written-out lists with
nothing in common; one Kit adopts the other's list. A required
declaration wins over optional ones.

One Kit alone therefore cannot add `review.approve`,
`pull-request.merge`, `workflow.dispatch` or `run.rerun-failed-jobs`,
or a workflow or ref, to a set whose other Kits declare the capability
without them.

## Gate

The entry contributes its type and config digest to the runtime-service
portion of the surface. Any change to the bounds, narrowing included,
stops for approval: a user who accepted one policy has not accepted
another.
