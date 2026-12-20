// Command notes adds and lists short notes.
//
//	notes add <text>   save a note
//	notes list         show the notes, newest first
//
// Notes are kept in notes.json, or in the file NOTES_FILE names.
package main

import (
	"fmt"
	"os"
	"strings"

	"notes"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "notes:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	path := os.Getenv("NOTES_FILE")
	if path == "" {
		path = "notes.json"
	}
	s, err := notes.Open(path)
	if err != nil {
		return err
	}
	if len(args) == 0 {
		return fmt.Errorf("usage: notes add <text> | notes list")
	}
	switch args[0] {
	case "add":
		n, err := s.Add(strings.Join(args[1:], " "))
		if err != nil {
			return err
		}
		fmt.Printf("added note %d\n", n.ID)
	case "list":
		for _, n := range s.List() {
			fmt.Printf("%d  %s  %s\n", n.ID, n.Created.Format("2006-01-02"), n.Text)
		}
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
	return nil
}
