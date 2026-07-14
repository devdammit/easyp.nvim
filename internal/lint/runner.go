// Package lint runs the easyp CLI linter and parses its output.
package lint

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

// Issue is a single lint finding. Line and Column are 1-based.
type Issue struct {
	Path       string
	Line       int
	Column     int
	SourceName string
	Message    string
	RuleName   string
}

type wireBody struct {
	Position struct {
		Line   int `json:"Line"`
		Column int `json:"Column"`
	} `json:"Position"`
	SourceName string `json:"SourceName"`
	Message    string `json:"Message"`
	RuleName   string `json:"RuleName"`
}

// wireIssue accepts both the flat shape emitted by easyp <= v0.12
// ({"Position":...,"SourceName":...,"Path":...}) and the nested shape
// from newer versions ({"Issue":{...},"Path":...}).
type wireIssue struct {
	wireBody
	Issue *wireBody `json:"Issue"`
	Path  string    `json:"Path"`
}

// textLine matches easyp's text output:
// <path>:<line>:<col>:<sourceName> <message> (<RULE_NAME>)
var textLine = regexp.MustCompile(`^(.+?):(\d+):(\d+):(\S+)\s(.+)\s\((\S+)\)$`)

// Run executes `easyp lint` in rootDir and returns the parsed issues.
// command is the easyp invocation (e.g. {"easyp"} or {"go", "tool", "easyp"}).
// lintRoot, when non-empty, is passed as `-r` so imports resolve against a
// proto root other than the project root; issue paths are then relative to it.
// Exit code 1 with parseable issues is a normal outcome, not an error.
func Run(ctx context.Context, command []string, rootDir, lintRoot string) ([]Issue, error) {
	args := append(command[1:len(command):len(command)], "lint")
	if lintRoot != "" {
		args = append(args, "-r", lintRoot)
	}
	cmd := exec.CommandContext(ctx, command[0], args...)
	cmd.Dir = rootDir
	cmd.Env = append(os.Environ(), "EASYP_FORMAT=json")

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	runErr := cmd.Run()
	issues := Parse(stdout.Bytes())

	if runErr != nil {
		var exitErr *exec.ExitError
		if errors.As(runErr, &exitErr) && exitErr.ExitCode() == 1 && len(issues) > 0 {
			return issues, nil
		}
		detail := strings.TrimSpace(stderr.String())
		if detail == "" {
			detail = strings.TrimSpace(stdout.String())
		}
		return nil, fmt.Errorf("easyp lint: %w: %s", runErr, detail)
	}

	return issues, nil
}

// Parse reads linter output line by line, accepting JSON (NDJSON) and
// falling back to the text format for lines that are not valid JSON.
func Parse(out []byte) []Issue {
	var issues []Issue
	for line := range strings.SplitSeq(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if issue, ok := parseJSONLine(line); ok {
			issues = append(issues, issue)
			continue
		}
		if issue, ok := parseTextLine(line); ok {
			issues = append(issues, issue)
		}
	}
	return issues
}

func parseJSONLine(line string) (Issue, bool) {
	if !strings.HasPrefix(line, "{") {
		return Issue{}, false
	}
	var w wireIssue
	if err := json.Unmarshal([]byte(line), &w); err != nil {
		return Issue{}, false
	}
	body := w.wireBody
	if w.Issue != nil {
		body = *w.Issue
	}
	if w.Path == "" || body.Position.Line == 0 {
		return Issue{}, false
	}
	return Issue{
		Path:       w.Path,
		Line:       body.Position.Line,
		Column:     body.Position.Column,
		SourceName: body.SourceName,
		Message:    body.Message,
		RuleName:   body.RuleName,
	}, true
}

func parseTextLine(line string) (Issue, bool) {
	m := textLine.FindStringSubmatch(line)
	if m == nil {
		return Issue{}, false
	}
	lineNo, err := strconv.Atoi(m[2])
	if err != nil {
		return Issue{}, false
	}
	colNo, err := strconv.Atoi(m[3])
	if err != nil {
		return Issue{}, false
	}
	return Issue{
		Path:       m[1],
		Line:       lineNo,
		Column:     colNo,
		SourceName: m[4],
		Message:    m[5],
		RuleName:   m[6],
	}, true
}
