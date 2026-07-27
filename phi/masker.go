package phi

import "sort"

// masking result
type MaskResult struct {
	MaskedText string   `json:"masked_text"`
	Entities   []Entity `json:"entities"`
}

// phi masking
type Masker struct {
	detector *Detector
}

// create masker
func NewMasker() *Masker {
	return &Masker{
		detector: NewDetector(),
	}
}

// detect and mask phi
func (m *Masker) Mask(text string) MaskResult {
	if text == "" {
		return MaskResult{
			MaskedText: "",
			Entities:   []Entity{},
		}
	}

	entities := m.detector.Detect(text)

	if len(entities) == 0 {
		return MaskResult{
			MaskedText: text,
			Entities:   []Entity{},
		}
	}

	// copy entity list
	descending := make([]Entity, len(entities))
	copy(descending, entities)

	// sort from back to front
	sort.Slice(descending, func(i, j int) bool {
		return descending[i].Start > descending[j].Start
	})

	maskedText := text

	for _, entity := range descending {
		// invalid range check
		if entity.Start < 0 ||
			entity.End > len(text) ||
			entity.Start >= entity.End {
			continue
		}

		replacement := "[" + string(entity.Type) + "]"

		// replace phi
		maskedText =
			maskedText[:entity.Start] +
				replacement +
				maskedText[entity.End:]
	}

	return MaskResult{
		MaskedText: maskedText,
		Entities:   entities,
	}
}