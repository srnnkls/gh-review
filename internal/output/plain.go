package output

import (
	"fmt"
	"io"
	"strings"
)

type plainFormatter struct {
	w io.Writer
}

func (f *plainFormatter) Format(result Result) error {
	w := &errWriter{w: f.w}
	switch r := result.(type) {
	case CommentsResult:
		f.formatComments(w, r)
	case ViewResult:
		f.formatView(w, r)
	case AddResult:
		f.formatAdd(w, r)
	case EditResult:
		f.formatEdit(w, r)
	case DeleteResult:
		f.formatDelete(w, r)
	case SubmitResult:
		f.formatSubmit(w, r)
	case DiscardResult:
		f.formatDiscard(w, r)
	case ReplyResult:
		f.formatReply(w, r)
	case ResolveResult:
		f.formatResolve(w, r)
	case NoOpResult:
		f.formatNoOp(w, r)
	default:
		return fmt.Errorf("unknown result type: %T", result)
	}
	if w.err != nil {
		return fmt.Errorf("write plain output: %w", w.err)
	}
	return nil
}

func (f *plainFormatter) formatComments(w *errWriter, r CommentsResult) {
	for _, group := range r.Groups {
		if group.Author != "" {
			w.printf("@%s\n", group.Author)
		}
		for _, c := range group.Comments {
			parts := []string{c.State}
			if r.IncludeIDs {
				parts = append(parts, c.ID)
			}
			if c.Path != "" {
				loc := c.Path
				if c.Line > 0 {
					loc = fmt.Sprintf("%s:%d", c.Path, c.Line)
				}
				parts = append(parts, loc)
			}
			parts = append(parts, c.Body)
			if group.Author == "" && c.Author != "" {
				parts = append(parts, c.Author)
			}
			prefix := "\t"
			if group.Author == "" {
				prefix = ""
			}
			w.printf("%s%s\n", prefix, joinTSV(parts))
		}
	}
}

func joinTSV(parts []string) string {
	return strings.Join(parts, "\t")
}

func (f *plainFormatter) formatView(w *errWriter, r ViewResult) {
	for _, t := range r.Threads {
		status := "resolved"
		if !t.Resolved {
			status = "unresolved"
		}
		loc := t.Path
		if t.Line > 0 {
			loc = fmt.Sprintf("%s:%d", t.Path, t.Line)
		}
		if r.IncludeIDs {
			w.printf("%s\t%s\t%s\n", t.ID, status, loc)
		} else {
			w.printf("%s\t%s\n", status, loc)
		}
		for _, c := range t.Comments {
			body := strings.ReplaceAll(c.Body, "\n", " ")
			if r.IncludeIDs {
				w.printf("\t%s\t%s\t%s\n", c.ID, c.Author, body)
			} else {
				w.printf("\t%s\t%s\n", c.Author, body)
			}
		}
	}
}

func (f *plainFormatter) formatAdd(w *errWriter, r AddResult) {
	w.printf("added\t%s\t%d\n", r.Path, r.Line)
}

func (f *plainFormatter) formatEdit(w *errWriter, r EditResult) {
	w.printf("edited\t%s\n", r.CommentID)
}

func (f *plainFormatter) formatDelete(w *errWriter, r DeleteResult) {
	w.printf("deleted\t%s\n", r.CommentID)
}

func (f *plainFormatter) formatSubmit(w *errWriter, r SubmitResult) {
	w.printf("submitted\t%s\n", r.Verdict)
}

func (f *plainFormatter) formatDiscard(w *errWriter, r DiscardResult) {
	w.printf("discarded\t%s\n", r.ReviewID)
}

func (f *plainFormatter) formatReply(w *errWriter, r ReplyResult) {
	w.printf("replied\t%s\t%s\n", r.ThreadID, r.URL)
}

func (f *plainFormatter) formatResolve(w *errWriter, r ResolveResult) {
	status := "resolved"
	if !r.Resolved {
		status = "unresolved"
	}
	w.printf("%s\t%s\n", status, r.ThreadID)
}

func (f *plainFormatter) formatNoOp(w *errWriter, r NoOpResult) {
	w.printf("noop\t%s\n", r.Message)
}
