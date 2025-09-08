package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"ocurl/curlwrapper"
	"ocurl/ollamaclient"
	"ocurl/aiprompt"
)

func main() {
	// ocurl flags
	model := flag.String("model", "llama3.2:latest", "Ollama model to use (model:tag)")
	ollamaURL := flag.String("ollama-url", "http://localhost:11434/api/generate", "Ollama HTTP API endpoint")
	aiMode := flag.String("mode", "wrapper", "mode: wrapper|native (wrapper = run curl)")
	summarize := flag.Bool("summarize", false, "return concise summary")
	highlight := flag.Bool("highlight-errors", false, "return error highlights")
	extract := flag.Bool("extract-schema", false, "attempt to extract schema")
	rawOnly := flag.Bool("raw", false, "show raw output in addition to AI output")
	aiOnly := flag.Bool("ai-only", false, "only print AI output (no raw body)")
	trunc := flag.Int("trunc", 20000, "truncate body to this many bytes before sending to model (0 = no truncation)")

	flag.Parse()

	// parse raw args: find `--` separator
	args := os.Args[1:]
	sepIndex := -1
	for i, a := range args {
		if a == "--" {
			sepIndex = i
			break
		}
	}

	var curlArgs []string
	if sepIndex >= 0 {
		curlArgs = args[sepIndex+1:]
	} else {
		// if no separator, assume the remaining non-ocurl flags are curl args
		curlArgs = []string{}

		// try to infer: if user passed nothing, show usage
		if len(flag.Args()) == 0 {
			fmt.Fprintln(os.Stderr, "Usage: ocurl [ocurl flags] -- [curl args]. Example: ocurl --summarize -- curl https://httpbin.org/get")
			os.Exit(2)
		}
		curlArgs = flag.Args()
	}

	// mvp: wrapper mode
	if *aiMode == "wrapper" {
		body, status, contentType, err := curlwrapper.RunCurlAndCapture(curlArgs, *trunc)
		if err != nil {
			log.Printf("curl failed: %v\n-- falling back to raw output", err)
			fmt.Println(string(body))
			os.Exit(1)
		}

		// optionally print raw first
		if *rawOnly && !*aiOnly {
			fmt.Println(string(body))
		}

		// if no AI flags, act as passthrough
		if !*summarize && !*highlight && !*extract {
			if !*aiOnly {
				fmt.Println(string(body))
			}
			return
		}

		// build prompt
		p := aiprompt.BuildPrompt(aiprompt.Params{
			StatusCode:  status,
			ContentType: contentType,
			Body:        string(body),
			Summarize:   *summarize,
			Highlight:   *highlight,
			Extract:     *extract,
			Truncate:    *trunc,
		})

		// call ollama
		client := ollamaclient.NewClient(*ollamaURL, 5*time.Second)
		resp, err := client.Generate(*model, p)
		if err != nil {
			log.Printf("Ollama request failed: %v\n(printing raw body)\n", err)
			fmt.Println(string(body))
			os.Exit(1)
		}

		// for mvp: print model response and optionally raw body
		fmt.Println("=== AI Interpretation ===")
		fmt.Println(resp)
		if !*aiOnly && !*rawOnly {
			fmt.Println("\n=== Raw body ===")
			fmt.Println(string(body))
		}
		return
	}

	// native mode placeholder (future work)
	fmt.Fprintln(os.Stderr, "native mode not implemented yet; use wrapper mode (default).")
	os.Exit(2)
}
