package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadSupportsStringAndNamedFeeds(t *testing.T) {
	t.Setenv("RSS_FETCHER_VALKEY_PASSWORD", "")
	dir := t.TempDir()
	feedsPath := filepath.Join(dir, "feeds.yaml")
	webhooksPath := filepath.Join(dir, "webhooks.yaml")

	if err := os.WriteFile(feedsPath, []byte(`
feeds:
  - https://example.com/rss.xml
  - name: Example Blog
    url: https://example.com/blog.xml
`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(webhooksPath, []byte(`
webhooks:
  - name: test
    url: https://example.com/webhook
`), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(feedsPath, webhooksPath)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Feeds.Store.Type != "memory" || cfg.Feeds.Store.Password != "" {
		t.Fatal("Valkey password environment variable must not affect the default memory store")
	}

	if got := cfg.Feeds.Feeds[0].URL; got != "https://example.com/rss.xml" {
		t.Fatalf("first feed URL = %q", got)
	}
	if got := cfg.Feeds.Feeds[0].Label(); got != "https://example.com/rss.xml" {
		t.Fatalf("first feed label = %q", got)
	}
	if got := cfg.Feeds.Feeds[1].Name; got != "Example Blog" {
		t.Fatalf("second feed name = %q", got)
	}
	if got := cfg.Feeds.Feeds[1].Label(); got != "Example Blog" {
		t.Fatalf("second feed label = %q", got)
	}
}

func TestLoadRejectsNamedFeedWithoutURL(t *testing.T) {
	dir := t.TempDir()
	feedsPath := filepath.Join(dir, "feeds.yaml")
	webhooksPath := filepath.Join(dir, "webhooks.yaml")

	if err := os.WriteFile(feedsPath, []byte(`
feeds:
  - name: Missing URL
`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(webhooksPath, []byte(`
webhooks:
  - name: test
    url: https://example.com/webhook
`), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := Load(feedsPath, webhooksPath); err == nil {
		t.Fatal("Load returned nil error for feed without URL")
	}
}

func TestLoadValkeyPasswordFromEnvironment(t *testing.T) {
	dir := t.TempDir()
	feedsPath := filepath.Join(dir, "feeds.yaml")
	webhooksPath := filepath.Join(dir, "webhooks.yaml")
	if err := os.WriteFile(feedsPath, []byte(`
feeds:
  - https://example.com/rss.xml
store:
  type: valkey
  address: valkey:6379
  password: file-password
`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(webhooksPath, []byte(`
webhooks:
  - name: test
    url: https://example.com/webhook
`), 0o600); err != nil {
		t.Fatal(err)
	}

	const passwordEnv = "RSS_FETCHER_VALKEY_PASSWORD"
	t.Setenv(passwordEnv, "")
	if err := os.Unsetenv(passwordEnv); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(feedsPath, webhooksPath)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Feeds.Store.Password != "file-password" {
		t.Fatal("expected file password when environment password is not set")
	}

	t.Setenv(passwordEnv, "password-from-secret")
	cfg, err = Load(feedsPath, webhooksPath)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Feeds.Store.Password != "password-from-secret" {
		t.Fatal("expected environment password to override file password")
	}

	t.Setenv(passwordEnv, "")
	if _, err := Load(feedsPath, webhooksPath); err == nil {
		t.Fatal("expected an error for an explicitly empty Valkey password")
	}
}
