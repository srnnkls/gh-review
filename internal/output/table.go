package output

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
	"github.com/mattn/go-isatty"
)

var (
	headerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("12"))

	evenRowStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("252"))

	oddRowStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("245"))

	successStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("10"))

	dimStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("240"))

	authorStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("14"))
)

type tableFormatter struct {
	w     io.Writer
	isTTY bool
}

func newTableFormatter(w io.Writer) *tableFormatter {
	isTTY := os.Getenv("FORCE_COLOR") != ""
	if !isTTY {
		if f, ok := w.(*os.File); ok {
			isTTY = isatty.IsTerminal(f.Fd()) || isatty.IsCygwinTerminal(f.Fd())
		}
	}
	return &tableFormatter{w: w, isTTY: isTTY}
}

func (f *tableFormatter) Format(result Result) error {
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
		return fmt.Errorf("write table output: %w", w.err)
	}
	return nil
}

func (f *tableFormatter) formatComments(w *errWriter, r CommentsResult) {
	for i, group := range r.Groups {
		if i > 0 {
			w.println()
		}

		// Show author header only if author is set (not flat mode)
		if group.Author != "" {
			authorHeader := fmt.Sprintf("@%s (%d comments)", group.Author, len(group.Comments))
			if f.isTTY {
				authorHeader = authorStyle.Render(authorHeader)
			}
			w.println(authorHeader)
		}

		rows := make([][]string, len(group.Comments))
		for j, c := range group.Comments {
			bodyPreview := c.Body
			if len(bodyPreview) > 40 {
				bodyPreview = bodyPreview[:40] + "..."
			}
			bodyPreview = strings.ReplaceAll(bodyPreview, "\n", " ")

			location := "(global)"
			if c.Path != "" {
				pathShort := c.Path
				if len(pathShort) > 20 {
					pathShort = "..." + pathShort[len(pathShort)-17:]
				}
				if c.Line > 0 {
					location = fmt.Sprintf("%s:%d", pathShort, c.Line)
				} else {
					location = pathShort
				}
			}

			row := []string{c.State, location, bodyPreview}
			if r.IncludeIDs {
				row = append([]string{c.ID}, row...)
			}
			// In flat mode, include author per row
			if group.Author == "" && c.Author != "" {
				row = append(row, c.Author)
			}
			rows[j] = row
		}

		headers := []string{"State", "Location", "Body"}
		if r.IncludeIDs {
			headers = append([]string{"ID"}, headers...)
		}
		if group.Author == "" {
			headers = append(headers, "Author")
		}

		t := table.New().
			Border(lipgloss.NormalBorder()).
			BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Color("238"))).
			Headers(headers...).
			Rows(rows...).
			StyleFunc(func(row, _ int) lipgloss.Style {
				if row == table.HeaderRow {
					return headerStyle
				}
				if row%2 == 0 {
					return evenRowStyle
				}
				return oddRowStyle
			})

		w.println(t)
	}
}

func (f *tableFormatter) formatView(w *errWriter, r ViewResult) {
	for i, thread := range r.Threads {
		if i > 0 {
			w.println()
		}

		// Thread header
		status := "resolved"
		if !thread.Resolved {
			status = "unresolved"
		}

		location := thread.Path
		if thread.Line > 0 {
			location = fmt.Sprintf("%s:%d", thread.Path, thread.Line)
		}

		header := fmt.Sprintf("[%s] %s", status, location)
		if r.IncludeIDs {
			header = fmt.Sprintf("[%s] %s (%s)", status, location, thread.ID)
		}
		if f.isTTY {
			if thread.Resolved {
				header = dimStyle.Render(header)
			} else {
				header = authorStyle.Render(header)
			}
		}
		w.println(header)

		// Comments
		for _, c := range thread.Comments {
			prefix := "  "
			line := fmt.Sprintf("%s@%s: %s", prefix, c.Author, truncateBody(c.Body, 60))
			if r.IncludeIDs {
				line = fmt.Sprintf("%s[%s] @%s: %s", prefix, c.ID, c.Author, truncateBody(c.Body, 50))
			}
			w.println(line)
		}
	}
}

func truncateBody(s string, maxLen int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) > maxLen {
		return s[:maxLen] + "..."
	}
	return s
}

func (f *tableFormatter) formatAdd(w *errWriter, r AddResult) {
	msg := fmt.Sprintf("✓ Added comment at %s:%d", r.Path, r.Line)
	if f.isTTY {
		msg = successStyle.Render(msg)
	}
	w.println(msg)
}

func (f *tableFormatter) formatEdit(w *errWriter, r EditResult) {
	msg := "✓ Updated comment " + r.CommentID
	if f.isTTY {
		msg = successStyle.Render(msg)
	}
	w.println(msg)
}

func (f *tableFormatter) formatDelete(w *errWriter, r DeleteResult) {
	msg := "✓ Deleted comment " + r.CommentID
	if f.isTTY {
		msg = successStyle.Render(msg)
	}
	w.println(msg)
}

func (f *tableFormatter) formatSubmit(w *errWriter, r SubmitResult) {
	msg := fmt.Sprintf("✓ Submitted review (%s)", r.Verdict)
	if f.isTTY {
		msg = successStyle.Render(msg)
	}
	w.println(msg)
}

func (f *tableFormatter) formatDiscard(w *errWriter, r DiscardResult) {
	msg := "✓ Discarded pending review " + r.ReviewID
	if f.isTTY {
		msg = successStyle.Render(msg)
	}
	w.println(msg)
}

func (f *tableFormatter) formatReply(w *errWriter, r ReplyResult) {
	msg := "✓ Replied to thread " + r.ThreadID
	if f.isTTY {
		msg = successStyle.Render(msg)
	}
	w.println(msg)
	if r.URL != "" {
		url := r.URL
		if f.isTTY {
			url = dimStyle.Render(url)
		}
		w.println(url)
	}
}

func (f *tableFormatter) formatResolve(w *errWriter, r ResolveResult) {
	verb := "Resolved"
	if !r.Resolved {
		verb = "Unresolved"
	}
	msg := fmt.Sprintf("✓ %s thread %s", verb, r.ThreadID)
	if f.isTTY {
		msg = successStyle.Render(msg)
	}
	w.println(msg)
}

func (f *tableFormatter) formatNoOp(w *errWriter, r NoOpResult) {
	msg := r.Message
	if f.isTTY {
		msg = dimStyle.Render(msg)
	}
	w.println(msg)
}
