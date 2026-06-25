package gocql

import "testing"

func TestStaticApplicationInfoUpdateStartupOptions(t *testing.T) {
	info := NewStaticApplicationInfo("selector2", "2026.06.25", "selector2-bedrock")
	opts := map[string]string{"CQL_VERSION": "3.0.0"}

	info.UpdateStartupOptions(opts)

	if got := opts["APPLICATION_NAME"]; got != "selector2" {
		t.Fatalf("APPLICATION_NAME = %q, want selector2", got)
	}
	if got := opts["APPLICATION_VERSION"]; got != "2026.06.25" {
		t.Fatalf("APPLICATION_VERSION = %q, want 2026.06.25", got)
	}
	if got := opts["CLIENT_ID"]; got != "selector2-bedrock" {
		t.Fatalf("CLIENT_ID = %q, want selector2-bedrock", got)
	}
	if got := opts["CQL_VERSION"]; got != "3.0.0" {
		t.Fatalf("CQL_VERSION = %q, want unchanged 3.0.0", got)
	}
}

func TestStaticApplicationInfoSkipsEmptyValues(t *testing.T) {
	info := NewStaticApplicationInfo("selector2", "", "")
	opts := map[string]string{}

	info.UpdateStartupOptions(opts)

	if _, ok := opts["APPLICATION_VERSION"]; ok {
		t.Fatal("APPLICATION_VERSION should not be set for empty version")
	}
	if _, ok := opts["CLIENT_ID"]; ok {
		t.Fatal("CLIENT_ID should not be set for empty client ID")
	}
	if got := opts["APPLICATION_NAME"]; got != "selector2" {
		t.Fatalf("APPLICATION_NAME = %q, want selector2", got)
	}
}
