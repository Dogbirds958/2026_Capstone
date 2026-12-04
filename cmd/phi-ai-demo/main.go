package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"mycontainer/phi"
)

type AIResponse struct {
	Entities []phi.Entity `json:"entities"`
}

const (
	maxInputBytes = 1024 * 1024
	aiTimeout     = 120 * time.Second
)

func main() {
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Working directory error:", err)
		os.Exit(1)
	}

	pythonPath := filepath.Join(
		cwd, ".venv-phi-ai", "bin", "python",
	)

	bridgePath := filepath.Join(
		cwd, "ai", "phi_detector", "bridge.py",
	)

	if _, err := os.Stat(pythonPath); err != nil {
		fmt.Fprintln(os.Stderr, "Python not found:", pythonPath)
		os.Exit(1)
	}

	if _, err := os.Stat(bridgePath); err != nil {
		fmt.Fprintln(os.Stderr, "AI bridge not found:", bridgePath)
		os.Exit(1)
	}

	masker := phi.NewMasker()

	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 4096), maxInputBytes)

	fmt.Println("======================================")
	fmt.Println(" PHI + AI Realtime Masking")
	fmt.Println("======================================")
	fmt.Println("의료 텍스트를 입력하세요.")
	fmt.Println("종료하려면 exit 입력")

	for {
		fmt.Print("\npatient> ")

		if !scanner.Scan() {
			break
		}

		text := scanner.Text()
		text = strings.TrimSpace(text)

		if text == "" {
			continue
		}

		if strings.EqualFold(text, "exit") {
			break
		}

		fmt.Println()
		fmt.Println("[1/3] Running DistilBERT PHI detector...")

		aiEntities, err := detectAI(
			cwd,
			pythonPath,
			bridgePath,
			text,
		)

		if err != nil {
			fmt.Fprintln(os.Stderr, "[ERROR] AI inference:", err)
			fmt.Println("[BLOCKED] AI detection failed; no masked result produced.")
			continue
		}

		fmt.Printf(
			"[AI] Detected entities: %d\n",
			len(aiEntities),
		)

		fmt.Println("[2/3] Merging PHI detection results...")

		result := masker.MaskWithExtra(
			text,
			aiEntities,
		)

		fmt.Printf(
			"[Go] Total detected entities: %d\n",
			len(result.Entities),
		)

		fmt.Println("[3/3] Masking result")

		fmt.Println()
		fmt.Println("Masked:", result.MaskedText)

		fmt.Println()
		fmt.Println("Detected PHI:")

		if len(result.Entities) == 0 {
			fmt.Println("  No supported PHI patterns detected.")
			fmt.Println("  [WARNING] This does not mean the input is de-identified.")
		} else {
			for _, entity := range result.Entities {
				fmt.Printf(
					"  Type=%s Source=%s Confidence=%.4f\n",
					entity.Type,
					entity.Source,
					entity.Confidence,
				)
			}
		}

		fmt.Println("--------------------------------------")
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "Input error:", err)
		os.Exit(1)
	}

	fmt.Println("\n프로그램 종료")
}

func detectAI(
	cwd string,
	pythonPath string,
	bridgePath string,
	text string,
) ([]phi.Entity, error) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		aiTimeout,
	)
	defer cancel()

	cmd := exec.CommandContext(
		ctx,
		pythonPath,
		bridgePath,
	)

	cmd.Dir = cwd
	cmd.Stdin = strings.NewReader(text)

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf(
				"AI timeout: %w", ctx.Err(),
			)
		}
		return nil, fmt.Errorf(
			"AI process failed: %w; %s",
			err,
			strings.TrimSpace(stderr.String()),
		)
	}

	var response AIResponse

	if err := json.Unmarshal(
		stdout.Bytes(),
		&response,
	); err != nil {
		return nil, fmt.Errorf(
			"invalid AI JSON: %w",
			err,
		)
	}

	return response.Entities, nil
}
