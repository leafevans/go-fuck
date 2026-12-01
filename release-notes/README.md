# Release notes

The Markdown files here provide release notes to the release workflow, one per tag. The
in-repository archive covers every published release from `v0.1.0` onward; files for
releases before `v2.31.18` were imported verbatim from the published GitHub releases, so
some of them still contain the auto-generated commit lists produced by the release tooling
at the time.

`v2.31.18` is the first hand-written entry. It has a tag but no GitHub Release of its own.

[GitHub Releases](https://github.com/leafevans/go-fuck/releases) remains the authoritative
published view, including the release assets and checksums. If a tag has no notes file
here, consult the [tags](https://github.com/leafevans/go-fuck/tags) and commit history.

For new releases, add `release-notes/vX.Y.Z.md` and bump `internal/consts.Version` to the
same version in the same commit before pushing the tag. See
[Release and versioning](../CONTRIBUTING.md#release-and-versioning).
