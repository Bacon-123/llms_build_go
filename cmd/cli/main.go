package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/llms-build-go/llms/internal/config"
	"github.com/llms-build-go/llms/internal/converter"
	"github.com/llms-build-go/llms/internal/fetcher"
	"github.com/llms-build-go/llms/internal/generator"
	"github.com/llms-build-go/llms/internal/transformer"
	"github.com/llms-build-go/llms/internal/url2llms"
	"github.com/llms-build-go/llms/internal/validator"
	"github.com/spf13/cobra"
)

var (
	docsPath   string
	outputPath string
	url        string
	configPath string
	verbose    bool
	suffix     string

	rootCmd = &cobra.Command{
		Use:   "llms-build-go",
		Short: "Build and optimize documentation for LLMs",
		Long: `llms-build-go - Build and optimize documentation for LLMs

Generate llms.txt files, transform markdown, and more.`,
	}
)

func init() {
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Verbose output")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

var generateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Generate llms.txt from documentation directory",
	RunE: func(cmd *cobra.Command, args []string) error {
		if docsPath == "" {
			return fmt.Errorf("--docs is required")
		}

		cfg, err := loadConfig()
		if err != nil {
			return err
		}

		g := generator.NewGenerator(generator.GeneratorOptions{
			BaseURL:         cfg.BaseURL,
			Title:           cfg.Title,
			IncludeMetadata: cfg.IncludeMetadata,
			IncludePriority: cfg.IncludePriority,
			IncludeTokens:   cfg.IncludeTokens,
		})

		result, err := g.Generate(docsPath)
		if err != nil {
			return fmt.Errorf("failed to generate: %w", err)
		}

		output := outputPath
		if output == "" {
			output = cfg.Output
		}
		if output == "" {
			output = "llms.txt"
		}

		if err := os.WriteFile(output, []byte(result), 0644); err != nil {
			return fmt.Errorf("failed to write: %w", err)
		}

		fmt.Printf("Generated: %s\n", output)
		return nil
	},
}

var transformCmd = &cobra.Command{
	Use:   "transform",
	Short: "Transform markdown file or URL to LLM-friendly format",
	RunE: func(cmd *cobra.Command, args []string) error {
		if url != "" {
			return transformURL(url)
		}
		if docsPath != "" {
			return transformFile(docsPath)
		}
		return fmt.Errorf("either --url or --docs is required")
	},
}

var bulkTransformCmd = &cobra.Command{
	Use:   "bulk-transform",
	Short: "Transform all markdown files in directory",
	RunE: func(cmd *cobra.Command, args []string) error {
		if docsPath == "" {
			return fmt.Errorf("--docs is required")
		}

		// Get all markdown files in directory
		files, err := getMarkdownFiles(docsPath)
		if err != nil {
			return fmt.Errorf("failed to scan directory: %w", err)
		}

		if len(files) == 0 {
			fmt.Println("No markdown files found")
			return nil
		}

		sfx := suffix
		if sfx == "" {
			sfx = ".llm"
		}

		t := transformer.NewTransformer(
			transformer.NewCleanupStage(transformer.DefaultCleanupOptions()),
			transformer.NewLinkStage(transformer.DefaultLinkOptions()),
			transformer.NewWhitespaceStage(transformer.DefaultWhitespaceOptions()),
		)

		for _, file := range files {
			content, err := os.ReadFile(file)
			if err != nil {
				if verbose {
					fmt.Printf("Error reading %s: %v\n", file, err)
				}
				continue
			}

			transformed, err := t.Transform(string(content))
			if err != nil {
				if verbose {
					fmt.Printf("Error transforming %s: %v\n", file, err)
				}
				continue
			}

			outputFile := file + sfx
			if err := os.WriteFile(outputFile, []byte(transformed), 0644); err != nil {
				if verbose {
					fmt.Printf("Error writing %s: %v\n", outputFile, err)
				}
				continue
			}

			if verbose {
				fmt.Printf("Transformed: %s -> %s\n", file, outputFile)
			}
		}

		fmt.Printf("Transformed %d files\n", len(files))
		return nil
	},
}

var parseCmd = &cobra.Command{
	Use:   "parse",
	Short: "Parse existing llms.txt file",
	RunE: func(cmd *cobra.Command, args []string) error {
		path := docsPath
		if path == "" {
			path = "llms.txt"
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("failed to read: %w", err)
		}

		p := generator.NewParser()
		result, err := p.Parse(strings.NewReader(string(content)))
		if err != nil {
			return fmt.Errorf("failed to parse: %w", err)
		}

		fmt.Printf("Title: %s\n", result.Title)
		fmt.Printf("Description: %s\n", result.Description)
		fmt.Printf("Documentation Links: %d\n", len(result.DocumentationLinks))
		fmt.Printf("Example Links: %d\n", len(result.ExampleLinks))
		fmt.Printf("Optional Links: %d\n", len(result.OptionalLinks))

		return nil
	},
}

var validateCmd = &cobra.Command{
	Use:   "validate",
	Short: "Validate llms.txt format",
	RunE: func(cmd *cobra.Command, args []string) error {
		path := docsPath
		if path == "" {
			path = "llms.txt"
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("failed to read: %w", err)
		}

		v := validator.NewValidator(string(content))
		if v.Validate() {
			fmt.Println("Valid llms.txt file")
			return nil
		}

		fmt.Println("Validation errors:")
		for _, err := range v.Errors() {
			fmt.Printf("  - %s\n", err)
		}
		return fmt.Errorf("invalid llms.txt")
	},
}

var compareCmd = &cobra.Command{
	Use:   "compare",
	Short: "Compare content sizes",
	RunE: func(cmd *cobra.Command, args []string) error {
		if url == "" {
			return fmt.Errorf("--url is required")
		}

		// Fetch with different user agents to simulate human vs bot
		f := fetcher.NewFetcher()

		// Human user agent
		humanContent, err := f.Fetch(url)
		if err != nil {
			return fmt.Errorf("failed to fetch: %w", err)
		}

		// Convert to markdown
		c := converter.NewConverter()
		markdown, _ := c.Convert(humanContent)

		fmt.Printf("Original (HTML): %d bytes\n", len(humanContent))
		fmt.Printf("Converted (Markdown): %d bytes\n", len(markdown))
		fmt.Printf("Reduction: %.1f%%\n", 100*(1-float64(len(markdown))/float64(len(humanContent))))

		return nil
	},
}

// url2llmsCmd is the new command that converts a URL directly to llms.txt
var url2llmsCmd = &cobra.Command{
	Use:   "url2llms",
	Short: "Convert URL to llms.txt in one step (NEW)",
	Long: `Fetch a URL, convert to markdown, extract links, and generate llms.txt.
This is a new feature that combines multiple steps into one.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if url == "" {
			return fmt.Errorf("--url is required")
		}

		output := outputPath
		if output == "" {
			output = url2llms.GetOutputPath(url)
		}

		opts := url2llms.Options{
			OutputPath: output,
			Verbose:    verbose,
			FetchOpts: fetcher.DefaultFetchOptions(),
		}

		return url2llms.Convert(url, opts)
	},
}

func init() {
	rootCmd.AddCommand(generateCmd, transformCmd, bulkTransformCmd, parseCmd, validateCmd, compareCmd, url2llmsCmd)

	// Generate flags
	generateCmd.Flags().StringVarP(&docsPath, "docs", "d", "", "Documentation path")
	generateCmd.Flags().StringVarP(&outputPath, "output", "o", "", "Output file path")

	// Transform flags
	transformCmd.Flags().StringVarP(&docsPath, "docs", "d", "", "Documentation file path")
	transformCmd.Flags().StringVarP(&url, "url", "u", "", "URL to fetch")
	transformCmd.Flags().StringVarP(&outputPath, "output", "o", "", "Output file path")

	// Bulk transform flags
	bulkTransformCmd.Flags().StringVarP(&docsPath, "docs", "d", "", "Documentation directory path")
	bulkTransformCmd.Flags().StringVarP(&suffix, "suffix", "s", ".llm", "Suffix for transformed files")

	// Parse flags
	parseCmd.Flags().StringVarP(&docsPath, "docs", "d", "", "llms.txt file path")

	// Validate flags
	validateCmd.Flags().StringVarP(&docsPath, "docs", "d", "", "llms.txt file path")

	// Compare flags
	compareCmd.Flags().StringVarP(&url, "url", "u", "", "URL to compare")

	// url2llms flags
	url2llmsCmd.Flags().StringVarP(&url, "url", "u", "", "URL to convert")
	url2llmsCmd.Flags().StringVarP(&outputPath, "output", "o", "", "Output file path")
}

func loadConfig() (*config.Config, error) {
	path := configPath
	if path == "" {
		path = "llms-build-go.yml"
	}

	cfg, err := config.Load(path)
	if err != nil {
		// If config file doesn't exist, use defaults
		if os.IsNotExist(err) {
			return &config.Config{}, nil
		}
		return nil, err
	}
	return cfg, nil
}

func transformURL(url string) error {
	if verbose {
		fmt.Printf("Fetching: %s\n", url)
	}

	f := fetcher.NewFetcher()
	content, err := f.Fetch(url)
	if err != nil {
		return fmt.Errorf("failed to fetch: %w", err)
	}

	c := converter.NewConverter()
	markdown, err := c.Convert(content)
	if err != nil {
		return fmt.Errorf("failed to convert: %w", err)
	}

	t := transformer.NewTransformer(
		transformer.NewCleanupStage(transformer.DefaultCleanupOptions()),
		transformer.NewLinkStage(transformer.LinkOptions{
			BaseURL:     getBaseURL(url),
			ConvertURLs: true,
		}),
		transformer.NewWhitespaceStage(transformer.DefaultWhitespaceOptions()),
	)

	transformed, err := t.Transform(markdown)
	if err != nil {
		return fmt.Errorf("failed to transform: %w", err)
	}

	if outputPath != "" {
		if err := os.WriteFile(outputPath, []byte(transformed), 0644); err != nil {
			return fmt.Errorf("failed to write: %w", err)
		}
		fmt.Printf("Saved to: %s\n", outputPath)
	} else {
		fmt.Println(transformed)
	}

	return nil
}

func transformFile(path string) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read: %w", err)
	}

	t := transformer.NewTransformer(
		transformer.NewCleanupStage(transformer.DefaultCleanupOptions()),
		transformer.NewLinkStage(transformer.DefaultLinkOptions()),
		transformer.NewWhitespaceStage(transformer.DefaultWhitespaceOptions()),
	)

	transformed, err := t.Transform(string(content))
	if err != nil {
		return fmt.Errorf("failed to transform: %w", err)
	}

	if outputPath != "" {
		if err := os.WriteFile(outputPath, []byte(transformed), 0644); err != nil {
			return fmt.Errorf("failed to write: %w", err)
		}
		fmt.Printf("Saved to: %s\n", outputPath)
	} else {
		fmt.Println(transformed)
	}

	return nil
}

func getMarkdownFiles(dir string) ([]string, error) {
	var files []string

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			subFiles, err := getMarkdownFiles(dir + "/" + entry.Name())
			if err != nil {
				continue
			}
			files = append(files, subFiles...)
		} else {
			name := entry.Name()
			if strings.HasSuffix(name, ".md") || strings.HasSuffix(name, ".markdown") {
				files = append(files, dir+"/"+name)
			}
		}
	}

	return files, nil
}

func getBaseURL(targetURL string) string {
	// Extract base URL from full URL
	if idx := strings.Index(targetURL, "://"); idx != -1 {
		rest := targetURL[idx+3:]
		if slashIdx := strings.Index(rest, "/"); slashIdx != -1 {
			return targetURL[:idx+3+slashIdx]
		}
		return targetURL[:idx+3+len(rest)]
	}
	return targetURL
}
