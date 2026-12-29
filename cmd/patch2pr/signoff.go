package main

import (
	"errors"
	"net/mail"
	"regexp"
	"strings"
)

func (opts *Options) setSignoff(value string) error {
	invalid := errors.New("expected a signoff identity in the form 'Name <email@example.com>'")
	name, email, _ := strings.Cut(strings.TrimSpace(value), "<")
	name = strings.TrimSpace(name)
	email, ok := strings.CutSuffix(email, ">")
	if !ok || name == "" || strings.ContainsAny(value, "\r\n") || strings.Contains(name, ">") {
		return invalid
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return invalid
	}
	opts.Signoff = name + " <" + email + ">"
	return nil
}

var trailerLine = regexp.MustCompile("^[A-Za-z0-9-]+:")

func appendSignoff(body, identity string) string {
	trailer := "Signed-off-by: " + identity
	body = strings.TrimRight(body, " \t\r\n")
	if body == "" {
		return trailer + "\n"
	}

	// Keep the last paragraph together if it already contains trailers.
	lines := strings.Split(body, "\n")
	var signed, hasTrailers bool
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimRight(lines[i], " \t\r")
		if line == "" {
			break
		}
		if line[0] == ' ' || line[0] == '\t' {
			// A trailer value can continue on an indented line.
			continue
		}
		if !trailerLine.MatchString(line) {
			return body + "\n\n" + trailer + "\n"
		}
		hasTrailers = true
		if line == trailer {
			signed = true
		}
	}
	if signed {
		return body + "\n"
	}
	if !hasTrailers {
		return body + "\n\n" + trailer + "\n"
	}
	return body + "\n" + trailer + "\n"
}
