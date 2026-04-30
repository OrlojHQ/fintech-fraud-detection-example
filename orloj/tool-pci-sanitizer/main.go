// PCI sanitizer WASI guest for the Orloj WASM tool contract v1.
//
// Receives raw transaction data as JSON via stdin, masks card numbers (keep
// last 4), strips CVV/security codes, redacts cardholder PII (name, email,
// phone), and writes sanitized JSON to stdout. Designed for use as a
// ContextAdapter tool so that no agent ever sees raw PCI data.
//
// Build:
//   GOOS=wasip1 GOARCH=wasm go build -o pci_sanitizer.wasm .
//
// Or with TinyGo for a smaller binary:
//   tinygo build -target=wasi -o pci_sanitizer.wasm .
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

type request struct {
	ContractVersion string `json:"contract_version"`
	Tool            string `json:"tool"`
	Input           string `json:"input"`
}

type response struct {
	ContractVersion string `json:"contract_version"`
	Status          string `json:"status"`
	Output          string `json:"output"`
}

func main() {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		writeError("read_failed", "failed to read stdin: "+err.Error())
		return
	}

	var req request
	if err := json.Unmarshal(data, &req); err != nil {
		writeError("parse_failed", "failed to parse request: "+err.Error())
		return
	}

	var fields map[string]string
	if err := json.Unmarshal([]byte(req.Input), &fields); err != nil {
		writeError("input_parse_failed", "failed to parse input JSON: "+err.Error())
		return
	}

	sanitized := sanitize(fields)

	out, err := json.Marshal(sanitized)
	if err != nil {
		writeError("encode_failed", "failed to encode output: "+err.Error())
		return
	}

	resp := response{
		ContractVersion: "v1",
		Status:          "ok",
		Output:          string(out),
	}
	_ = json.NewEncoder(os.Stdout).Encode(resp)
}

func sanitize(fields map[string]string) map[string]string {
	result := make(map[string]string, len(fields))
	for k, v := range fields {
		key := strings.ToLower(k)
		switch {
		case key == "card_number" || key == "pan":
			result[k] = maskCardNumber(v)
		case key == "cvv" || key == "cvc" || key == "security_code":
			continue
		case key == "cardholder_name" || key == "cardholder":
			result[k] = "[REDACTED]"
		case key == "email":
			result[k] = redactEmail(v)
		case key == "phone" || key == "phone_number":
			result[k] = "[REDACTED]"
		default:
			result[k] = v
		}
	}
	return result
}

func maskCardNumber(pan string) string {
	digits := make([]byte, 0, len(pan))
	for i := 0; i < len(pan); i++ {
		if pan[i] >= '0' && pan[i] <= '9' {
			digits = append(digits, pan[i])
		}
	}
	if len(digits) < 4 {
		return "[INVALID_CARD]"
	}
	last4 := string(digits[len(digits)-4:])
	return fmt.Sprintf("**** **** **** %s", last4)
}

func redactEmail(email string) string {
	at := strings.LastIndex(email, "@")
	if at <= 0 {
		return "[REDACTED]"
	}
	return string(email[0]) + "***@" + email[at+1:]
}

func writeError(code, msg string) {
	resp := struct {
		ContractVersion string `json:"contract_version"`
		Status          string `json:"status"`
		Error           struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}{
		ContractVersion: "v1",
		Status:          "error",
	}
	resp.Error.Code = code
	resp.Error.Message = msg
	_ = json.NewEncoder(os.Stdout).Encode(resp)
}
