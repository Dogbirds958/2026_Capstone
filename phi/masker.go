package phi

import (
	"sort"
	"unicode/utf8"
)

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

// MaskWithExtra merges the existing rule-based PHI detections
// with additional entities, such as AI predictions.
//
// Entity positions must use UTF-8 BYTE offsets.
func (m *Masker) MaskWithExtra(text string, extra []Entity) MaskResult {
	if text == "" {
		return MaskResult{
			MaskedText: "",
			Entities:   []Entity{},
		}
	}

	// 기존 정규식 및 문맥 기반 탐지 결과
	entities := m.detector.Detect(text)

	// 외부 AI 탐지 결과 검증 후 추가
	for _, entity := range extra {
		if entity.Start < 0 ||
			entity.End > len(text) ||
			entity.Start >= entity.End {
			continue
		}

		// UTF-8 문자 중간에서 잘리지 않도록 검사
		if !utf8.RuneStart(text[entity.Start]) {
			continue
		}

		if entity.End < len(text) &&
			!utf8.RuneStart(text[entity.End]) {
			continue
		}

		// 현재 Go 마스킹 시스템에서 지원하는 라벨만 허용
		switch entity.Type {
		case EntityName,
			EntityPhone,
			EntityEmail,
			EntityRRN,
			EntityIP,
			EntityPatientID,
			EntityMedicalRecordID,
			EntityAge,
			EntityDate,
			EntityLocation,
			EntityProfession:
			// 허용
		default:
			continue
		}

		if entity.Source == "" {
			entity.Source = "ai"
		}

		entities = append(entities, entity)
	}

	// 기존 중복 및 겹침 처리 활용
	entities = mergeMaskRanges(entities)

	// 뒤에서부터 치환하여 인덱스 유지
	descending := make([]Entity, len(entities))
	copy(descending, entities)

	sort.Slice(descending, func(i, j int) bool {
		return descending[i].Start > descending[j].Start
	})

	maskedText := text

	for _, entity := range descending {
		replacement := "[" + string(entity.Type) + "]"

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
