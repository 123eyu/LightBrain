package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBrainCreatesEmptyUserPromptAndStripsComments(t *testing.T) {
	t.Setenv("LIVEAGENT_HOME", t.TempDir())

	if got := BrainInstructions(); got != "" {
		t.Fatalf("a fresh user brain should be empty, got %q", got)
	}
	data, err := os.ReadFile(filepath.Join(os.Getenv("LIVEAGENT_HOME"), "brain.md"))
	if err != nil || len(data) != 0 {
		t.Fatalf("user brain should be an empty placeholder: %v\n%s", err, data)
	}
	if got := SystemInstructions(); !strings.Contains(got, "You are Light AI") {
		t.Fatalf("a fresh system prompt should contain the English K-brain prompt, got %q", got)
	}

	if err := os.WriteFile(filepath.Join(os.Getenv("LIVEAGENT_HOME"), "brain.md"),
		[]byte("# hi\n\n- Always pnpm.\n- Ask before force-push.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := BrainInstructions()
	if !strings.Contains(got, "- Always pnpm.") || strings.Contains(got, "# hi") {
		t.Fatalf("instructions should carry user lines only:\n%s", got)
	}
	if strings.Contains(got, "me.md") {
		t.Fatal("brain instructions must not mention the removed me.md file")
	}
}

func TestProjectPromptFilesLoadAncestorInstructions(t *testing.T) {
	// The walk climbs to the filesystem root, so a developer machine with an AGENTS.md
	// above the temp directory would leak a third file in. Point HOME at a scratch tree
	// and keep HOME itself free of prompt files.
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", os.Getenv("HOME"))
	root := t.TempDir()
	child := filepath.Join(root, "packages", "app")
	if err := os.MkdirAll(child, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, ".lightai"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "AGENTS.md"), []byte("# root\n- Root rule\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".lightai", "brain.md"), []byte("- Root brain rule\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(child, "AGENTS.md"), []byte("- App rule\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	files := ProjectPromptFiles(child)
	if len(files) != 3 {
		t.Fatalf("files = %+v, want root and child project prompt files", files)
	}
	if files[0].Text != "- Root rule" || files[1].Text != "- Root brain rule" || files[2].Text != "- App rule" {
		t.Fatalf("files = %+v, want root-to-child order", files)
	}
}

func TestSystemPromptCanBeCustomized(t *testing.T) {
	t.Setenv("LIVEAGENT_HOME", t.TempDir())
	if got := SystemInstructions(); !strings.Contains(got, "You are Light AI") {
		t.Fatalf("system seed should contain the default prompt, got %q", got)
	}
	if err := os.WriteFile(SystemPath(), []byte("You are a custom K-brain system agent.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := SystemInstructions(); got != "You are a custom K-brain system agent." {
		t.Fatalf("custom system prompt = %q", got)
	}
}

func TestSystemInstructionsRewritesLegacyIdentity(t *testing.T) {
	t.Setenv("LIVEAGENT_HOME", t.TempDir())
	legacy := "You are K-brain (氪脑), an interactive CLI tool that helps users with software engineering tasks. Your main goal is to complete the user's request, denoted within the <user_query> tag.\n\n- Keep my own rule.\n"
	if err := os.WriteFile(SystemPath(), []byte(legacy), 0o600); err != nil {
		t.Fatal(err)
	}

	got := SystemInstructions()
	if strings.Contains(got, "K-brain") || strings.Contains(got, "氪脑") {
		t.Fatalf("legacy identity survived the upgrade: %q", got)
	}
	if !strings.Contains(got, "You are Light AI") || !strings.Contains(got, "answer that you are Light AI") {
		t.Fatalf("new identity missing after the upgrade: %q", got)
	}
	if !strings.Contains(got, "- Keep my own rule.") {
		t.Fatalf("user-authored line was discarded: %q", got)
	}
}
