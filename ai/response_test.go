package ai

import "testing"

func TestParseResponse(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantCmd string
		wantExp string
		wantErr bool
	}{
		{
			name:    "clean json",
			content: `{"command":"ls -la","explanation":"List all files."}`,
			wantCmd: "ls -la",
			wantExp: "List all files.",
		},
		{
			name:    "json in fenced block",
			content: "```json\n{\"command\":\"ls\",\"explanation\":\"List files.\"}\n```",
			wantCmd: "ls",
			wantExp: "List files.",
		},
		{
			name:    "json in plain fence",
			content: "```\n{\"command\":\"ls\",\"explanation\":\"List files.\"}\n```",
			wantCmd: "ls",
			wantExp: "List files.",
		},
		{
			name:    "json with surrounding prose",
			content: `Sure! Here you go: {"command":"df -h","explanation":"Show disk usage."} Hope that helps!`,
			wantCmd: "df -h",
			wantExp: "Show disk usage.",
		},
		{
			name:    "braces inside strings",
			content: `{"command":"awk '{print $1}'","explanation":"Print first column."}`,
			wantCmd: "awk '{print $1}'",
			wantExp: "Print first column.",
		},
		{
			name:    "escaped quotes in strings",
			content: `{"command":"grep \"foo\" file","explanation":"Search for foo."}`,
			wantCmd: `grep "foo" file`,
			wantExp: "Search for foo.",
		},
		{
			name:    "empty command is valid",
			content: `{"command":"","explanation":"No command found."}`,
			wantCmd: "",
			wantExp: "No command found.",
		},
		{
			name:    "no json at all",
			content: "I cannot help with that.",
			wantErr: true,
		},
		{
			name:    "whitespace only",
			content: "   ",
			wantErr: true,
		},
		{
			name:    "truncated json",
			content: `{"command":"ls`,
			wantErr: true,
		},
		{
			name:    "unclosed brace in prose before valid json",
			content: `awk syntax {print} then {"command":"sed 's/a/b/'","explanation":"Replace a with b."}`,
			wantCmd: "",
			wantExp: "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := parseResponse(tt.content)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got response %+v", res)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if res.Command != tt.wantCmd {
				t.Errorf("command = %q, want %q", res.Command, tt.wantCmd)
			}
			if res.Explanation != tt.wantExp {
				t.Errorf("explanation = %q, want %q", res.Explanation, tt.wantExp)
			}
		})
	}
}
