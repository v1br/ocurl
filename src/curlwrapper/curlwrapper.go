package curlwrapper

import (
	// "bytes"
	// "errors"
	"os/exec"
	"strconv"
	"strings"
)

const metadataMarker = "<<<OCURL-METADATA>>>"

func RunCurlAndCapture(args []string, truncBytes int) ([]byte, int, string, error) {

	// append safe flags
	wo := "%{http_code}|%{content_type}"
	writeOut := metadataMarker + wo

	// we add --silent and --show-error so progress doesn't pollute output
	allArgs := append([]string{"--silent", "--show-error"}, args...)
	allArgs = append(allArgs, "--write-out", writeOut)

	cmd := exec.Command("curl", allArgs...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		// even if curl returns non-zero, we may have stdout to inspect
		if len(out) == 0 {
			return nil, 0, "", err
		}
	}

	// parse metadata
	s := string(out)
	i := strings.LastIndex(s, metadataMarker)
	if i == -1 {
		// fallback: couldn't find metadata; return full body and empty status
		body := out
		if truncBytes > 0 && len(body) > truncBytes {
			body = body[:truncBytes]
		}
		return body, 0, "", nil
	}

	bodyStr := s[:i]
	metaStr := s[i+len(metadataMarker):]

	// metaStr looks like: 200|application/json
	metaStr = strings.TrimSpace(metaStr)
	parts := strings.SplitN(metaStr, "|", 2)
	status := 0
	contentType := ""
	
	if len(parts) >= 1 {
		status, _ = strconv.Atoi(parts[0])
	}
	if len(parts) == 2 {
		contentType = parts[1]
	}

	body := []byte(bodyStr)
	if truncBytes > 0 && len(body) > truncBytes {
		body = body[:truncBytes]
	}
	return body, status, contentType, nil
}
