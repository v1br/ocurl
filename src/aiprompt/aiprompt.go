package aiprompt

import (
	"fmt"
	"strings"
)

type Params struct {
	StatusCode  int
	ContentType string
	Body        string
	Summarize   bool
	Highlight   bool
	Extract     bool
	Truncate    int
}

func BuildPrompt(p Params) string {
	var b strings.Builder
	b.WriteString("You are an expert API response assistant. ")
	b.WriteString("Given the HTTP response body (and status & content-type if present), produce a compact JSON object with the following fields as applicable:\n")
	b.WriteString(" - summary: one short paragraph (2-4 sentences) summarizing main data or purpose\n")
	b.WriteString(" - highlights: short bullet points of important keys/values\n")
	b.WriteString(" - errors: list of probable issues, e.g. HTTP status anomalies, validation errors, missing fields\n")
	b.WriteString(" - schema: if requested, an inferred JSON schema (key: type) for the top-level object\n")
	b.WriteString("\nBe concise, deterministic, and return ONLY a valid JSON object. Do not include extra text.\n\n")

	// add context
	if p.StatusCode != 0 {
		b.WriteString(fmt.Sprintf("Status: %d\n", p.StatusCode))
	}
	if p.ContentType != "" {
		b.WriteString(fmt.Sprintf("Content-Type: %s\n", p.ContentType))
	}

	// guidance for handling content types
	if strings.Contains(strings.ToLower(p.ContentType), "json") {
		b.WriteString("The response body is JSON. Parse it and extract fields.\n\n")
	} else if strings.Contains(strings.ToLower(p.ContentType), "xml") || strings.HasPrefix(strings.TrimSpace(p.Body), "<?xml") {
		b.WriteString("The response body is XML. Convert to logical JSON and extract fields.\n\n")
	} else if strings.Contains(strings.ToLower(p.ContentType), "html") || strings.Contains(strings.ToLower(p.Body), "<html") {
		b.WriteString("The response is HTML. Extract visible text and any embedded JSON from script tags.\n\n")
	} else {
		b.WriteString("Content type unknown; try to parse JSON first, otherwise treat as plain text.\n\n")
	}

	// what to do
	if p.Summarize {
		b.WriteString("Please produce the 'summary' field.\n")
	}
	if p.Highlight {
		b.WriteString("Please populate the 'highlights' and 'errors' fields.\n")
	}
	if p.Extract {
		b.WriteString("Please populate 'schema' with an inferred key->type mapping.\n")
	}

	// include the body (possibly truncated)
	b.WriteString("\nHTTP_RESPONSE_BODY_START\n")
	body := p.Body
	if p.Truncate > 0 && len(body) > p.Truncate {
		body = body[:p.Truncate]
	}
	
	// ensure we do not include extraneous control characters
	body = strings.ReplaceAll(body, "\x00", "")
	b.WriteString(body)
	b.WriteString("\nHTTP_RESPONSE_BODY_END\n")
	return b.String()
}
