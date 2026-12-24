package mailaddr

import "testing"

func TestStrict(t *testing.T) {
	for from, want := range map[string]string{
		"anna@example.org": "anna@example.org", "Anna <Anna@Example.org>": "Anna@Example.org", "<a@example.org>": "a@example.org",
		"Anna (privat), B <a@example.org>": "a@example.org", "a@example.net <b@example.org>": "b@example.org",
		"x <anna@example.org>@evil.invalid": "", "Anna <x <anna@example.org>@evil.invalid>": "", "Anna <anna@example.org> <x@evil.invalid>": "",
		"Anna <anna@example.org> [contact]": "", "Anna <\"a b\"@example.org>": "", "Anna <a b@example.org>": "", "Anna <a@b@example.org>": "",
		"Anna <a,b@example.org>": "", "Anna <a(b)@example.org>": "", "Anna <a\u200b@example.org>": "", "Anna <a\x00@example.org>": "",
		"Anna <@example.org>": "", "Anna <anna@>": "", "Anna <>": "", "Anna": "", "": "", ">": "", "anna@example.org ": "",
	} {
		if got := Strict(from); got != want {
			t.Errorf("Strict(%q) = %q, want %q", from, got, want)
		}
	}
}
