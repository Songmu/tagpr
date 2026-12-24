package tagpr

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/google/go-github/v93/github"
)

func exists(filename string) bool {
	_, err := os.Stat(filename)
	return err == nil
}

func (tp *tagpr) setOutput(name, value string) error {
	fpath, ok := os.LookupEnv("GITHUB_OUTPUT")
	if !ok {
		return nil
	}
	f, err := os.OpenFile(fpath, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0666)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = fmt.Fprintf(f, "%s=%s\n", name, value)
	return err
}

func (tp *tagpr) showGHError(err error, resp *github.Response) {
	title := "failed to request GitHub API"
	message := err.Error()
	if resp != nil {
		respInfo := []string{
			fmt.Sprintf("status:%d", resp.StatusCode),
		}
		for name := range resp.Header {
			n := strings.ToLower(name)
			if strings.HasPrefix(n, "x-ratelimit") || n == "x-github-request-id" || n == "retry-after" {
				respInfo = append(respInfo, fmt.Sprintf("%s:%s", n, resp.Header.Get(name)))
			}
		}
		message += " " + strings.Join(respInfo, ", ")
	}
	// https://docs.github.com/en/actions/using-workflows/workflow-commands-for-github-actions#setting-an-error-message
	fmt.Fprintf(tp.c.outStream, "::error title=%s::%s\n", title, message)
}

func showErrorAnnotation(w io.Writer, title, message string) {
	fmt.Fprintf(w, "::error title=%s::%s\n", title, escapeWorkflowCommandData(message))
}

func showWarningAnnotation(w io.Writer, title, message string) {
	fmt.Fprintf(w, "::warning title=%s::%s\n", title, escapeWorkflowCommandData(message))
}

func escapeWorkflowCommandData(s string) string {
	r := strings.NewReplacer(
		"%", "%25",
		"\r", "%0D",
		"\n", "%0A",
	)
	return r.Replace(s)
}

// normalizeTagPrefix ensures consistent prefix format (with trailing slash).
// Matches gitsemvers behavior: strings.TrimSuffix(prefix, "/") + "/"
func normalizeTagPrefix(prefix string) string {
	if prefix == "" {
		return ""
	}
	return strings.TrimSuffix(prefix, "/") + "/"
}

// fullTag returns the tag with prefix (e.g., "tools/v1.2.3").
func fullTag(prefix, tag string) string {
	if prefix == "" {
		return tag
	}
	return prefix + tag
}

// branchSafePrefix converts tag prefix to branch-safe format.
// Replaces slashes with hyphens and ensures trailing hyphen.
// e.g., "tools/" -> "tools-", "backend/api/" -> "backend-api-"
func branchSafePrefix(normalizedPrefix string) string {
	if normalizedPrefix == "" {
		return ""
	}
	// Remove trailing slash and replace remaining slashes with hyphens
	s := strings.TrimSuffix(normalizedPrefix, "/")
	s = strings.ReplaceAll(s, "/", "-")
	return s + "-"
}
