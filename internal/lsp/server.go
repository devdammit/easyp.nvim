// Package lsp implements the easyp-lsp language server: it relints the whole
// project on didOpen/didSave and publishes diagnostics per file.
package lsp

import (
	"context"
	"fmt"
	"net/url"
	"path/filepath"
	"strings"
	"sync"

	"github.com/tliron/glsp"
	protocol "github.com/tliron/glsp/protocol_3_16"
	"github.com/tliron/glsp/server"

	"github.com/devdammit/easyp.nvim/internal/lint"
)

const serverName = "easyp-lsp"

type Server struct {
	handler protocol.Handler

	rootDir  string
	lintRoot string
	easypCmd []string
	severity protocol.DiagnosticSeverity

	notify glsp.NotifyFunc

	// wake is a size-1 trigger channel: a lint request arriving while a run
	// is in flight coalesces into a single follow-up run.
	wake chan struct{}

	mu        sync.Mutex
	published map[protocol.DocumentUri]bool
}

func New() *Server {
	s := &Server{
		easypCmd:  []string{"easyp"},
		severity:  protocol.DiagnosticSeverityWarning,
		wake:      make(chan struct{}, 1),
		published: map[protocol.DocumentUri]bool{},
	}
	s.handler = protocol.Handler{
		Initialize:            s.initialize,
		Initialized:           s.initialized,
		Shutdown:              s.shutdown,
		SetTrace:              s.setTrace,
		TextDocumentDidOpen:   s.didOpen,
		TextDocumentDidSave:   s.didSave,
		TextDocumentDidClose:  s.didClose,
		TextDocumentDidChange: s.didChange,
	}
	return s
}

func Run() error {
	s := New()
	srv := server.NewServer(&s.handler, serverName, false)
	return srv.RunStdio()
}

func (s *Server) initialize(ctx *glsp.Context, params *protocol.InitializeParams) (any, error) {
	if params.RootURI != nil {
		s.rootDir = uriToPath(string(*params.RootURI))
	} else if len(params.WorkspaceFolders) > 0 {
		s.rootDir = uriToPath(params.WorkspaceFolders[0].URI)
	}
	if s.rootDir == "" {
		return nil, fmt.Errorf("no rootUri/workspaceFolders provided; easyp-lsp needs a project root with easyp.yaml")
	}

	if opts, ok := params.InitializationOptions.(map[string]any); ok {
		if cmd := toStringSlice(opts["easypCmd"]); len(cmd) > 0 {
			s.easypCmd = cmd
		}
		if sev, ok := opts["severity"].(string); ok && sev != "" {
			s.severity = parseSeverity(sev)
		}
		if root, ok := opts["lintRoot"].(string); ok {
			s.lintRoot = root
		}
	}
	if s.lintRoot == "" {
		s.lintRoot = lint.DetectRoot(s.rootDir)
	}

	s.notify = ctx.Notify
	go s.lintLoop()

	capabilities := s.handler.CreateServerCapabilities()
	capabilities.TextDocumentSync = protocol.TextDocumentSyncOptions{
		OpenClose: boolPtr(true),
		Change:    syncKindPtr(protocol.TextDocumentSyncKindNone),
		Save:      boolPtr(true),
	}
	version := "0.1.0"
	return protocol.InitializeResult{
		Capabilities: capabilities,
		ServerInfo: &protocol.InitializeResultServerInfo{
			Name:    serverName,
			Version: &version,
		},
	}, nil
}

func (s *Server) initialized(*glsp.Context, *protocol.InitializedParams) error { return nil }
func (s *Server) shutdown(*glsp.Context) error                                { return nil }

func (s *Server) setTrace(_ *glsp.Context, params *protocol.SetTraceParams) error {
	protocol.SetTraceValue(params.Value)
	return nil
}

func (s *Server) didOpen(*glsp.Context, *protocol.DidOpenTextDocumentParams) error {
	s.requestLint()
	return nil
}

func (s *Server) didSave(*glsp.Context, *protocol.DidSaveTextDocumentParams) error {
	s.requestLint()
	return nil
}

// didClose keeps project-wide diagnostics: closing a buffer does not make
// its issues go away.
func (s *Server) didClose(*glsp.Context, *protocol.DidCloseTextDocumentParams) error { return nil }

// didChange is a no-op (sync kind None), registered so clients that send it
// anyway do not get "method not found" errors.
func (s *Server) didChange(*glsp.Context, *protocol.DidChangeTextDocumentParams) error { return nil }

func (s *Server) requestLint() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func (s *Server) lintLoop() {
	for range s.wake {
		s.lintOnce()
	}
}

func (s *Server) lintOnce() {
	issues, err := lint.Run(context.Background(), s.easypCmd, s.rootDir, s.lintRoot)
	if err != nil {
		s.notify(protocol.ServerWindowShowMessage, protocol.ShowMessageParams{
			Type:    protocol.MessageTypeError,
			Message: fmt.Sprintf("easyp-lsp: %v", err),
		})
		return
	}
	s.publish(issues)
}

func (s *Server) publish(issues []lint.Issue) {
	byURI := map[protocol.DocumentUri][]protocol.Diagnostic{}
	for _, issue := range issues {
		uri := pathToURI(filepath.Join(s.rootDir, s.lintRoot, issue.Path))
		byURI[uri] = append(byURI[uri], s.toDiagnostic(issue))
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Clear files whose issues are gone since the previous run.
	for uri := range s.published {
		if _, ok := byURI[uri]; !ok {
			byURI[uri] = []protocol.Diagnostic{}
		}
	}

	next := make(map[protocol.DocumentUri]bool, len(issues))
	for uri, diagnostics := range byURI {
		if len(diagnostics) > 0 {
			next[uri] = true
		}
		s.notify(protocol.ServerTextDocumentPublishDiagnostics, protocol.PublishDiagnosticsParams{
			URI:         uri,
			Diagnostics: diagnostics,
		})
	}
	s.published = next
}

func (s *Server) toDiagnostic(issue lint.Issue) protocol.Diagnostic {
	line := uint32(max(issue.Line-1, 0))
	col := uint32(max(issue.Column-1, 0))
	endCol := col + uint32(len(issue.SourceName))

	severity := s.severity
	source := "easyp"
	code := protocol.IntegerOrString{Value: issue.RuleName}
	return protocol.Diagnostic{
		Range: protocol.Range{
			Start: protocol.Position{Line: line, Character: col},
			End:   protocol.Position{Line: line, Character: endCol},
		},
		Severity: &severity,
		Code:     &code,
		Source:   &source,
		Message:  issue.Message,
	}
}

func parseSeverity(s string) protocol.DiagnosticSeverity {
	switch strings.ToLower(s) {
	case "error":
		return protocol.DiagnosticSeverityError
	case "info", "information":
		return protocol.DiagnosticSeverityInformation
	case "hint":
		return protocol.DiagnosticSeverityHint
	default:
		return protocol.DiagnosticSeverityWarning
	}
}

func uriToPath(uri string) string {
	u, err := url.Parse(uri)
	if err != nil || u.Scheme != "file" {
		return strings.TrimPrefix(uri, "file://")
	}
	return u.Path
}

func pathToURI(path string) protocol.DocumentUri {
	u := url.URL{Scheme: "file", Path: filepath.ToSlash(path)}
	return protocol.DocumentUri(u.String())
}

func toStringSlice(v any) []string {
	items, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		s, ok := item.(string)
		if !ok || s == "" {
			return nil
		}
		out = append(out, s)
	}
	return out
}

func boolPtr(v bool) *bool { return &v }

func syncKindPtr(v protocol.TextDocumentSyncKind) *protocol.TextDocumentSyncKind { return &v }
