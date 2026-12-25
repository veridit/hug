// Package textin reads free text a command takes from stdin ("-") or a file,
// as bytes, never re-parsed (m1t7je, k9xkvp): the one reader hug task answer,
// note and hug msg send share, so shell quoting never changes what is saved.
package textin

import (
	"io"
	"os"
)

// Problem is a refusal: what is wrong and a command that fixes it. Callers
// wrap it in their own usage error.
type Problem struct{ Problem, Fix string }

func (p *Problem) Error() string { return p.Problem + " (fix: " + p.Fix + ")" }

// Stdin is the text read from in, verbatim; empty is the caller's to refuse,
// as it words its own refusal. No stdin at all is a Problem with fix as the
// line to run instead.
func Stdin(in io.Reader, fix string) (string, error) {
	if in == nil {
		return "", &Problem{"- reads the text from stdin, and there is none", fix}
	}
	b, err := io.ReadAll(in)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// File is the text of the file at path, verbatim; a file that cannot be read
// is a Problem.
func File(path, fix string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", &Problem{"cannot read " + path + ": " + err.Error(), fix}
	}
	return string(b), nil
}
