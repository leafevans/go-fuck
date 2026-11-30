# Built-in rules

The built-in rules are compiled into the binary, and declarative JSON rules can be loaded from the
configuration directory (see [Creating custom rules](../README.md#creating-custom-rules)). Each rule decides
whether it applies to a failed command and returns one or more corrected commands. There are 258
built-in rules: 169 ported from the reference implementation plus 89 go-fuck specific rules for
failures that thefuck does not handle, including the GitHub, GitLab, DigitalOcean and fly.io CLIs,
kubectl/kind/kustomize, pdm, uv, cargo, Helm, pnpm, the npm, pnpm, yarn and uv lock file checks,
the Go toolchain and go.sum, Node.js, bun, Deno, Docker Compose, just, Poetry, make, the go-task
runner, minikube, Bundler, Chocolatey, the .NET CLI, rustup toolchains, the Dart and Flutter
command-line tools, the uv and Cargo project setup corrections, the PowerShell file operation and
cmd.exe corrections, git switch and safe.directory corrections and divergent, clobbered or blocked
git operations. For example, `git_branch_create_flag` switches between `git switch -c` and
`git checkout -b` when Git rejects the other command's branch-creation flag.

`gcloud_cli` and `bazel_missing_target` use explicit suggestions from the tools’ diagnostics.
`doctl_unknown_command` and `flyctl_unknown_command` follow the Cobra suggestion format those CLIs
print. `pdm_unknown_command` corrects only pdm subcommands, never project script names, and keeps
ANSI colored diagnostics parseable. `mise_missing_version` is opt-in: it suggests installing only
the exact tool versions named in the shim error, without changing project configuration or trust
settings.

The list below is generated from the compiled rules:

<!-- RULES_LIST_START -->
- `adb_unknown_command`
- `ag_literal`
- `apt_get`
- `apt_get_search`
- `apt_invalid_operation`
- `apt_list_upgradable`
- `apt_upgrade`
- `aws_cli`
- `az_cli`
- `bazel_missing_target`
- `brew_cask_dependency`
- `brew_install`
- `brew_link`
- `brew_reinstall`
- `brew_uninstall`
- `brew_unknown_command`
- `brew_update_formula`
- `bun_script_not_found`
- `bundle_unknown_command`
- `cargo`
- `cargo_missing_bench_target`
- `cargo_missing_bin`
- `cargo_missing_example_target`
- `cargo_missing_manifest`
- `cargo_missing_test_target`
- `cargo_no_command`
- `cargo_unknown_argument`
- `cargo_unknown_command`
- `cat_dir`
- `cd_correction`
- `cd_cs`
- `cd_mkdir`
- `cd_parent`
- `chmod_x`
- `choco_install`
- `choco_unknown_command`
- `cmd_cd_mkdir`
- `cmd_missing_directory`
- `cmd_missing_file`
- `cmd_mkdir_existing`
- `cmd_pushd_mkdir`
- `cmd_rmdir_nonempty`
- `composer_not_command`
- `conda_mistype`
- `cp_create_destination`
- `cp_omitting_directory`
- `cpp11`
- `dart_unknown_command`
- `deno_task_not_found`
- `dirty_untar`
- `dirty_unzip`
- `django_south_ghost`
- `django_south_merge`
- `dnf_no_such_command`
- `docker_compose_unknown_service`
- `docker_image_being_used_by_container`
- `docker_login`
- `docker_not_command`
- `doctl_unknown_command`
- `dotnet_unknown_argument`
- `dotnet_unknown_command`
- `dry`
- `fab_command_not_found`
- `fix_alt_space`
- `fix_file`
- `flutter_unknown_command`
- `flyctl_unknown_command`
- `gcloud_cli`
- `gem_unknown_command`
- `gh_unknown_command`
- `gh_unknown_flag`
- `git_add`
- `git_add_force`
- `git_amend_initial_commit`
- `git_bisect_usage`
- `git_branch_0flag`
- `git_branch_create_flag`
- `git_branch_delete`
- `git_branch_delete_checked_out`
- `git_branch_exists`
- `git_branch_list`
- `git_branch_missing`
- `git_checkout`
- `git_checkout_unstaged`
- `git_clone_git_clone`
- `git_clone_missing`
- `git_commit_add`
- `git_commit_amend`
- `git_commit_reset`
- `git_diff_no_index`
- `git_diff_staged`
- `git_dubious_ownership`
- `git_fetch_clobber_tag`
- `git_fix_stash`
- `git_flag_after_filename`
- `git_help_aliased`
- `git_hook_bypass`
- `git_lfs_mistype`
- `git_main_master`
- `git_merge`
- `git_merge_unrelated`
- `git_merge_unstaged`
- `git_not_command`
- `git_pull`
- `git_pull_clone`
- `git_pull_divergent`
- `git_pull_uncommitted_changes`
- `git_push`
- `git_push_different_branch_names`
- `git_push_force`
- `git_push_pull`
- `git_push_without_commits`
- `git_rebase_merge_dir`
- `git_rebase_no_changes`
- `git_rebase_unstaged`
- `git_remote_already_exists`
- `git_remote_delete`
- `git_remote_seturl_add`
- `git_rm_local_modifications`
- `git_rm_recursive`
- `git_rm_staged`
- `git_stash`
- `git_stash_pop`
- `git_submodule_missing`
- `git_switch_existing_branch`
- `git_switch_unknown_branch`
- `git_tag_force`
- `git_tag_missing`
- `git_two_dashes`
- `git_unknown_option`
- `git_unknown_remote`
- `git_worktree_branch_used`
- `git_worktree_remove_missing`
- `glab_unknown_command`
- `go_install_version`
- `go_missing_file`
- `go_missing_module`
- `go_missing_package`
- `go_missing_sum`
- `go_mod_init`
- `go_run`
- `go_unknown_command`
- `go_unknown_flag`
- `gradle_no_task`
- `gradle_wrapper`
- `grep_arguments_order`
- `grep_recursive`
- `grunt_task_not_found`
- `gulp_not_task`
- `has_exists_script`
- `helm_unknown_command`
- `heroku_multiple_apps`
- `heroku_not_command`
- `history`
- `hostscli`
- `ifconfig_device_not_found`
- `java`
- `javac`
- `just_unknown_recipe`
- `kind_unknown_command`
- `kubectl_unknown_command`
- `kustomize_unknown_command`
- `lein_not_task`
- `ln_no_hard_link`
- `ln_s_order`
- `long_form_help`
- `ls_all`
- `ls_lah`
- `make_unknown_target`
- `man`
- `man_no_space`
- `mercurial`
- `minikube_unknown_command`
- `mise_missing_version`
- `missing_space_before_subcommand`
- `mkdir_p`
- `mvn_no_command`
- `mvn_unknown_lifecycle_phase`
- `nixos_cmd_not_found`
- `no_command`
- `no_such_file`
- `node_missing_module`
- `node_script_not_found`
- `npm_ci_lock_mismatch`
- `npm_ci_missing_lockfile`
- `npm_missing_script`
- `npm_peer_dependency_conflict`
- `npm_run_script`
- `npm_wrong_command`
- `omnienv_no_such_command`
- `open`
- `pacman`
- `pacman_invalid_option`
- `pacman_not_found`
- `path_from_history`
- `pdm_unknown_command`
- `php_s`
- `pip_install`
- `pip_unknown_command`
- `pnpm_command_not_found`
- `pnpm_frozen_lockfile`
- `poetry_unknown_command`
- `port_already_in_use`
- `powershell_cat_directory`
- `powershell_cd_unquoted_path`
- `powershell_missing_directory`
- `powershell_missing_file`
- `powershell_mkdir_existing`
- `powershell_remove_recurse`
- `powershell_set_location`
- `powershell_unix_flags`
- `prove_recursively`
- `python_command`
- `python_execute`
- `python_module_error`
- `quotation_marks`
- `rails_migrations_pending`
- `react_native_command_unrecognized`
- `remove_shell_prompt_literal`
- `remove_trailing_cedilla`
- `rm_dir`
- `rm_root`
- `rustup_toolchain_missing`
- `rustup_unknown_subcommand`
- `scm_correction`
- `sed_unterminated_s`
- `sl_ls`
- `ssh_known_hosts`
- `sudo`
- `sudo_command_from_user_path`
- `switch_lang`
- `systemctl`
- `task_unknown_task`
- `terraform_init`
- `terraform_no_command`
- `test.py`
- `tmux`
- `touch`
- `tsuru_login`
- `tsuru_not_command`
- `unknown_command`
- `unsudo`
- `uv_locked_lockfile`
- `uv_missing_project`
- `uv_pip_no_venv`
- `uv_script_not_found`
- `uv_unknown_argument`
- `uv_unknown_subcommand`
- `vagrant_up`
- `whois`
- `workon_doesnt_exists`
- `wrong_hyphen_before_subcommand`
- `yarn_alias`
- `yarn_command_not_found`
- `yarn_command_replaced`
- `yarn_frozen_lockfile`
- `yarn_help`
- `yum_invalid_operation`
<!-- RULES_LIST_END -->

Regenerate it after adding or renaming a rule:

```bash
go run ./tools/gen-rule-list   # or: task rules-list
task rules-list-check          # fail when the rule reference is out of date
```

The same names can be used in the `rules`, `exclude_rules` and `priority` settings.
