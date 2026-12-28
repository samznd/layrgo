package workflow

import "strings"

// CIFile is the GitHub Actions workflow that runs "layrgo spec check" on every
// pull request. layrgo init and layrgo adopt write it.
const CIFile = ".github/workflows/layrgo.yml"

// CIWorkflow renders CIFile, running the Layrgo at ref ("v2.0.0", "latest").
func CIWorkflow(ref string) string {
	return strings.ReplaceAll(ciWorkflow, "@REF", "@"+ref)
}

const ciWorkflow = `# Written by layrgo. On a pull request it fails when the branch changes files
# that no piece of work completed on the branch was checked on, and on every
# run when a state.yaml is broken. Files under specs/ don't count; to let
# others change without tracked work, list globs under allow in layrgo.yaml.
# Dependabot's dependency updates skip it: a person reviews and merges them,
# and the project's other checks still run on them.
# See: layrgo spec check --help
name: layrgo

on:
  pull_request:
  push:
    branches: [main, master]

jobs:
  spec-check:
    if: github.event.pull_request.user.login != 'dependabot[bot]'
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          # The pull request's own commit, which its checks ran on, not GitHub's
          # merge of it with the base. The project's other checks test that one.
          ref: ${{ github.event.pull_request.head.sha }}
          fetch-depth: 0 # the branch's history, back to where it left the base
      - uses: actions/setup-go@v5
        with:
          go-version: stable
      - name: Work follows the workflow
        env:
          BASE_REF: ${{ github.base_ref }}
        run: |
          if [ -n "$BASE_REF" ]; then
            go run github.com/samznd/layrgo/v2/cmd/layrgo@REF spec check --base "origin/$BASE_REF"
          else
            go run github.com/samznd/layrgo/v2/cmd/layrgo@REF spec check
          fi
`
