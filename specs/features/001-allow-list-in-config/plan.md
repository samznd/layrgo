# Plan: Keep the pull-request allow-list in layrgo.yaml

## Design

`layrgo.yaml` gains one top-level key, written after `checks`:

```yaml
# Files a branch may change without tracked work ("layrgo spec check --base").
allow:
  - "docs/**"
  - "website/**"
```

- **Parsing and validation** (`internal/project/config.go`): `Config` gets
  `Allow []string`. `LoadConfig` refuses an entry that is empty, absolute
  (starts with `/`), has a `..` segment, or starts with `:`, which git would
  read as pathspec magic and could turn the exclusion into something else.
  The error names the entry. The format version stays 1: the key is optional
  and nothing else changes.
- **Writing** (`Marshal`, both the generated and the adopted form): the list
  is written when it isn't empty, so `layrgo update workflow`, which rewrites
  the file, keeps it. `init` and `adopt` write no list.
- **Using it** (`internal/workflow/branch.go`): `CheckBranch` excludes the
  config's globs and the `--allow` flags together. The globs keep git's
  `glob` pathspec meaning, as `--allow` has today: `*` doesn't cross `/`,
  `**` does, and patterns start at the repository root, so `*.md` means
  Markdown files at the root and `**/*.md` means all of them. The docs say so.
  `--allow` without `--base` stays an error; an `allow` key without `--base`
  is simply unused.
- **The generated CI file** (`internal/workflow/ci.go`): its comment points
  to `allow` in `layrgo.yaml` instead of `--allow`.

Not in this work: an `--allow` flag on `layrgo adopt`, and a default list.

## Units

### U1: Read, check and write the allow key

- Criteria: AC-3, AC-4

`Config.Allow`, validation in `LoadConfig`, and both `Marshal` forms.
Tests in `internal/project`: each kind of bad entry fails with its name in
the message; a file with a list round-trips through `ParseConfig` and
`Marshal`, generated and adopted; a file without one writes no `allow`.
A test in `internal/upgrade` that `layrgo update workflow` keeps the list.

### U2: spec check --base uses the key

- Criteria: AC-1, AC-2
- Depends on: U1

`CheckBranch` takes the config's globs plus the flags. Tests in
`internal/workflow/branch_test.go`: a branch changing only files matched by
`allow` in `layrgo.yaml` passes with no tracked work; a file matched by
neither still fails; a flag and the key together both apply; `*.md` matches
a root file but not `docs/x.md`.

### U3: Docs and the CI comment

- Criteria: AC-5
- Depends on: U2

The comment in `ci.go` and its test; `website/developers/layrgo-yaml.md` (the
key, with the glob rules), `small-changes.md` and `recipes.md` (use the key
rather than editing `layrgo.yml`), and the Unreleased notes in
`CHANGELOG.md`, folded into the CI-check entry. The site build must pass.

## Risks

- **api-contract:** a new key in a file other tools read. An older Layrgo
  ignores unknown keys, so a CI job pinned to a Layrgo without this change
  would count files the list allows and fail the pull request. The changelog
  says the key needs this version. Nothing that works today changes.
- **A list that allows everything** (`**`) turns the check off. That's the
  repository's choice and shows up in review of `layrgo.yaml`; the docs say
  so rather than the code refusing it.
