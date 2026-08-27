package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/Adam0Brien/token-cost-bench/internal/cost"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string, w io.Writer) error {
	fs := flag.NewFlagSet("tokencost", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	model := fs.String("model", "gpt-4o", "model id (gpt-4o, claude-sonnet-4, gemini-2.5-flash)")
	inTok := fs.Int("input-tokens", 0, "input token count")
	outTok := fs.Int("output-tokens", 0, "output token count")
	jsonOut := fs.Bool("json", false, "output results as JSON")
	if err := fs.Parse(args); err != nil {
		return err
	}

	est, err := cost.EstimateCost(*model, *inTok, *outTok)
	if err != nil {
		return err
	}

	if *jsonOut {
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(est)
	}

	fmt.Fprintf(w, "model: %s\n", est.Model)
	fmt.Fprintf(w, "input_tokens: %d\n", est.InputTokens)
	fmt.Fprintf(w, "output_tokens: %d\n", est.OutputTokens)
	fmt.Fprintf(w, "input_usd: %.6f\n", est.InputUSD)
	fmt.Fprintf(w, "output_usd: %.6f\n", est.OutputUSD)
	fmt.Fprintf(w, "total_usd: %.6f\n", est.TotalUSD)
	return nil
}
