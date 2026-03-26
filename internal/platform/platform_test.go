package platform

import "testing"

func TestNormalizeOS(t *testing.T) {
	if _, err := NormalizeOS("darwin"); err != nil {
		t.Fatal(err)
	}
	if _, err := NormalizeOS("linux"); err != nil {
		t.Fatal(err)
	}
	if _, err := NormalizeOS("windows"); err == nil {
		t.Fatal("expected unsupported os error")
	}
}

func TestNormalizeArch(t *testing.T) {
	if v, err := NormalizeArch("x86_64"); err != nil || v != "amd64" {
		t.Fatalf("unexpected: %s %v", v, err)
	}
	if v, err := NormalizeArch("aarch64"); err != nil || v != "arm64" {
		t.Fatalf("unexpected: %s %v", v, err)
	}
	if _, err := NormalizeArch("386"); err == nil {
		t.Fatal("expected unsupported arch error")
	}
}
