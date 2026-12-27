// Package config loads the feed and webhook YAML files with application defaults.
package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// FeedsConfig defines polling, state storage, and initial notification policy.
type FeedsConfig struct {
	Feeds                           []Feed        `yaml:"feeds"`
	Interval                        time.Duration `yaml:"interval"`
	Store                           StoreConfig   `yaml:"store"`
	SkipInitialNotify               bool          `yaml:"skip_initial_notify"`
	InitialWarmupStableObservations int           `yaml:"initial_warmup_stable_observations"`
	MaxNotificationsPerFeedPerRun   int           `yaml:"max_notifications_per_feed_per_run"`
}

// Feed identifies a source by URL and can give it a separate display name.
type Feed struct {
	Name string `yaml:"name"`
	URL  string `yaml:"url"`
}

// Label returns the configured display name, or the URL for unnamed sources.
func (f Feed) Label() string {
	if f.Name != "" {
		return f.Name
	}
	return f.URL
}

// UnmarshalYAML accepts both an original bare URL and a named feed mapping.
func (f *Feed) UnmarshalYAML(value *yaml.Node) error {
	switch value.Kind {
	case yaml.ScalarNode:
		var url string
		if err := value.Decode(&url); err != nil {
			return err
		}
		f.URL = url
		return nil
	case yaml.MappingNode:
		type feed Feed
		var decoded feed
		if err := value.Decode(&decoded); err != nil {
			return err
		}
		*f = Feed(decoded)
		return nil
	default:
		return fmt.Errorf("feed must be a URL string or mapping with url/name")
	}
}

// StoreConfig selects in-memory or persistent Valkey storage.
type StoreConfig struct {
	Type     string `yaml:"type"` // "memory" or "valkey"
	Address  string `yaml:"address"`
	Password string `yaml:"password"`
}

func (s *StoreConfig) applyValkeyPasswordFromEnv() error {
	if password, ok := os.LookupEnv("RSS_FETCHER_VALKEY_PASSWORD"); s.Type == "valkey" && ok {
		if password == "" {
			return fmt.Errorf("RSS_FETCHER_VALKEY_PASSWORD must not be empty")
		}
		s.Password = password
	}
	return nil
}

// WebhooksConfig lists the destinations shared by all configured feeds.
type WebhooksConfig struct {
	Webhooks []Webhook `yaml:"webhooks"`
}

// Webhook configures one delivery endpoint, its payload provider, and its post interval.
type Webhook struct {
	Name         string        `yaml:"name"`
	URL          string        `yaml:"url"`
	Provider     string        `yaml:"provider"` // "generic" (default), "discord", or "misskey"
	PostInterval time.Duration `yaml:"post_interval"`
	APIToken     string        `yaml:"api_token"` // Required for misskey
}

// AppConfig holds the settings loaded from the two configuration files.
type AppConfig struct {
	Feeds    *FeedsConfig
	Webhooks *WebhooksConfig
}

// Load applies defaults before decoding and validates both files before startup.
func Load(feedsPath, webhooksPath string) (*AppConfig, error) {
	// Defaults
	c := &AppConfig{
		Feeds: &FeedsConfig{
			Interval:                        10 * time.Minute,
			SkipInitialNotify:               true,
			InitialWarmupStableObservations: 2,
			MaxNotificationsPerFeedPerRun:   10,
			Store: StoreConfig{
				Type: "memory",
			},
		},
		Webhooks: &WebhooksConfig{},
	}

	// Load Feeds
	if err := loadYaml(feedsPath, c.Feeds); err != nil {
		return nil, fmt.Errorf("failed to load feeds config: %w", err)
	}
	if err := c.Feeds.Store.applyValkeyPasswordFromEnv(); err != nil {
		return nil, err
	}

	// Load Webhooks
	if err := loadYaml(webhooksPath, c.Webhooks); err != nil {
		return nil, fmt.Errorf("failed to load webhooks config: %w", err)
	}

	if len(c.Feeds.Feeds) == 0 {
		return nil, fmt.Errorf("no feeds configured")
	}
	for i, feed := range c.Feeds.Feeds {
		if feed.URL == "" {
			return nil, fmt.Errorf("feeds[%d].url is required", i)
		}
	}
	if len(c.Webhooks.Webhooks) == 0 {
		return nil, fmt.Errorf("no webhooks configured")
	}
	for i, wh := range c.Webhooks.Webhooks {
		if wh.URL == "" {
			return nil, fmt.Errorf("webhooks[%d].url is required", i)
		}
	}
	if c.Feeds.InitialWarmupStableObservations < 1 {
		return nil, fmt.Errorf("initial_warmup_stable_observations must be >= 1")
	}
	if c.Feeds.MaxNotificationsPerFeedPerRun < 0 {
		return nil, fmt.Errorf("max_notifications_per_feed_per_run must be >= 0")
	}

	// Set default provider
	for i := range c.Webhooks.Webhooks {
		if c.Webhooks.Webhooks[i].Provider == "" {
			c.Webhooks.Webhooks[i].Provider = "generic"
		}
	}

	return c, nil
}

func loadYaml(path string, out interface{}) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return yaml.Unmarshal(data, out)
}
