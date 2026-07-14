package lint

import "testing"

// Captured from easyp v0.12.4: EASYP_FORMAT=json easyp lint
const jsonOutput = `{"Position":{"Filename":"","Offset":64,"Line":6,"Column":3},"SourceName":"UserName","Message":"message field should be lower_snake_case","RuleName":"FIELD_LOWER_SNAKE_CASE","Path":"api/bad.proto"}
{"Position":{"Filename":"","Offset":41,"Line":5,"Column":1},"SourceName":"badMessage","Message":"message name should be PascalCase","RuleName":"MESSAGE_PASCAL_CASE","Path":"api/bad.proto"}
`

// Nested shape from easyp main branch: IssueInfo{Issue, Path}
const jsonNestedOutput = `{"Issue":{"Position":{"Filename":"","Offset":64,"Line":6,"Column":3},"SourceName":"UserName","Message":"message field should be lower_snake_case","RuleName":"FIELD_LOWER_SNAKE_CASE"},"Path":"api/bad.proto"}
`

// Captured from easyp v0.12.4: easyp lint (text format)
const textOutput = `api/bad.proto:6:3:UserName message field should be lower_snake_case (FIELD_LOWER_SNAKE_CASE)
api/bad.proto:11:3:get_user RPC names should be PascalCase (RPC_PASCAL_CASE)
`

func TestParseJSON(t *testing.T) {
	issues := Parse([]byte(jsonOutput))
	if len(issues) != 2 {
		t.Fatalf("expected 2 issues, got %d", len(issues))
	}
	got := issues[0]
	want := Issue{
		Path:       "api/bad.proto",
		Line:       6,
		Column:     3,
		SourceName: "UserName",
		Message:    "message field should be lower_snake_case",
		RuleName:   "FIELD_LOWER_SNAKE_CASE",
	}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestParseJSONNested(t *testing.T) {
	issues := Parse([]byte(jsonNestedOutput))
	if len(issues) != 1 {
		t.Fatalf("expected 1 issue, got %d", len(issues))
	}
	if issues[0].RuleName != "FIELD_LOWER_SNAKE_CASE" || issues[0].Line != 6 {
		t.Errorf("unexpected issue: %+v", issues[0])
	}
}

func TestParseText(t *testing.T) {
	issues := Parse([]byte(textOutput))
	if len(issues) != 2 {
		t.Fatalf("expected 2 issues, got %d", len(issues))
	}
	got := issues[1]
	want := Issue{
		Path:       "api/bad.proto",
		Line:       11,
		Column:     3,
		SourceName: "get_user",
		Message:    "RPC names should be PascalCase",
		RuleName:   "RPC_PASCAL_CASE",
	}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestParseGarbage(t *testing.T) {
	issues := Parse([]byte("some log line\n\n{\"broken\":\n"))
	if len(issues) != 0 {
		t.Fatalf("expected 0 issues, got %d", len(issues))
	}
}
