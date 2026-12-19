# `com.docker.sandbox/github-write@1`

Bounds on what the sandbox may write to GitHub through its API: which
repositories, which kinds of write, and how each write is marked. Every
write the bounds admit carries a stamp naming the sandbox, and every
write, admitted or refused, is recorded. The capability constrains the
sandbox rather than granting it a credential; reaching GitHub is the
network policy's business and authenticating to it is `credential@1`'s.
Pushes over Git are `git-push@1`'s.

- **Shape**: singleton; `actions` required, every other field optional.
- **Permission surface**: **yes** — the bounds are part of what made the
  grant acceptable, and `review.approve` and `pull-request.merge` let
  the sandbox satisfy a repository's review and merge rules.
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

`review.approve` and `pull-request.merge` are granted by name only. An
approval can satisfy a required-review rule and a merge changes a
protected branch, so a Kit that wants either lists it, and no other
action stands in for it.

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
are the merged `merge.methods`. `visible` wins over `hidden`. Two
different `repos`, `merge.base` or `merge.repos` lists have no
single-list intersection and are refused, as are two `merge.methods`
lists with no method in common; one Kit adopts the other's list. A
required declaration wins over optional ones.

One Kit alone therefore cannot add `review.approve` or
`pull-request.merge` to a set whose other Kits declare the capability
without them.

## Gate

The entry contributes its type and config digest to the runtime-service
portion of the surface. Any change to the bounds, narrowing included,
stops for approval: a user who accepted one policy has not accepted
another.
