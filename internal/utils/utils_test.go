package utils

import "testing"

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Hello World":    "hello-world",
		" trim  me  ":    "trim-me",
		"Über Café!":     "ber-caf",
		"My_Site.com":    "my-site-com",
		"...":            "card", // empty fallback
		"UPPER-case 123": "upper-case-123",
	}
	for in, want := range cases {
		if got := Slugify(in); got != want {
			t.Errorf("Slugify(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestReservedAlias(t *testing.T) {
	if !IsReservedAlias("admin") || !IsReservedAlias("ADMIN") {
		t.Fatal("admin must be reserved (case-insensitive)")
	}
	if IsReservedAlias("my-brand") {
		t.Fatal("my-brand must not be reserved")
	}
}

func TestRandomString(t *testing.T) {
	a, b := RandomString(16), RandomString(16)
	if len(a) != 32 || len(b) != 32 {
		t.Fatalf("RandomString(16) should yield 32 hex chars, got %d/%d", len(a), len(b))
	}
	if a == b {
		t.Fatal("two random strings should differ")
	}
}

func TestRandomDigits(t *testing.T) {
	d := RandomDigits(6)
	if len(d) != 6 {
		t.Fatalf("length %d", len(d))
	}
	for _, r := range d {
		if r < '0' || r > '9' {
			t.Fatal("non-digit in RandomDigits output")
		}
	}
}

func TestTruncate(t *testing.T) {
	if got := Truncate("hello world", 8); got != "hello w…" {
		t.Fatalf("truncate = %q", got)
	}
	if got := Truncate("short", 10); got != "short" {
		t.Fatalf("short string should be unchanged, got %q", got)
	}
}
