package main

import (
	"os"
	"strings"
	"testing"
)

func TestRunDryRun(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		args     []string
		wantSubs []string // substrings expected in output
		wantErr  bool
	}{
		{
			name: "dry-run with defaults",
			args: []string{"--dry-run"},
			wantSubs: []string{
				"dry-run: true",
				"model: gpt-4o",
				"input_tokens: 0",
				"output_tokens: 0",
			},
		},
		{
			name: "short flag -n",
			args: []string{"-n"},
			wantSubs: []string{
				"dry-run: true",
				"model: gpt-4o",
			},
		},
		{
			name: "dry-run with custom flags",
			args: []string{"--dry-run", "--model", "claude-sonnet-4", "--input-tokens", "500", "--output-tokens", "200"},
			wantSubs: []string{
				"dry-run: true",
				"model: claude-sonnet-4",
				"input_tokens: 500",
				"output_tokens: 200",
			},
		},
		{
			name: "dry-run does not produce cost lines",
			args: []string{"-n", "--model", "gpt-4o", "--input-tokens", "1000"},
			wantSubs: []string{
				"dry-run: true",
			},
		},
		{
			name: "normal run without dry-run",
			args: []string{"--model", "gpt-4o", "--input-tokens", "1000000", "--output-tokens", "0"},
			wantSubs: []string{
				"model: gpt-4o",
				"input_usd:",
				"total_usd:",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			r, w, err := os.Pipe()
			if err != nil {
				t.Fatalf("pipe: %v", err)
			}

			runErr := runWith(tt.args, w)
			w.Close()

			buf := make([]byte, 4096)
			n, _ := r.Read(buf)
			r.Close()
			output := string(buf[:n])

			if tt.wantErr {
				if runErr == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if runErr != nil {
				t.Fatalf("unexpected error: %v", runErr)
			}

			for _, sub := range tt.wantSubs {
				if !strings.Contains(output, sub) {
					t.Errorf("output missing %q\nGot:\n%s", sub, output)
				}
			}
		})
	}
}

func TestDryRunNoUSDLines(t *testing.T) {
	t.Parallel()

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}

	if err := runWith([]string{"--dry-run", "--input-tokens", "1000000"}, w); err != nil {
		w.Close()
		t.Fatalf("unexpected error: %v", err)
	}
	w.Close()

	buf := make([]byte, 4096)
	n, _ := r.Read(buf)
	r.Close()
	output := string(buf[:n])

	if strings.Contains(output, "input_usd") {
		t.Error("dry-run should not produce input_usd line")
	}
	if strings.Contains(output, "total_usd") {
		t.Error("dry-run should not produce total_usd line")
	}
}
