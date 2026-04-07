package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

// Config holds configuration
type Config struct {
	Docs     string `yaml:"docs"`
	BaseURL  string `yaml:"base_url"`
	Title    string `yaml:"title"`
	Output   string `yaml:"output"`
	Verbose  bool   `yaml:"verbose"`

	// Content removal
	RemoveComments    bool `yaml:"remove_comments"`
	RemoveBadges     bool `yaml:"remove_badges"`
	RemoveFrontmatter bool `yaml:"remove_frontmatter"`
	RemoveCodeExamples bool `yaml:"remove_code_examples"`
	RemoveImages     bool `yaml:"remove_images"`
	RemoveBlockquotes bool `yaml:"remove_blockquotes"`
	RemoveDuplicates bool `yaml:"remove_duplicates"`

	// Content enhancement
	ConvertURLs        bool `yaml:"convert_urls"`
	SimplifyLinks      bool `yaml:"simplify_links"`
	NormalizeWhitespace bool `yaml:"normalize_whitespace"`
	GenerateTOC        bool `yaml:"generate_toc"`
	NormalizeHeadings  bool `yaml:"normalize_headings"`
	HeadingSeparator   string `yaml:"heading_separator"`

	// Metadata
	IncludeMetadata  bool `yaml:"include_metadata"`
	IncludePriority bool `yaml:"include_priority"`
	IncludeTokens   bool `yaml:"include_tokens"`
	IncludeTimestamps bool `yaml:"include_timestamps"`

	// Exclusions
	Excludes []string `yaml:"excludes"`
}

// Load loads configuration from a YAML file
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	return LoadBytes(data)
}

// LoadBytes loads configuration from YAML bytes
func LoadBytes(data []byte) (*Config, error) {
	cfg := &Config{}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	// Set defaults
	if cfg.HeadingSeparator == "" {
		cfg.HeadingSeparator = " / "
	}

	return cfg, nil
}

// MergeWithOptions merges config with command-line options
func (c *Config) MergeWithOptions(options map[string]interface{}) *Config {
	result := *c // Copy

	// Override with options if provided
	if v, ok := options["docs"]; ok {
		if s, ok := v.(string); ok {
			result.Docs = s
		}
	}
	if v, ok := options["base_url"]; ok {
		if s, ok := v.(string); ok {
			result.BaseURL = s
		}
	}
	if v, ok := options["title"]; ok {
		if s, ok := v.(string); ok {
			result.Title = s
		}
	}
	if v, ok := options["output"]; ok {
		if s, ok := v.(string); ok {
			result.Output = s
		}
	}
	if v, ok := options["verbose"]; ok {
		if b, ok := v.(bool); ok {
			result.Verbose = b
		}
	}

	return &result
}
