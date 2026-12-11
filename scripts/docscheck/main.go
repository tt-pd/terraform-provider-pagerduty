package main

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/PagerDuty/terraform-provider-pagerduty/pagerduty"
	pagerdutyplugin "github.com/PagerDuty/terraform-provider-pagerduty/pagerdutyplugin"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "docs check failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Documentation coverage and front matter checks passed.")
}

func run() error {
	expected := make(map[string]string)

	sdkProvider := pagerduty.Provider(pagerduty.IsMuxed)
	for name := range sdkProvider.DataSourcesMap {
		addExpectedDoc(expected, "d", name)
	}
	for name := range sdkProvider.ResourcesMap {
		addExpectedDoc(expected, "r", name)
	}

	ctx := context.Background()
	frameworkProvider := pagerdutyplugin.New()
	for _, factory := range frameworkProvider.DataSources(ctx) {
		dataSource := factory()
		var response datasource.MetadataResponse
		dataSource.Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: "pagerduty"}, &response)
		if response.TypeName == "" {
			return fmt.Errorf("framework data source %T returned an empty type name", dataSource)
		}
		addExpectedDoc(expected, "d", response.TypeName)
	}
	for _, factory := range frameworkProvider.Resources(ctx) {
		resourceInstance := factory()
		var response resource.MetadataResponse
		resourceInstance.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "pagerduty"}, &response)
		if response.TypeName == "" {
			return fmt.Errorf("framework resource %T returned an empty type name", resourceInstance)
		}
		addExpectedDoc(expected, "r", response.TypeName)
	}

	paths := make([]string, 0, len(expected))
	for path := range expected {
		paths = append(paths, path)
	}
	sort.Strings(paths)

	var problems []string
	for _, path := range paths {
		if err := validateFrontMatter(path); err != nil {
			problems = append(problems, fmt.Sprintf("%s (%s): %v", expected[path], path, err))
		}
	}

	if err := filepath.WalkDir(filepath.Join("website", "docs"), func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", path, err))
			return nil
		}
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".markdown") {
			return nil
		}
		if err := validateFrontMatter(path); err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", path, err))
		}
		return nil
	}); err != nil {
		return err
	}

	if len(problems) > 0 {
		return fmt.Errorf("%d documentation problems:\n  - %s", len(problems), strings.Join(problems, "\n  - "))
	}

	return nil
}

func addExpectedDoc(expected map[string]string, kind, name string) {
	if !strings.HasPrefix(name, "pagerduty_") {
		expected[filepath.Join("website", "docs", kind, name+".html.markdown")] = name
		return
	}

	filename := strings.TrimPrefix(name, "pagerduty_") + ".html.markdown"
	expected[filepath.Join("website", "docs", kind, filename)] = name
}

func validateFrontMatter(path string) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	text := string(content)
	if !strings.HasPrefix(text, "---\n") {
		return fmt.Errorf("missing opening front matter delimiter")
	}

	closingDelimiter := strings.Index(text[4:], "\n---\n")
	if closingDelimiter < 0 {
		return fmt.Errorf("missing closing front matter delimiter")
	}

	frontMatter := text[4 : 4+closingDelimiter]
	if !strings.Contains(frontMatter, "page_title:") {
		return fmt.Errorf("missing page_title in front matter")
	}

	return nil
}
