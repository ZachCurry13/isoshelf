package catalog

import (
	"errors"
	"fmt"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

// Problem is one mistake in a catalog file.
type Problem struct {
	Line  int    // line in the file, or 0 when unknown
	Entry string // entry id, if it has a valid one
	Index int    // 1-based entry position, or 0 for catalog-wide problems
	Field string // for example "source.channel"
	Msg   string
}

func (p Problem) String() string {
	var b strings.Builder
	if p.Line > 0 {
		fmt.Fprintf(&b, "line %d: ", p.Line)
	}
	if p.Entry != "" || p.Index > 0 {
		fmt.Fprintf(&b, "entry %s: ", entryLabel(p.Entry, p.Index))
	}
	if p.Field != "" {
		b.WriteString(p.Field + ": ")
	}
	b.WriteString(p.Msg)
	return b.String()
}

// Error lists everything wrong with a catalog file, so it can be fixed in one
// pass.
type Error struct {
	File     string
	Problems []Problem
}

func (e *Error) Error() string {
	if len(e.Problems) == 1 {
		return fmt.Sprintf("catalog %s: %s", e.File, e.Problems[0])
	}
	var b strings.Builder
	fmt.Fprintf(&b, "catalog %s: %d problems:", e.File, len(e.Problems))
	for _, p := range e.Problems {
		b.WriteString("\n  " + p.String())
	}
	return b.String()
}

func entryLabel(id string, index int) string {
	if id != "" {
		return fmt.Sprintf("%q", id)
	}
	return fmt.Sprintf("#%d", index)
}

// decodeError turns a TOML decoding error into an *Error with line numbers.
func decodeError(file string, err error) error {
	out := &Error{File: file}
	var strict *toml.StrictMissingError
	var decode *toml.DecodeError
	switch {
	case errors.As(err, &strict):
		for i := range strict.Errors {
			line, _ := strict.Errors[i].Position()
			key := strings.Join(strict.Errors[i].Key(), ".")
			out.Problems = append(out.Problems, Problem{Line: line, Msg: fmt.Sprintf("unknown key %q", key)})
		}
	case errors.As(err, &decode):
		line, _ := decode.Position()
		out.Problems = append(out.Problems, Problem{Line: line, Msg: strings.TrimPrefix(decode.Error(), "toml: ")})
	default:
		out.Problems = append(out.Problems, Problem{Msg: strings.TrimPrefix(err.Error(), "toml: ")})
	}
	return out
}
