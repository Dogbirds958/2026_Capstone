package main

import (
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

type ExpectedEntity struct {
	Text string `json:"text"`
	Type string `json:"type"`
}

type TestCase struct {
	Text     string           `json:"text"`
	Entities []ExpectedEntity `json:"entities"`
}

type AIResponse struct {
	Entities []phi.Entity `json:"entities"`
}

type Score struct {
	TP int
	FP int
	FN int
}

func (s *Score) Add(expected, predicted []string) {
	remaining := make(map[string]int)

	for _, key := range expected {
		remaining[key]++
	}

	for _, key := range predicted {
		if remaining[key] > 0 {
			s.TP++
			remaining[key]--
		} else {
			s.FP++
		}
	}

	for _, count := range remaining {
		s.FN += count
	}
}

func (s Score) Print(title string) {
	precision := 0.0
	recall := 0.0

	if s.TP+s.FP > 0 {
		precision = float64(s.TP) / float64(s.TP+s.FP)
	}

	if s.TP+s.FN > 0 {
		recall = float64(s.TP) / float64(s.TP+s.FN)
	}

	f1 := 0.0

	if precision+recall > 0 {
		f1 = 2 * precision * recall / (precision + recall)
	}

	fmt.Println()
	fmt.Println("================================")
	fmt.Println(title)
	fmt.Println("================================")
	fmt.Printf("TP: %d\n", s.TP)
	fmt.Printf("FP: %d\n", s.FP)
	fmt.Printf("FN: %d\n", s.FN)
	fmt.Printf("Precision: %.4f\n", precision)
	fmt.Printf("Recall:    %.4f\n", recall)
	fmt.Printf("F1 Score:  %.4f\n", f1)
}

func normalizeType(t string) string {
	switch t {
	case "CONTACT":
		return "PHONE"
	case "ID":
		return "PATIENT_ID"
	default:
		return t
	}
}

func entityKey(start, end int, typ string) string {
	return fmt.Sprintf(
		"%d:%d:%s",
		start,
		end,
		typ,
	)
}

// 테스트 데이터의 PHI 문자열은 각 문장에 한 번만 등장한다고 가정한다.
func expectedKeys(sample TestCase) ([]string, error) {
	keys := make([]string, 0, len(sample.Entities))

	for _, expected := range sample.Entities {
		start := strings.Index(sample.Text, expected.Text)

		if start < 0 {
			return nil, fmt.Errorf(
				"expected PHI not found in test text",
			)
		}

		if strings.Count(sample.Text, expected.Text) != 1 {
			return nil, fmt.Errorf(
				"expected PHI must appear exactly once",
			)
		}

		end := start + len(expected.Text)

		keys = append(keys, entityKey(
			start,
			end,
			normalizeType(expected.Type),
		))
	}

	return keys, nil
}

func predictedKeys(entities []phi.Entity) []string {
	keys := make([]string, 0, len(entities))

	for _, entity := range entities {
		keys = append(keys, entityKey(
			entity.Start,
			entity.End,
			normalizeType(string(entity.Type)),
		))
	}

	return keys
}

func detectAI(root, text string) ([]phi.Entity, error) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		90*time.Second,
	)
	defer cancel()

	python := filepath.Join(
		root,
		".venv-phi-ai",
		"bin",
		"python",
	)

	bridge := filepath.Join(
		root,
		"ai",
		"phi_detector",
		"bridge.py",
	)

	cmd := exec.CommandContext(ctx, python, bridge)
	cmd.Dir = root
	cmd.Stdin = strings.NewReader(text)

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf(
				"AI inference timeout: %w",
				ctx.Err(),
			)
		}
		return nil, fmt.Errorf(
			"AI inference failed: %w; %s",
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
			"parse AI output: %w",
			err,
		)
	}

	return response.Entities, nil
}

func main() {
	root, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	datasetPath := filepath.Join(
		root,
		"tests",
		"phi_ai",
		"evaluation.json",
	)

	data, err := os.ReadFile(datasetPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	var dataset []TestCase

	if err := json.Unmarshal(data, &dataset); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	masker := phi.NewMasker()

	var goScore Score
	var combinedScore Score

	fmt.Println("PHI Detection Evaluation")
	fmt.Println("Dataset size:", len(dataset))

	for i, sample := range dataset {
		expected, err := expectedKeys(sample)
		if err != nil {
			fmt.Fprintln(
				os.Stderr,
				"test data error:",
				err,
			)
			os.Exit(1)
		}

		// Go 단독 평가
		goResult := masker.Mask(sample.Text)

		goKeys := predictedKeys(goResult.Entities)

		var goSample Score
		goSample.Add(expected, goKeys)

		goScore.TP += goSample.TP
		goScore.FP += goSample.FP
		goScore.FN += goSample.FN

		// AI 탐지
		aiEntities, err := detectAI(root, sample.Text)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		// AI + Go 통합 평가
		combinedResult := masker.MaskWithExtra(
			sample.Text,
			aiEntities,
		)

		combinedKeys := predictedKeys(
			combinedResult.Entities,
		)

		var combinedSample Score
		combinedSample.Add(expected, combinedKeys)

		combinedScore.TP += combinedSample.TP
		combinedScore.FP += combinedSample.FP
		combinedScore.FN += combinedSample.FN

		fmt.Printf(
			"[TEST %02d] Go TP=%d FP=%d FN=%d | "+
				"Combined TP=%d FP=%d FN=%d\n",
			i+1,
			goSample.TP,
			goSample.FP,
			goSample.FN,
			combinedSample.TP,
			combinedSample.FP,
			combinedSample.FN,
		)
	}

	goScore.Print("Go Rule-Based")
	combinedScore.Print("AI + Go Combined")
}
