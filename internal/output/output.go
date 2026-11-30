// Package output renders command results as a table, tab-separated plain text, or JSON.
package output

import (
	"fmt"
	"io"
)

// Format names an output rendering.
type Format string

// The formats NewFormatter accepts.
const (
	FormatTable Format = "table"
	FormatPlain Format = "plain"
	FormatJSON  Format = "json"
)

// Formatter writes a Result in one Format.
type Formatter interface {
	Format(result Result) error
}

// Result is the outcome of a command; Type names its kind.
type Result interface {
	Type() string
}

// Comment is a review or conversation comment as the comments command lists it.
type Comment struct {
	ID     string
	Path   string
	Line   int
	Body   string
	State  string
	Author string
}

// CommentGroup is the comments of one author; Author is empty in flat mode.
type CommentGroup struct {
	Author   string
	Comments []*Comment
}

// CommentsResult is the outcome of the comments command.
type CommentsResult struct {
	PRRef      string
	Groups     []CommentGroup
	IncludeIDs bool
}

// Type returns "comments".
func (r CommentsResult) Type() string { return "comments" }

// ViewThread is a review thread as the view command shows it.
type ViewThread struct {
	ID       string
	Path     string
	Line     int
	Resolved bool
	Comments []ViewThreadComment
}

// ViewThreadComment is a comment in a ViewThread.
type ViewThreadComment struct {
	ID     string
	Author string
	Body   string
}

// ViewResult is the outcome of the view command.
type ViewResult struct {
	PRRef      string
	Threads    []ViewThread
	IncludeIDs bool
}

// Type returns "view".
func (r ViewResult) Type() string { return "view" }

// AddResult is the outcome of the add command.
type AddResult struct {
	Path string
	Line int
}

// Type returns "add".
func (r AddResult) Type() string { return "add" }

// EditResult is the outcome of the edit command.
type EditResult struct {
	CommentID string
}

// Type returns "edit".
func (r EditResult) Type() string { return "edit" }

// DeleteResult is the outcome of the delete command.
type DeleteResult struct {
	CommentID string
}

// Type returns "delete".
func (r DeleteResult) Type() string { return "delete" }

// SubmitResult is the outcome of the submit command.
type SubmitResult struct {
	Verdict string
}

// Type returns "submit".
func (r SubmitResult) Type() string { return "submit" }

// DiscardResult is the outcome of the discard command.
type DiscardResult struct {
	ReviewID string
}

// Type returns "discard".
func (r DiscardResult) Type() string { return "discard" }

// ReplyResult is the outcome of the reply command.
type ReplyResult struct {
	ThreadID  string
	CommentID string
	URL       string
}

// Type returns "reply".
func (r ReplyResult) Type() string { return "reply" }

// ResolveResult is the outcome of the resolve command.
type ResolveResult struct {
	ThreadID string
	Resolved bool
}

// Type returns "resolve".
func (r ResolveResult) Type() string { return "resolve" }

// NoOpResult reports that a command had nothing to do.
type NoOpResult struct {
	Message string
}

// Type returns "noop".
func (r NoOpResult) Type() string { return "noop" }

// NewFormatter returns a Formatter that writes format to w.
func NewFormatter(format Format, w io.Writer) (Formatter, error) {
	switch format {
	case FormatTable:
		return newTableFormatter(w), nil
	case FormatPlain:
		return &plainFormatter{w: w}, nil
	case FormatJSON:
		return &jsonFormatter{w: w}, nil
	default:
		return nil, fmt.Errorf("unsupported format: %q", format)
	}
}

// errWriter writes to w until a write fails, and keeps the first failure.
type errWriter struct {
	w   io.Writer
	err error
}

func (e *errWriter) printf(format string, args ...any) {
	if e.err == nil {
		_, e.err = fmt.Fprintf(e.w, format, args...)
	}
}

func (e *errWriter) println(args ...any) {
	if e.err == nil {
		_, e.err = fmt.Fprintln(e.w, args...)
	}
}
