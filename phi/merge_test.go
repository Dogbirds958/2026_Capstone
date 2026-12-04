package phi

import (
	"strings"
	"testing"
)

func TestMergeMaskRanges(t *testing.T) {
	text := "John Smith visited the hospital."

	entities := []Entity{
		{
			Type:       EntityName,
			Start:      0,
			End:        4,
			Confidence: 0.90,
			Source:     "regex",
		},
		{
			Type:       EntityName,
			Start:      0,
			End:        10,
			Confidence: 0.85,
			Source:     "ai",
		},
	}

	merged := mergeMaskRanges(entities)

	if len(merged) != 1 {
		t.Fatalf("expected 1 entity, got %d", len(merged))
	}

	if merged[0].Start != 0 || merged[0].End != 10 {
		t.Fatalf("unexpected merged range: %+v", merged[0])
	}

	masker := NewMasker()
	result := masker.MaskWithExtra(text, entities)

	if strings.Contains(result.MaskedText, "John") ||
		strings.Contains(result.MaskedText, "Smith") {
		t.Fatalf("PHI remained: %s", result.MaskedText)
	}

	if result.MaskedText != "[NAME] visited the hospital." {
		t.Fatalf("unexpected result: %s", result.MaskedText)
	}
}

func TestMergeDifferentPHITypes(t *testing.T) {
	entities := []Entity{
		{
			Type:       EntityName,
			Start:      0,
			End:        8,
			Confidence: 0.90,
			Source:     "regex",
		},
		{
			Type:       EntityPhone,
			Start:      5,
			End:        12,
			Confidence: 0.95,
			Source:     "ai",
		},
	}

	merged := mergeMaskRanges(entities)

	if len(merged) != 1 {
		t.Fatalf("expected 1 merged entity, got %d", len(merged))
	}

	if merged[0].Start != 0 || merged[0].End != 12 {
		t.Fatalf("unexpected range: %+v", merged[0])
	}

	if merged[0].Type != EntityType("PHI") {
		t.Fatalf("expected PHI type, got %s", merged[0].Type)
	}
}
