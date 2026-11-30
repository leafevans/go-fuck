# Configuration reference

## Settings file

Settings are stored in `settings.json` inside the go-fuck directory of the user configuration
directory returned by Go's `os.UserConfigDir()`:

| Operating system | Path                                                                            |
| ---------------- | ------------------------------------------------------------------------------- |
| Linux / BSD      | `~/.config/go-fuck/settings.json` (or `$XDG_CONFIG_HOME/go-fuck/settings.json`) |
| macOS            | `~/Library/Application Support/go-fuck/settings.json`                           |
| Windows          | `%AppData%\go-fuck\settings.json`                                               |

The file is created with the default settings on first use. JSON does not support comments, so the
generated file contains an explanatory `_comment` field; it is ignored when the file is loaded.

Unknown keys are ignored by default, so a settings file written by a newer go-fuck keeps working
with an older one. They are reported by `go-fuck --doctor` and by a correction run, so a typo such
as `rule` instead of `rules` does not go unnoticed. Rule names in `rules`, `exclude_rules` and
`priority` are validated the same way: an unknown name is reported with its setting, because a typo
would otherwise silently ignore the rule or its priority override. Contradictory rule settings are
reported too: a rule that appears in both `rules` and `exclude_rules`, or a `priority` override for an
excluded or disabled rule, would be silently ignored (`exclude_rules` wins). Values out of range are
reported the same way and replaced with the defaults: `wait_command` and `wait_slow_command` must be between 1 and
3600 seconds (a zero or negative value used to kill the re-run command immediately), and
`history_limit` and `num_close_matches` must not be negative. Set `strict_settings` (or
`GOFUCK_STRICT_SETTINGS=true`) to reject unknown keys instead: the file is reported as invalid and
not applied. Invalid JSON or a value of the wrong type is always reported and the file is not
applied, so go-fuck falls back to the built-in defaults instead of running with a half applied
configuration. From 1.0.0
the keys above and their meaning are frozen; new optional keys may be added in minor releases.

A minimal file that customizes a few values:

```json
{
	"rules": ["All rules enabled"],
	"exclude_rules": ["git_push"],
	"capture_mode": "auto",
	"wait_command": 10,
	"require_confirmation": true,
	"priority": {
		"cd_mkdir": 100
	},
	"settings": {}
}
```

## Settings keys

| Key                             | Type              | Default                                                      | Meaning                                                                                                                                                                                                  |
| ------------------------------- | ----------------- | ------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `rules`                         | array of strings  | `["All rules enabled"]`                                      | Rules that are enabled. The sentinel value `"All rules enabled"` enables every rule that is enabled by default; list explicit rule names to enable exactly those rules.                                  |
| `exclude_rules`                 | array of strings  | `[]`                                                         | Rules that are never loaded, even when enabled.                                                                                                                                                          |
| `wait_command`                  | integer           | `3`                                                          | Seconds to wait for the output of the re-run command.                                                                                                                                                    |
| `require_confirmation`          | boolean           | `true`                                                       | Ask before executing a corrected command.                                                                                                                                                                |
| `fzf`                           | boolean           | `false`                                                      | Use [fzf](https://github.com/junegunn/fzf) as the selection prompt when it is installed. Falls back to the built-in prompt automatically.                                                                |
| `strict_settings`               | boolean           | `false`                                                      | Reject unknown top-level keys as an error instead of ignoring and warning about them.                                                                                                                    |
| `no_colors`                     | boolean           | `false`                                                      | Disable colored output.                                                                                                                                                                                  |
| `debug`                         | boolean           | `false`                                                      | Print debug information to stderr.                                                                                                                                                                       |
| `priority`                      | object of integer | `{}`                                                         | Per-rule priority overrides. Lower values are tried first; the built-in default is `1000`.                                                                                                               |
| `history_limit`                 | integer           | `0`                                                          | Maximum number of shell history lines that are read. `0` means no limit.                                                                                                                                 |
| `alter_history`                 | boolean           | `true`                                                       | Write the corrected command back to the shell history.                                                                                                                                                   |
| `wait_slow_command`             | integer           | `15`                                                         | Seconds to wait for the output of commands listed in `slow_commands`.                                                                                                                                    |
| `slow_commands`                 | array of strings  | `["lein", "react-native", "gradle", "./gradlew", "vagrant"]` | Commands that are expected to be slow to re-run.                                                                                                                                                         |
| `repeat`                        | boolean           | `false`                                                      | If the corrected command fails, run go-fuck again.                                                                                                                                                       |
| `capture_mode`                  | string            | `"auto"`                                                     | Capture policy: `auto` prefers the terminal log and falls back to rerun, `instant` never reruns, `rerun` skips terminal capture. See [Terminal capture](../README.md#terminal-capture-and-instant-mode). |
| `instant_mode`                  | boolean           | deprecated                                                   | Legacy compatibility key. Without `capture_mode`, `true` maps to `auto` and `false` maps to `rerun`.                                                                                                     |
| `num_close_matches`             | integer           | `3`                                                          | Maximum number of close matches suggested for misspelled commands.                                                                                                                                       |
| `env`                           | object of string  | `{"LC_ALL": "C", "LANG": "C", "GIT_TRACE": "1"}`             | Environment variables added when the failed command is re-run.                                                                                                                                           |
| `excluded_search_path_prefixes` | array of strings  | `[]`                                                         | `PATH` prefixes that are skipped when searching for executables.                                                                                                                                         |
| `settings`                      | object            | `{} in the default file`                                     | Rule-specific string settings, read by rules with `conf.Current().String(key, default)`.                                                                                                                 |

## Rules disabled by default

The legacy `git_commit_reset` and `git_commit_amend` rules are disabled by default:
no generic commit failure proves that rewriting the previous commit is the right fix.
Explicitly list either name in `rules` only if you want these history-rewriting suggestions.
Their suggestions include a warning in the reason; known hook, identity and merge failures
remain excluded even when you opt in.

`port_already_in_use` is also disabled by default. A port conflict does not imply that
its owner is safe to terminate. Explicitly enable it in `rules` only if you want
termination suggestions; it requires `lsof` and a single valid TCP listener PID.
Inspect the owner before accepting: PID lookup cannot eliminate process-exit or
PID-reuse races between displaying a suggestion and executing it.

## Environment variables

Most settings can also be set with environment variables. The modern prefix is `GOFUCK_`; the legacy
`THEFUCK_` prefix from the original implementation is still recognized, so an existing thefuck
configuration keeps working. For example, `GOFUCK_WAIT_COMMAND=10` and
`THEFUCK_WAIT_COMMAND=10` do the same thing. If both prefixes are set for the same legacy setting,
the `THEFUCK_*` variable is applied last and wins. `GOFUCK_CAPTURE_MODE` takes precedence over the
deprecated instant-mode variables.

| Suffix                          | Type                                                                              | Example                                                                                              | Corresponding setting                                               |
| ------------------------------- | --------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------- |
| `RULES`                         | colon separated list                                                              | `GOFUCK_RULES='sudo:no_command'`                                                                     | `rules`; the token `DEFAULT_RULES` stands for `"All rules enabled"` |
| `EXCLUDE_RULES`                 | colon separated list                                                              | `GOFUCK_EXCLUDE_RULES='git_push'`                                                                    | `exclude_rules`                                                     |
| `WAIT_COMMAND`                  | integer seconds                                                                   | `GOFUCK_WAIT_COMMAND=10`                                                                             | `wait_command`                                                      |
| `REQUIRE_CONFIRMATION`          | boolean                                                                           | `GOFUCK_REQUIRE_CONFIRMATION=false`                                                                  | `require_confirmation`                                              |
| `FZF`                           | boolean                                                                           | `GOFUCK_FZF=true`                                                                                    | `fzf`                                                               |
| `STRICT_SETTINGS`               | boolean                                                                           | `GOFUCK_STRICT_SETTINGS=true`                                                                        | `strict_settings`                                                   |
| `NO_COLORS`                     | boolean                                                                           | `GOFUCK_NO_COLORS=true`                                                                              | `no_colors`                                                         |
| `DEBUG`                         | boolean                                                                           | `GOFUCK_DEBUG=true`                                                                                  | `debug`                                                             |
| `PRIORITY`                      | `rule=priority` list separated by colons                                          | `GOFUCK_PRIORITY='cd_mkdir=100:git_push=900'`                                                        | `priority`                                                          |
| `HISTORY_LIMIT`                 | integer                                                                           | `GOFUCK_HISTORY_LIMIT=2000`                                                                          | `history_limit`                                                     |
| `ALTER_HISTORY`                 | boolean                                                                           | `GOFUCK_ALTER_HISTORY=false`                                                                         | `alter_history`                                                     |
| `WAIT_SLOW_COMMAND`             | integer seconds                                                                   | `GOFUCK_WAIT_SLOW_COMMAND=30`                                                                        | `wait_slow_command`                                                 |
| `SLOW_COMMANDS`                 | colon separated list                                                              | `GOFUCK_SLOW_COMMANDS='lein:gradle'`                                                                 | `slow_commands`                                                     |
| `REPEAT`                        | boolean                                                                           | `GOFUCK_REPEAT=true`                                                                                 | `repeat`                                                            |
| `CAPTURE_MODE`                  | `auto`, `instant` or `rerun`                                                      | `GOFUCK_CAPTURE_MODE=auto`                                                                           | `capture_mode`                                                      |
| `INSTANT_MODE`                  | boolean, deprecated                                                               | `GOFUCK_INSTANT_MODE=true`                                                                           | maps to `capture_mode` when no explicit mode is set                 |
| `NUM_CLOSE_MATCHES`             | integer                                                                           | `GOFUCK_NUM_CLOSE_MATCHES=5`                                                                         | `num_close_matches`                                                 |
| `EXCLUDED_SEARCH_PATH_PREFIXES` | list separated by the OS path list separator (`:` on Linux/macOS, `;` on Windows) | `GOFUCK_EXCLUDED_SEARCH_PATH_PREFIXES='/snap:/mnt'` (Linux/macOS), `'C:\\Tools;C:\\Other'` (Windows) | `excluded_search_path_prefixes`                                     |

The `env` map can only be set in `settings.json`. Booleans accept `true` and `false`
(case-insensitive).

## Precedence

Settings are applied in increasing order of precedence:

1. built-in defaults,
2. `settings.json`,
3. environment variables,
4. command line options such as `-y`, `-d` and `-r`.
