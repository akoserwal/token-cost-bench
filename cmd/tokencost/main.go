package main

import (
	"flag"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/Adam0Brien/token-cost-bench/internal/cost"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("tokencost", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	model := fs.String("model", "gpt-4o", "model id (gpt-4o, claude-sonnet-4, gemini-2.5-flash)")
	inTok := fs.Int("input-tokens", 0, "input token count")
	outTok := fs.Int("output-tokens", 0, "output token count")
	cacheRead := fs.Int("cache-read-tokens", 0, "cache read token count")
	cacheWrite := fs.Int("cache-write-tokens", 0, "cache write token count")
	verbose := fs.Bool("verbose", false, "show detailed per-model breakdown")
	fs.BoolVar(verbose, "v", false, "show detailed per-model breakdown (shorthand)")
	if err := fs.Parse(args); err != nil {
		return err
	}

	est, err := cost.EstimateCost(*model, *inTok, *outTok, *cacheRead, *cacheWrite)
	if err != nil {
		return err
	}
	fmt.Printf("model: %s\n", est.Model)
	fmt.Printf("input_tokens: %d\n", est.InputTokens)
	fmt.Printf("output_tokens: %d\n", est.OutputTokens)
	fmt.Printf("cache_read_tokens: %d\n", est.CacheReadTokens)
	fmt.Printf("cache_write_tokens: %d\n", est.CacheWriteTokens)
	fmt.Printf("input_usd: %.6f\n", est.InputUSD)
	fmt.Printf("output_usd: %.6f\n", est.OutputUSD)
	fmt.Printf("cache_read_usd: %.6f\n", est.CacheReadUSD)
	fmt.Printf("cache_write_usd: %.6f\n", est.CacheWriteUSD)
	fmt.Printf("total_usd: %.6f\n", est.TotalUSD)

	if *verbose {
		estimates, err := cost.EstimateAllModels(*inTok, *outTok, *cacheRead, *cacheWrite)
		if err != nil {
			return err
		}
		fmt.Println()
		fmt.Println("--- Per-Model Breakdown ---")
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintf(w, "MODEL\tINPUT($)\tOUTPUT($)\tCACHE_READ($)\tCACHE_WRITE($)\tTOTAL($)\n")
		for _, e := range estimates {
			fmt.Fprintf(w, "%s\t%.6f\t%.6f\t%.6f\t%.6f\t%.6f\n",
				e.Model, e.InputUSD, e.OutputUSD, e.CacheReadUSD, e.CacheWriteUSD, e.TotalUSD)
		}
		w.Flush()
	}

	return nil
}
