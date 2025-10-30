package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/fatih/color"
)

// Configuration
const (
	defaultOllamaHost = "http://localhost:11434/api"
	modelName         = "tinyllama"
)

// execute the real curl binary with all the arguments passed to ocurl
func runCurl(args []string) (string, error) {
	cmd := exec.Command("curl", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	output := stdout.String()

	if err != nil {
		return output, fmt.Errorf("curl failed: %v", err)
	}
	return output, nil
}

// sends the curl output to the local Ollama model
func summarizeWithLlama(ctx context.Context, text string) (string, error) {
	host := os.Getenv("OLLAMA_HOST")
	if host == "" {
		host = defaultOllamaHost
	}
	url := strings.TrimRight(host, "/") + "/generate"

	rawPrompt := `
You are being provided with the output of curl command line tool. Help explain the following to the User:

1. A brief explanation of what kind of data is returned, or errors if any - as a list.
2. What could be the potential use of this response in a web application - as a small paragraph.

Respond in a human, friendly and professional tone.

CURL OUTPUT:
%s`

	prompt := fmt.Sprintf(rawPrompt, text)
	reqBody := map[string]any{
		"model":  modelName,
		"prompt": prompt,
		"stream": false,
	}

	body, _ := json.Marshal(reqBody)
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 2 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to contact Ollama: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("ollama error %d: %s", resp.StatusCode, string(respBody))
	}

	var data map[string]any
	if err := json.Unmarshal(respBody, &data); err != nil {
		return "", fmt.Errorf("failed to decode Ollama response: %v", err)
	}

	if summary, ok := data["response"].(string); ok {
		return strings.TrimSpace(summary), nil
	}
	if summary, ok := data["text"].(string); ok {
		return strings.TrimSpace(summary), nil
	}

	return string(respBody), nil
}

// prettyJSON indents JSON strings for readability
func prettyJSON(raw string) string {
	var out bytes.Buffer
	if err := json.Indent(&out, []byte(raw), "", "  "); err != nil {
		return raw
	}
	return out.String()
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: ocurl [curl arguments...]")
		os.Exit(1)
	}

	args := os.Args[1:]
	output, err := runCurl(args)

	// Define color styles
	cyan := color.New(color.FgCyan, color.Bold).SprintFunc()
	white := color.New(color.FgHiWhite).SprintFunc()
	green := color.New(color.FgHiGreen).SprintFunc()
	yellow := color.New(color.FgHiYellow).SprintFunc()
	red := color.New(color.FgHiRed).SprintFunc()

	fmt.Println(yellow("📡 Performing request:"))
	fmt.Printf("  curl %s\n\n", strings.Join(args, " "))

	fmt.Println(yellow("📦 HTTP response:"))
	pretty := prettyJSON(output)
	fmt.Println(pretty)
	fmt.Println()

	if err != nil {
		color.Yellow("⚠️ Curl reported: %v\n", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	summary, err := summarizeWithLlama(ctx, output)
	if err != nil {
		fmt.Fprintf(os.Stderr, "\n%s\n%v\n", red("⚠️ OCurl reported:"), err)
		os.Exit(1)
	}

	fmt.Println(cyan("🧠 AI Summary:"))
	fmt.Println(green(summary))
	fmt.Println()

	fmt.Println(yellow("🧩 Model Used:"), white(modelName))
	fmt.Println()
}
