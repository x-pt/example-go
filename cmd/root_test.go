package cmd

import "testing"

func TestRootCommandMetadata(t *testing.T) {
	if rootCmd.Name() != "example-go" {
		t.Fatalf("expected command name %q, got %q", "example-go", rootCmd.Name())
	}
	if rootCmd.Version != "0.0.1" {
		t.Fatalf("expected version %q, got %q", "0.0.1", rootCmd.Version)
	}
	if rootCmd.PersistentFlags().Lookup("config") == nil {
		t.Fatal("expected --config persistent flag to be registered")
	}
}
