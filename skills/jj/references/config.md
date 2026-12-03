# jj Configuration Reference

jj uses TOML configuration files with layered precedence. This reference covers all config sections, key settings, and the config CLI.

> **Source of truth**: <https://jj-vcs.github.io/jj/latest/config/>. For **CLI commands**, see [cli.md](cli.md). For **revset aliases**, see [revsets.md](revsets.md).


## Config CLI Commands

| Command | Description |
|---------|-------------|
| `jj config edit --user/--repo/--workspace/--file <PATH>` | Open config file in editor |
| `jj config get <NAME>` | Print a config value |
| `jj config list [NAME]` | List config variables and values |
| `jj config path --user/--repo/--workspace` | Print config file path |
| `jj config set --user/--repo/--workspace/--file <PATH> <NAME> <VALUE>` | Set a config value |
| `jj config unset --user/--repo/--workspace/--file <PATH> <NAME>` | Unset a config value |

The `--file <PATH>` option targets a specific configuration file (e.g., files inside a `conf.d/` directory or loaded via `--config-file`). When using `--user`, the first loaded user config file is targeted instead of prompting interactively.

`jj config list` flags: `--include-defaults`, `--include-overridden`, `-T/--template`.


## Conditional Config

Apply config settings conditionally using `[[--scope]]` sections:

```toml
[[--scope]]
--when.repositories = ["~/oss"]
[--scope.user]
email = "oss@example.org"

[[--scope]]
--when.hostnames = ["work-laptop", "work-desktop"]
[--scope.ui]
pager = "delta"

[[--scope]]
--when.commands = ["diff", "show"]
[--scope.ui]
pager = "delta"

[[--scope]]
--when.platforms = ["windows"]
[--scope.ui]
editor = "code -w"

[[--scope]]
--when.environments = ["CI=true"]
[--scope.ui]
paginate = "never"

[[--scope]]
--when.commit-backends = ["git"]
[--scope.ui]
paginate = "never"
```

### Available Conditions

| Condition | Matches |
|-----------|---------|
| `--when.repositories` | Repository path prefix |
| `--when.workspaces` | Workspace path prefix |
| `--when.hostnames` | `operation.hostname` value |
| `--when.commands` | Subcommands by prefix (e.g., `["diff", "log"]`) |
| `--when.platforms` | Platform: `windows`, `linux`, `macos`, `unix`, etc. |
| `--when.environments` | Environment variable values |
| `--when.commit-backends` | Commit backend name (case-sensitive, as printed by `jj util backend name`); never matches outside a repository (jj 0.48+) |


## Diff Editor Settings

| Setting | Values | Default |
|---------|--------|---------|
| `edit-invocation-mode` | `"dir"`, `"file-by-file"` | `"dir"` |

Configured per merge tool:

```toml
[merge-tools.<name>]
edit-invocation-mode = "file-by-file"
```

- `"dir"` — Editor is invoked with a directory containing the left and right sides
- `"file-by-file"` — Editor is launched once per changed file, enabling per-file tools like `vimdiff`

Applies to commands that edit diffs: `jj diffedit`, `jj split`.


## Notable Settings (v0.46.0 / v0.47.0)

| Setting | Description |
|---------|-------------|
| `git.push` | Default target pattern for `jj git push`: a string pattern or array of patterns. The repeatable `--remote` flag also accepts patterns |
| `revsets.git-push` | Default revisions targeted by `jj git push` |
| `git.colocate` | Default colocation behavior for `jj workspace add --colocate` |
| `aliases.<name>.enabled` | Set `false` to disable a built-in or later-layer alias |
| `fix.tools.<name>.line-range-args` | Replaces `line-range-arg`: array of string template args passed to the fix tool (more flexible multi-arg ranges) |

`ui.editor` now supports `$path` and `$line` substitution variables, e.g. `ui.editor = ["emacs", "+$line", "$path"]`.

## Notable Settings (v0.48.0)

| Setting | Description |
|---------|-------------|
| `revsets.workspace-add` | Default parents for the working-copy commit created by `jj workspace add` (default `heads(::@ & immutable())`) |
| `git.confirm-before-push` | Ask for confirmation before `jj git push` applies changes: `always`, `never`, or `on-multiple` (default `never`) |
| `revsets.git-sign-on-push` | Replaces boolean `git.sign-on-push`: a revset of commits to sign on `jj git push` / `jj gerrit upload`, e.g. `"~signed() & mine()"` |
| `git.object-hash` | Object hash for new repos (`sha1`/`sha256`); `jj git clone` now prefers the remote repository's hash automatically (jj 0.48+) |

Graph lines in `jj log`/`jj evolog`/`jj op log`/`jj op show`/`jj op diff` can now be colored via `[colors]` labels `graph line0` .. `graph line11` (a graph with more lines wraps around). Node symbols also receive the `graph` and line labels; the labels have no color by default:

```toml
[colors]
"graph line0" = "red"
"graph line1" = "green"
"graph line2" = "yellow"
```

## Removed Config Options

The following options were removed in v0.42.0 (deprecated since v0.36.0):

| Removed Option | Replacement |
|----------------|-------------|
| `git.auto-local-bookmark` | `remotes.<name>.auto-track-bookmarks` |
| `git.push-new-bookmarks` | `remotes.<name>.auto-track-bookmarks` |

Use `remotes.<name>.auto-track-bookmarks` for flexible bookmark tracking:

```toml
[remotes.origin]
auto-track-bookmarks = "glob:*"
```

