# agenda

[![CI](https://github.com/sanity-labs/agenda/actions/workflows/ci.yml/badge.svg)](https://github.com/sanity-labs/agenda/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/sanity-labs/agenda)](https://github.com/sanity-labs/agenda/releases/latest)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

A terminal dashboard for the things you keep checking, in one TUI you tab
between:

- **PRs**: your open GitHub pull requests, with review requests as a section
  or as their own **Reviews** tab
- **Sessions**: your local agent sessions (Claude Code, Codex, Antigravity),
  with model and estimated cost for Claude
- **Linear**: your assigned Linear issues, plus an inbox and project tree

Every view has the same two-line rows, the same filter, and a markdown
preview beside the list (or floating over it). Network views cache their
last result under `$XDG_CACHE_HOME/agenda`, so the app paints at once and
refreshes behind you.

You need a **Nerd Font** in the terminal, the **`gh` CLI** logged in for the
PRs view, and a Linear API key for the Linear view.

**Contents**: [Install](#install) · [Configuration](#configuration) ·
[Keys](#keys) · [Views](#views) · [Cross-references](#cross-references) ·
[Releasing](#releasing) · [Credit](#credit) · [License](#license)

## Install

```sh
go install github.com/sanity-labs/agenda@latest
```

`agenda` opens on the first tab; `agenda prs`, `agenda reviews`,
`agenda sessions`, `agenda linear` open on that view. `agenda help` lists the
commands (`agenda help prs` or `agenda prs --help` shows one command and its flags), `agenda version` prints the build, `agenda update` says whether a
newer release exists and how to get it for this install (it never replaces
the binary itself). The same check runs once at startup and shows in the tab
bar; `update_check: false` turns it off.

Two views take a target. `agenda linear SRE-1234` opens that issue zoomed,
fetching it in when the source does not list it. `agenda prs --repo agenda
--pr 88` does the same for a PR; `--repo` takes `org/repo`, and a bare name
takes `github.default_org` (a bare name is an error until it is set). `agenda prs --repo agenda` alone lists every open PR
of that repo instead of your own, for this run only: nothing is saved, and
`esc` on the bare list brings your list back.

Shell completion, once per shell:

```sh
agenda completion zsh  > "${fpath[1]}/_agenda"
agenda completion bash > /usr/local/etc/bash_completion.d/agenda
agenda completion fish > ~/.config/fish/completions/agenda.fish
```

To hack on it: `make help` lists the targets; `make run`, `make test`, and
`make check` (formatting, vet, tests: what CI runs). `go run .` works too
(the commands live in `cli.go`, so not `main.go`). [AGENTS.md](AGENTS.md)
and [DESIGN.md](DESIGN.md) hold the conventions and the interaction rules.

## Configuration

`$XDG_CONFIG_HOME/agenda/config.yml` (default `~/.config/agenda/config.yml`),
optional. [`config.example.yml`](./config.example.yml) documents every key.
`ctrl+s` edits all of them in-app, grouped in tabs, and writes back to the
file without touching your comments; it also has a keybind editor. Options
marked `(reload required)` offer `r` in the overlay to reload agenda in place;
leaving without reloading warns once, and `esc` then reverts them.

The one thing that needs setup is Linear:

```yaml
linear:
  token: lin_api_xxx     # linear.app → Settings → Security & access → API keys
```

Review requests show as a section under your own PRs (`w` hides it). To
work through them on their own, give them a tab by enabling the `reviews`
view. The order of `views` is the tab order, so the first one is what
agenda opens on:

```yaml
views: [reviews, prs, sessions, linear]   # opens on Reviews
github:
  review_filter: review-requested:@me is:open archived:false
  hide_approved: true           # someone already approved: the ball is with the author
  hide_dependency_bots: true    # leave Renovate and Dependabot out of the search
  review_max_age: 30d           # leave out PRs untouched for longer (d, w, or Go units)
  mark_reviewed: true           # dim what you have already reviewed
notifications:
  popup: desktop                # a review request arrives: say so
```

With the Reviews tab on, it owns the review search; the PRs tab shows your
own PRs only and `w` says so.

<details>
<summary>Options people reach for most (all off unless noted)</summary>

| Key | Does |
|---|---|
| `hide_preview` | start with the list full width; `v` floats one row's detail |
| `github.diff_pane` | `d` shows the diff in the pane as a file list instead of paging it through `less` |
| `github.review_view` | what `r` opens beside the review popup: `files` (default) or `unified` |
| `github.show_stacks` | badge PRs in a stack with their place (` 2/3`, counted from the one on the default branch) beside the number, flag ones whose base PR merged (`⚠ restack`), and show the full chain in the preview; on by default |
| `github.default_org` | the org a bare `agenda prs --repo name` resolves to; empty (default) makes a bare name an error |
| `github.hide_drafts` | leave draft PRs out of both sections; `D` toggles in-app |
| `grouping` | swimlanes under the active sort (status, repo, Today/Yesterday/…) |
| `remember_on_quit` | a `q` that quits saves the tab and filters; the next start restores them (off) |
| `hide_hidden` | leave rows hidden with `i` out of every list; off (default), they show dimmed and marked |
| `unread`, `unread_sync` | blue dot on rows that arrived since you last looked (on); keep it in step with GitHub notifications |
| `notifications.popup` | `terminal` toast, `desktop` notification or `herdr` toast (over the active Herdr pane, window or not) on new review requests and assignments; `click` opens a desktop one (macOS needs `terminal-notifier`); `sound` picks a bundled sound (`Glass`, `Submarine`…) or `off` |
| `notifications.prs`, `notifications.linear` | a `popup` and `sound` for one view, overriding the global ones (`inherit` or unset keeps them); the Reviews tab follows `prs` |
| `refresh.every` | auto-refresh interval, with per-view overrides |
| `list_jump` | rows `pgup`/`pgdn` and `shift+↑↓` move (5) |
| `mouse` | capture clicks and the wheel (on); off hands the mouse to the terminal so dragging selects and copies text, say from a CI log |
| `daemon` | keep a background agenda fetching and notifying with no window open; the TUI starts one and paints from its cache (see [Daemon](#daemon)) |
| `github.merge` | `m`/`M` in the review popup merge or enable auto-merge, after confirming. The popup says why a PR can't merge (conflicts, behind, blocked); when it is behind, `u` updates the branch and `U` updates by rebase (asks first, force-pushes) |
| `github.sort`, `linear.sort`, `sessions.sort` | the default sort of each view. PRs and Linear remember the last one you picked (Linear per source, `ctrl+p`) and open on that |
| `theme.name` | `catppuccin-mocha`, `tokyonight`, `gruvbox`, `dracula`, `nord`, `rose-pine`, … |
| `toggles: persist` | keep `d`/`c`/`t` and an expanded description across rows instead of per row, and keep a `ctrl+p` tree up after leaving it |
| `footer: false` | hide the hotkey bar |

</details>

Every key binding is remappable per scope under `keys:`. Arrows, `esc` and
`ctrl+c` keep their meaning (you can add keys to those actions, not point
them elsewhere).

## Keys

`?` shows the bindings for whatever has focus.

<details>
<summary>The defaults</summary>

| Scope | Key | Action |
|---|---|---|
| Global | `tab` / `shift+tab`, `1`…`9` | switch view |
| Global | `/`, `f` | filter the loaded rows (fuzzy on word starts, plus GitHub-style terms like `-label:x is:draft`); field-scoped filter popup. `esc` clears it |
| Global | `cmd+k`, `ctrl+k` | quick search. PRs: a number finds that issue or PR in every loaded repo, plus open ones it prefixes; words offer a repo to narrow to (yours, or any in the same orgs), then search inside it. Linear: searches the whole workspace, projects and initiatives included (enter makes one the list's source). Shows `search_results` hits (default 5) in the view's sort order; `enter` opens one like a cross-reference, past any filter. It is also a command palette: the matching commands for the selected item come first (typing `mer` finds Merge). PRs: approve, comment, request changes, merge and auto-merge (as in `r`, same confirmations), rebase onto the base branch when GitHub says it is behind or it conflicts (run with your git in a temporary worktree of the `ghq` clone, so commits are signed as you sign them, then force-pushed with a lease after a `y`; a fork's branch is refused), mark draft or ready, close with comment, resolve threads, add reviewer (fuzzy over the people and teams with access to the repo, GitHub's suggestions first, the PR author and anyone already requested left out; a name that matches nobody is requested as typed; teams are listed when your token can read them, else only people), and remove each requested reviewer. Linear: `Status`, `Priority`, `Labels` (every team and workspace label, children shown under their group, the ones on the issue marked; toggles one at a time, and a name that matches none offers to create it in a group), `Add <project|initiative> to favorites` while one is the shown source, `Assign` (team members, Me first; the current assignee clears it), `Link related issue`, `Add comment` (one line), and `Subscribe to issue` / `Unsubscribe from issue` |
| Global | `→` / `←` | give the keys to the pane / back to the list; in a float, `←` steps a level out |
| Global | `esc` | step back: focus, then the pane, then a float, then zoom. Never quits |
| Global | `v`, `z` | show/hide (or float) the preview; zoom it |
| Global | `l` | follow a cross-reference via a picker |
| Global | `ctrl+s`, `ctrl+r`, `!`, `q` | settings, refresh, message log, quit (closes an open pane or float first; `ctrl+c` quits outright) |
| List | `j`/`k`, `g`/`G`, `ctrl+u`/`ctrl+d`, `pgup`/`pgdn` or `shift+↑↓` | move, top/bottom, half page, jump `list_jump` rows |
| PRs | `enter`, `y`, `s`/`S` | open, copy URL, cycle sort / reverse |
| PRs | `d`, `c`, `t`, `e` | diff (file list), comments, CI jobs, expand description |
| PRs | `r` | review popup: approve, comment, request changes, view diff; `m`/`M` merge with `github.merge`; `u`/`U` update a behind branch (`U` rebases, asks first) |
| PRs | `R`, `X`, `C`, `]`/`[` | reply to thread, resolve thread, new comment, next/previous thread |
| PRs | `w`, `D`, `F` | toggle the review section; hide drafts; edit the section's GitHub search |
| File list | `↑`/`↓`, `+`/`→`, `-`/`←`, `space` | next file when on screen (else scroll a line), expand, collapse, mark reviewed and advance; jump keys scroll |
| Jobs pane | `enter`, `→`/`←`, `]`/`[`, `o`, `p`, `y`, `x` | open a job or a step's log, in/out of a job, next/previous failure, browser, `less`, copy URL, rerun |
| Sessions | `enter`, `y`, `s`/`S` | resume in its directory, copy the transcript path, sort |
| Linear | `enter`, `y`, `b`, `s`/`S` | open, copy URL, copy branch, sort |
| Linear | `ctrl+p`, `c`, `m` | project tree (show and focus; again hides), comments, only-mine in a project or initiative |
| Linear inbox | `space`, `v` | mark the row read without opening it; `v` opens the detail and marks it read in Linear too |

</details>

The mouse works: click tabs, rows, the tree and the hints in the preview;
double-click runs `enter`; the wheel scrolls the pane it is over. Selecting
text needs your terminal's bypass modifier (`shift`, or `option` in iTerm2),
or `mouse: false` (General › Mouse in `ctrl+s`), which hands the mouse back
to the terminal so a drag selects and copies as it normally would.

A pane that has the keys dims the list, so one cursor is lit. A float
(`hide_preview`) has levels: `v` is the description, `c`/`d`/`t` over it is
level two, `←` steps down and `esc` closes the whole thing. The rules are
written down in [DESIGN.md](DESIGN.md).

### Custom commands

`commands:` binds a key in one view to a shell command run against the
selected row. The row reaches the command as environment variables, never
spliced into the command text, so quote them as you would any variable:

```yaml
commands:
  - key: O
    view: prs
    description: open locally
    prompt: { title: Open which branch?, options: [pr, main] }
    args: [repo, number, choice]
    run: ~/bin/open-pr "$1" "$2" "$3"
```

| view | variables |
|---|---|
| `prs` | `AGENDA_REPO` (owner/name), `NUMBER`, `BRANCH`, `BASE`, `URL`, `TITLE`, `AUTHOR` |
| `linear` | `AGENDA_ID`, `URL`, `BRANCH`, `TITLE` |
| `sessions` | `AGENDA_PATH`, `CWD`, `TOOL`, `SESSION_ID`, `TITLE` |

`args` lists fields (lowercase, without the `AGENDA_` prefix, and `choice`
after a prompt) that arrive as `$1`, `$2`, ...; an unknown name refuses the
command. `prompt` asks first and passes the answer as `AGENDA_CHOICE`. A command
runs in the background and toasts its last line of output; `mode:
foreground` hands it the terminal instead, for an editor or a pager. `quit: true`
closes agenda once the command exits 0; a failure keeps it open. A key
that is reserved or already bound in that view is refused, and the message
log (`!`) says why. Commands fire from the list; while a pane has the keys,
they go to the pane.

## Views

**PRs** fetches through `gh api graphql`, one page at a time
(`github.page_size`, 20) and the next as you reach the end. Rows carry state,
CI and review glyphs, diff size, comments, labels and age in fixed columns.
Each section's band names its search and count. Sorts: date, review, checks
(worst first), repo, size, author. `d` lists the changed files with their
counts and expands them inline, with review threads boxed under the lines
they anchor to; it is the one diff view that works past GitHub's 300-file
limit. `t` lists the head commit's check runs grouped by workflow, worst
first: open a job for its steps, a step for its log (cleaned, opened at the
first error), rerun from the pane, and it polls while anything runs. The
selected PR is re-read when the cursor settles, so a check that just
finished shows without waiting for the timer.

**Sessions** scans `~/.claude`, `~/.codex` and `~/.gemini/antigravity-cli`,
parsing only files whose signature changed. Sorts: recent, cwd, tool, msgs,
cost. Sessions are dated by the last timestamp inside the transcript, not
the file's mtime. If history looks short, the files are gone: Claude Code
deletes transcripts after 30 days unless `~/.claude/settings.json` says
otherwise (`{ "cleanupPeriodDays": 3650 }`); it only stops future sweeps.

**Linear** shows your assigned issues by default; the tree (`ctrl+p`) adds
Inbox, All Issues and pinned projects and initiatives, plus Triage (your teams' issues in
triage) with `linear.triage`, or one team's with `linear.triage_team`. Lists load a page at a time
(`linear.filter.limit`, 100) and the next as you reach the end; Linear
gives no total, so the status line reads `100 loaded · more below` until the
last page is in, and `fetching more…` with the tab spinner while a page is on its way. Rows carry priority, state,
`id · project · assignee`, comment count and labels. Sorts: date, status
(in progress, todo, triage, backlog), project, priority. The detail (`v`) puts
the description beside a sidebar (status, project, milestone, labels, pull
requests, related issues) when the pane is about 96 columns or wider;
`linear.detail_sidebar: false` keeps the stacked layout.
`linear.arrow_tree: true` makes `←` from the list open the project pane and `→` in it pick the highlighted entry.

The Inbox shows one row per issue, dim once read. A comment notification
opens (`v`) on the comments, scrolled to that comment; `←` steps back to the
description and `esc` closes the float. Agenda reopens on the source you left
it on.

## Cross-references

Views link to each other and `l` follows the link: a PR to the Linear issue
in its title, branch or body; an issue to its attached PRs (with live
status glyphs) and the sessions that mention it; a session to the issues
and PRs in its transcript. The picker always confirms, even for one target.
Targets loaded in another view jump there; the rest open in the browser,
marked `↗`.

A small shared store (`internal/store`) is how views enrich each other
without importing one another: each publishes the facts it owns and reads
the others'. A view exposes links by implementing `ui.Referencer` and
becomes a destination with `ui.RefTarget`.

## Daemon

With `daemon: true`, agenda keeps a background copy of itself running: the
same views, fetch loops, cache writes and notifications, with no screen.
Review requests and assignments pop while no window is open, and the next
`agenda` paints from a cache that is seconds old instead of fetching first.

The TUI connects on start, starting a daemon when none answers, and then
leaves fetching to it: a view repaints when the daemon rewrites its cache,
`ctrl+r` asks the daemon to refetch, rows you look at are reported so their
unread marks stay cleared, and the footer says `daemon` while it is
connected (`daemon gone` if it drops, at which point the window fetches for
itself and keeps trying the socket). Desktop and `herdr` notifications come
from the daemon and need no window; terminal toasts are forwarded to the
windows that are open, and the ones raised while none was are handed to the
next window that connects, with each in its message log (`!`).

```sh
agenda status    # client and daemon versions, pid, uptime, views, clients
agenda stop      # the daemon quits; open windows fall back to fetching
agenda restart   # stop, then start a fresh one (after an update, or a config change)
agenda daemon    # run it in the foreground, for a service manager or a look at its output
```

The socket and log live in `$XDG_STATE_HOME/agenda` (`~/.local/state/agenda`),
next to `config-writes.log`, one line per settings write (when, which
process, key and value, calling frames) for the day a setting seems to
change by itself.
The daemon reads the config when it starts. A search edited with `F`, or a
setting it acts on changed in the overlay, restarts it on the new file
(the window fetches for itself in the gap and says so with a toast); a
reload (`r`) restarts it along with the window; an edit to the file by hand
wants `agenda restart`. A window that finds a daemon from another build
says so in its message log: until it is restarted, the daemon's caches
lack anything the newer build fetches. With `refresh.every` unset the daemon
refreshes every 5 minutes (a window with no daemon still fetches only on
`ctrl+r`, as before); set it to choose.

## Herdr mode

Inside [Herdr](https://herdr.dev), `agenda --herdr` turns agenda into a jump
list for your work. Bind it to popup keys in Herdr's
`~/.config/herdr/config.toml`:

```toml
[[keys.command]]
key = "prefix+a"
type = "popup"
command = "agenda --herdr prs"   # or linear, sessions
width = "90%"
height = "85%"
```

In the popup, `enter` (or a double-click) jumps to the selection and closes the
popup; `O` still opens PRs and issues in the browser. `esc` steps back out of
whatever is open as usual (a `--repo` list included), then closes the popup
from the bare list.

**How work maps onto Herdr.** A workspace *claims* part of Linear's tree: one
issue, a parent issue with its sub-issues, or a whole project. An issue opens
in the workspace claiming the nearest of those, so every issue of a claimed
project lands in the same workspace. Inside it, each branch gets a git
worktree and a tab whose panes start there (`SRE-5170 · argocd-ops#4471`), and
agents and shells are panes in those tabs. Tabs come and go as you work:
closing one keeps its worktree, and selecting the item again brings it back.

- **Issue:** focuses its tab in the claiming workspace. Starting work on it
  checks out its open PR's branch, or a new branch (Linear's suggested name)
  off the default branch in a clone you pick from a filterable list.
- **PR:** opens in its linked issue's workspace, on its head branch (fetched
  from origin, or GitHub's `pull/N/head` for a fork). A PR with no issue gets a
  workspace of its own. A branch already checked out somewhere is used where it
  is, since git won't check a branch out twice.
- **Session:** focuses the pane running it, or resumes it in a new tab of a
  workspace with a pane in its directory.

When nothing claims an item yet, the popup asks once: a new workspace for the
issue, its parent or its project, or add one of those to the workspace you
opened the popup over. That is how an existing workspace (say `PSC`) takes on
an issue, or a bucket workspace like `KTLO` takes issues one at a time.
Workspaces whose label names an issue (`SRE-2999 Enforce CloudSQL`) are found
without asking. agenda keeps the claims in
`~/.local/state/agenda/herdr-claims.json`, since Herdr drops tool metadata on
restart.

If another tool already tags workspaces, `herdr.claims: tokens` reads the
claims from a workspace token instead (`herdr.claims_token`, default
`agenda-claims`) and keeps no file. The token lists what the workspace holds,
separated by spaces or commas: `SRE-5170`, `agenda#28`, or `project:<id>`
(also `issue:` and `pr:`). agenda only reads it. Herdr keeps one token map per
workspace that any tool can overwrite, so the tool that owns the token is the
one that writes it, and keeps it across a Herdr restart. An item nothing
claims is placed where you choose but not remembered, so the chooser asks
again until that tool tags the workspace.

New worktrees go under `herdr.worktrees_dir` as `<repo>/<branch>`, and clones
are found at `<repos_root>/<owner>/<repo>` (default `~/git`); see the `herdr:`
section of [`config.example.yml`](./config.example.yml).

`herdr.tab_command` runs a command in each tab or workspace agenda creates for
an issue or PR, say an agent wrapper instead of a bare shell. Jumping to a tab
that already exists runs nothing. The item reaches the command through the
environment, never spliced into its text: `AGENDA_ISSUE`, `AGENDA_TITLE`,
`AGENDA_REPO`, `AGENDA_NUMBER` and `AGENDA_BRANCH`.

agenda only ever creates: it does not remove worktrees, branches or claims
once a PR merges. Leave that to git (`git worktree remove`, `git branch -d`)
and Herdr, or to whatever already tidies up after a merge. A claim on a
workspace that is gone is ignored.

## Releasing

Merges to `main` accumulate into a draft release; publishing it tags
`vX.Y.Z` and GoReleaser builds the binaries. Labels drive the version and
the notes: the PR title's conventional prefix sets the type label (`feat:`
bumps minor, `breaking` major, the rest patch), changed paths add area
labels for triage. If the notes look wrong, check the PR's labels.

## Credit

The PRs view and much of the design follow [gh-dash](https://github.com/dlvhdr/gh-dash)
by Dolev Hadar (MIT): the tabbed views, the two-line rows, fetching through
GraphQL for check and review state, the glyph vocabulary, Glamour previews.
The jobs pane follows its companion [gh-enhance](https://github.com/dlvhdr/gh-enhance).
Nothing is vendored; it was rebuilt from reading the source. If you live in
one repo and want the full original, use gh-dash. agenda's reason to exist
is PRs plus sessions plus Linear in one switcher.

Built with [Bubble Tea v2](https://github.com/charmbracelet/bubbletea),
[Lip Gloss](https://github.com/charmbracelet/lipgloss) and
[Glamour](https://github.com/charmbracelet/glamour).

## License

MIT. gh-dash's [license](https://github.com/dlvhdr/gh-dash/blob/main/LICENSE.txt)
covers the ideas this builds on.
