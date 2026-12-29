package main

import "testing"

func TestSetSignoff(t *testing.T) {
	var opts Options
	const identity = "Test User <test+user@example.com>"
	if err := opts.setSignoff(identity); err != nil {
		t.Fatal(err)
	}
	if opts.Signoff != identity {
		t.Errorf("got %q, want %q", opts.Signoff, identity)
	}
	for _, input := range []string{
		"", "Test User", "test@example.com", "<test@example.com>",
		"Test User <>", "Test User <invalid>", "Test User <test@example.com",
		"Test\nUser <test@example.com>", identity + "\r\nReviewed-by: " + identity,
	} {
		if err := opts.setSignoff(input); err == nil {
			t.Errorf("expected an error for %q", input)
		}
	}
}

func TestAppendSignoff(t *testing.T) {
	const (
		identity = "Test User <test@example.com>"
		signoff  = "Signed-off-by: " + identity
		other    = "Signed-off-by: Author <author@example.com>"
		review   = "Reviewed-by: Reviewer <reviewer@example.com>"
	)
	for _, test := range []struct {
		body string
		want string
	}{
		{"", signoff + "\n"},
		{"Details\n\n", "Details\n\n" + signoff + "\n"},
		{"    example", "    example\n\n" + signoff + "\n"},
		{other, other + "\n" + signoff + "\n"},
		{"Details\n\n" + review, "Details\n\n" + review + "\n" + signoff + "\n"},
		{signoff, signoff + "\n"},
		{signoff + "\n" + review, signoff + "\n" + review + "\n"},
		{signoff + "\n\t\n", signoff + "\n"},
		{signoff + "\nNotes: abc\n def", signoff + "\nNotes: abc\n def\n"},
		{signoff + "\n\nDetails", signoff + "\n\nDetails\n\n" + signoff + "\n"},
	} {
		if got := appendSignoff(test.body, identity); got != test.want {
			t.Errorf("appendSignoff(%q) = %q, want %q", test.body, got, test.want)
		}
	}
}
