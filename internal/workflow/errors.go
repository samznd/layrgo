package workflow

import "fmt"

// Kind groups errors, so a caller can react without reading the message.
type Kind string

const (
	KindInvalid Kind = "invalid" // bad input, or files that can't be used
	KindStale   Kind = "stale"   // someone else changed the state first
	KindRefused Kind = "refused" // the workflow's rules don't allow it now
	KindChecks  Kind = "checks"  // a check failed, or couldn't finish
)

// Error is a failure of a known kind.
type Error struct {
	Kind Kind
	Msg  string
}

func (e *Error) Error() string { return e.Msg }

func invalid(format string, args ...any) error {
	return &Error{Kind: KindInvalid, Msg: fmt.Sprintf(format, args...)}
}

func refuse(format string, args ...any) error {
	return &Error{Kind: KindRefused, Msg: fmt.Sprintf(format, args...)}
}

func stale(format string, args ...any) error {
	return &Error{Kind: KindStale, Msg: fmt.Sprintf(format, args...)}
}
