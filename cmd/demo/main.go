package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"mycontainer/phi"
)

// Demonstrates PHI masking before crossing the container boundary.
// This is a transport demonstration, not a guarantee of full de-identification.
func main() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	fmt.Println("=== Step 2: PHI -> isolated container (stdin echo) ===")
	fmt.Println("Enter fictional patient text. Blank line exits.")
	masker := phi.NewMasker()
	for {
		fmt.Print("patient> ")
		if !scanner.Scan() {
			break
		}
		original := scanner.Text()
		if strings.TrimSpace(original) == "" {
			break
		}
		masked := masker.Mask(original)
		fmt.Printf("[1/3] Detected %d PHI entities\n", len(masked.Entities))
		if len(masked.Entities) == 0 {
			fmt.Fprintln(os.Stderr, "[BLOCKED] No supported PHI pattern was detected; not forwarding this text.")
			continue
		}
		fmt.Println("[2/3] Masked payload:", masked.MaskedText)
		if strings.Contains(masked.MaskedText, original) {
			fmt.Fprintln(os.Stderr, "[BLOCKED] Unchanged input; not forwarding.")
			continue
		}
		received, err := runContainer(masked.MaskedText)
		if err != nil {
			fmt.Fprintln(os.Stderr, "[FAIL] Container handoff:", err)
			continue
		}
		if received != masked.MaskedText {
			fmt.Fprintln(os.Stderr, "[FAIL] Container output differs from masked input")
			continue
		}
		fmt.Println("[3/3] [PASS] Container received exactly the masked text:", received)
		fmt.Println("[NOTE] This verifies transport, not AI inference or complete PHI removal.")
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "input error:", err)
		os.Exit(1)
	}
}

func runContainer(masked string) (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	runtime := filepath.Join(cwd, "bin", "capstone-runtime")
	if _, err := os.Stat(runtime); err != nil {
		return "", fmt.Errorf("runtime binary missing (run: go build -o bin/capstone-runtime .): %w", err)
	}
	config := filepath.Join(cwd, "config.demo.json")
	if _, err := os.Stat(config); err != nil {
		return "", fmt.Errorf("demo config missing: %w", err)
	}
	cmd := exec.Command(runtime)
	cmd.Dir = cwd
	// Supply only masked text to the container. Never pass original text in argv or env.
	cmd.Stdin = strings.NewReader(masked)
	cmd.Env = append(os.Environ(), "MINI_CONTAINER_CONFIG="+config, "MINI_CONTAINER_RAW_OUTPUT=1")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	start := time.Now()
	if err := cmd.Run(); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return "", fmt.Errorf("runtime unavailable: %w", err)
		}
		return "", fmt.Errorf("runtime failed: %w; diagnostic: %s", err, strings.TrimSpace(stderr.String()))
	}
	// cat emits exactly its stdin bytes; do not trim or modify the result.
	if stdout.Len() == 0 {
		return "", fmt.Errorf("container returned empty output after %s", time.Since(start))
	}
	return stdout.String(), nil
}
