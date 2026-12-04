package phi

import (
	"strings"
	"testing"
)

func TestMaskWithExtra(t *testing.T) {
	masker := NewMasker()

	text := "Patient John Smith visited the hospital."

	start := strings.Index(text, "John Smith")
	end := start + len("John Smith")

	aiEntities := []Entity{
		{
			Type:       EntityName,
			Start:      start,
			End:        end,
			Confidence: 0.95,
			Source:     "ai",
		},
	}

	result := masker.MaskWithExtra(text, aiEntities)

	expected := "Patient [NAME] visited the hospital."

	if result.MaskedText != expected {
		t.Fatalf(
			"expected: %s\nactual: %s",
			expected,
			result.MaskedText,
		)
	}
}

func TestMaskWithExtraUTF8(t *testing.T) {
	masker := NewMasker()

	text := "진료 내용: John Smith visited."

	start := strings.Index(text, "John Smith")
	end := start + len("John Smith")

	aiEntities := []Entity{
		{
			Type:       EntityName,
			Start:      start,
			End:        end,
			Confidence: 0.95,
			Source:     "ai",
		},
	}

	result := masker.MaskWithExtra(text, aiEntities)

	expected := "진료 내용: [NAME] visited."

	if result.MaskedText != expected {
		t.Fatalf(
			"expected: %s\nactual: %s",
			expected,
			result.MaskedText,
		)
	}
}
