package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/Adam0Brien/token-cost-bench/internal/cost"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	return runWith(args, os.Stdout)
}

func runWith(args []string, out *os.File) error {
	fs := flag.NewFlagSet("tokencost", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	model := fs.String("model", "gpt-4o", "model id (gpt-4o, claude-sonnet-4, gemini-2.5-flash)")
	inTok := fs.Int("input-tokens", 0, "input token count")
	outTok := fs.Int("output-tokens", 0, "output token count")
	dryRun := fs.Bool("dry-run", false, "show parsed config and exit without computing costs")
	fs.BoolVar(dryRun, "n", false, "shorthand for --dry-run")
	if err := fs.Parse(args); err != nil {
		return err
	}

	if *dryRun {
		fmt.Fprintf(out, "dry-run: true\n")
		fmt.Fprintf(out, "model: %s\n", *model)
		fmt.Fprintf(out, "input_tokens: %d\n", *inTok)
		fmt.Fprintf(out, "output_tokens: %d\n", *outTok)
		return nil
	}

	est, err := cost.EstimateCost(*model, *inTok, *outTok)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "model: %s\n", est.Model)
	fmt.Fprintf(out, "input_tokens: %d\n", est.InputTokens)
	fmt.Fprintf(out, "output_tokens: %d\n", est.OutputTokens)
	fmt.Fprintf(out, "input_usd: %.6f\n", est.InputUSD)
	fmt.Fprintf(out, "output_usd: %.6f\n", est.OutputUSD)
	fmt.Fprintf(out, "total_usd: %.6f\n", est.TotalUSD)
	return nil
}
