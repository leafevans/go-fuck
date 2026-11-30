# Scripts

Most users only need `go-fuck --setup`. The files below are grouped by audience;
release helpers and tests are not part of normal installation. See the
[main README](../README.md#installation) for installation and updates.

## User-facing scripts

- [`fuck.bat`](<fuck.bat>) — cmd.exe correction wrapper.
- [`fuck.ps1`](<fuck.ps1>) — PowerShell correction wrapper for standalone use.
- [`update-go-fuck.sh`](<update-go-fuck.sh>) — Update go-fuck from a release on POSIX systems.
- [`update-go-fuck.ps1`](<update-go-fuck.ps1>) — Update Windows installations; includes support for updating WSL.

## Release maintenance

- [`update-manifests.ps1`](<update-manifests.ps1>) — Regenerate distribution manifests for a published release.
- [`push-aur.sh`](<push-aur.sh>) — Publish the reviewed Arch Linux package recipe to AUR.
- [`check-release-notes.sh`](<check-release-notes.sh>) — Validate that a release note contains a changelog entry.
- [`release-notes-output.sh`](<release-notes-output.sh>) — Validate the tagged release notes and pass their path to the release workflow.

## Checks and tests

- [`check-shell-integration.sh`](<check-shell-integration.sh>) — Verify alias generation and setup for supported Unix shells.
- [`check-bash-history.sh`](<check-bash-history.sh>) — Check Bash history handling.
- [`check-zsh-history.sh`](<check-zsh-history.sh>) — Check Zsh history handling.
- [`test-release-notes.sh`](<test-release-notes.sh>) — Exercise release-note validation.
- [`test-update-go-fuck.ps1`](<test-update-go-fuck.ps1>) — Exercise the PowerShell updater.
- [`updater_test.go`](<updater_test.go>) — Test the updater scripts and their error handling.
- [`wsl_installer_test.go`](<wsl_installer_test.go>) — Test the WSL fallback installer.
- [`module_path_test.go`](<module_path_test.go>) — Check that project references use the correct Go module path.

See the [packaging guide](../packaging/README.md) for the release workflow and
the [contribution guide](../CONTRIBUTING.md#testing) for test commands.
