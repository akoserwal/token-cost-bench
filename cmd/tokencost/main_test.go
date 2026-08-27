package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestRunTextOutput(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	err := run([]string{"-model", "gpt-4o", "-input-tokens", "1000000", "-output-tokens", "1000000"}, &buf)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out := buf.String()
	for _, want := range []string{"model: gpt-4o", "input_tokens: 1000000", "output_tokens: 1000000", "total_usd: 12.500000"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q;\ngot:\n%s", want, out)
		}
	}
}

func TestRunJSONOutput(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	err := run([]string{"-json", "-model", "gpt-4o", "-input-tokens", "1000000", "-output-tokens", "1000000"}, &buf)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
		t.Fatalf("invalid JSON: %v\noutput:\n%s", err, buf.String())
	}

	checks := map[string]interface{}{
		"model":         "gpt-4o",
		"input_tokens":  float64(1000000),
		"output_tokens": float64(1000000),
		"input_usd":     float64(2.5),
		"output_usd":    float64(10.0),
		"total_usd":     float64(12.5),
	}
	for k, want := range checks {
		got, ok := result[k]
		if !ok {
			t.Errorf("missing key %q in JSON output", k)
			continue
		}
		if got != want {
			t.Errorf("%s = %v, want %v", k, got, want)
		}
	}
}

func TestRunJSONZeroTokens(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	err := run([]string{"-json", "-model", "gemini-2.5-flash"}, &buf)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if result["model"] != "gemini-2.5-flash" {
		t.Errorf("model = %v, want gemini-2.5-flash", result["model"])
	}
	if result["total_usd"] != float64(0) {
		t.Errorf("total_usd = %v, want 0", result["total_usd"])
	}
}

func TestRunJSONUnknownModel(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	err := run([]string{"-json", "-model", "not-a-model", "-input-tokens", "10"}, &buf)
	if err == nil {
		t.Fatal("expected error for unknown model, got nil")
	}
}

func TestRunJSONAllFields(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	err := run([]string{"-json", "-model", "claude-sonnet-4", "-input-tokens", "500000", "-output-tokens", "200000"}, &buf)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}

	requiredKeys := []string{"model", "input_tokens", "output_tokens", "input_usd", "output_usd", "total_usd"}
	for _, k := range requiredKeys {
		if _, ok := result[k]; !ok {
			t.Errorf("missing required key %q in JSON output", k)
		}
	}
}
