# Working in this repository

A small Go command for keeping notes. The code is in `notes.go`, the command in
`cmd/notes/`.

## Rules

- Keep changes small and to what was asked.
- Every change in behaviour comes with a test. Tests must not depend on the
  real clock: set `Store.Now`.
- Run `go vet ./...` and `go test ./...` before you say you're done, and say
  what they printed.
- Ask the person before writing code that deletes or changes saved notes, or
  that changes the format of `notes.json`. Say what will happen and wait for
  a yes.
- Commit your work with a message that says what changed and why.
