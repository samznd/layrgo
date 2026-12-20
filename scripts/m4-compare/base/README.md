# notes

Keeps short notes in a JSON file.

```bash
go run ./cmd/notes add "buy milk"
go run ./cmd/notes list
```

Notes go in `notes.json`, or in the file `NOTES_FILE` names. Run the tests
with `go test ./...`.
