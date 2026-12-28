package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUfwHint(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	on := write("on", "# comment\nENABLED=yes\nLOGLEVEL=low\n")
	off := write("off", "ENABLED=no\n")
	profile := write("toss", "[Toss]\n")
	missing := filepath.Join(dir, "missing")

	for _, c := range []struct {
		name          string
		port          int
		conf, profile string
		want          string // substring; "" means no hint
	}{
		{"no ufw", firstPort, missing, missing, ""},
		{"ufw off", firstPort, off, missing, ""},
		{"opened by installer", firstPort, on, profile, ""},
		{"not opened", firstPort, on, missing, "install.sh"},
		{"custom port", 9000, on, profile, "to any port 9000"},
	} {
		got := ufwHint(c.port, c.conf, c.profile)
		if (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}
