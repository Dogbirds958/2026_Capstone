package phi

import (
	"net"
	"regexp"
	"sort"
)

// phi management
type patternDefinition struct {
	entityType EntityType
	regex      *regexp.Regexp
	confidence float64
}

// phi candidate detection
type Detector struct {
	patterns           []patternDefinition
	contextNamePattern *regexp.Regexp
}

// Detector
func NewDetector() *Detector {
	return &Detector{
		patterns: []patternDefinition{
			// email
			{
				entityType: EntityEmail,
				regex: regexp.MustCompile(
					`(?i)\b[A-Z0-9._%+\-]+@[A-Z0-9.\-]+\.[A-Z]{2,}\b`,
				),
				confidence: 0.99,
			},

			/* phonenumber ex:

			010-1234-5678
			01012345678
			02-123-4567
			031-123-4567
			+82-10-1234-5678
			*/
			{
				entityType: EntityPhone,
				regex: regexp.MustCompile(
					`\b(?:\+82[- ]?)?(?:0?1[016789]|0[2-6][1-5]?)[- ]?\d{3,4}[- ]?\d{4}\b`,
				),
				confidence: 0.96,
			},

			// resident registration number validation
			{
				entityType: EntityRRN,
				regex: regexp.MustCompile(
					`\b\d{6}[- ]?[1-8]\d{6}\b`,
				),
				confidence: 0.95,
			},

			// ipv4 check
			{
				entityType: EntityIP,
				regex: regexp.MustCompile(
					`\b(?:\d{1,3}\.){3}\d{1,3}\b`,
				),
				confidence: 0.90,
			},

			// Patient ID
			// ex :
			// patient num: P-12345
			// patient id: A20260727
			// patient id2: PT-001
			{
				entityType: EntityPatientID,
				regex: regexp.MustCompile(
					`(?i)(?:환자번호|환자\s*ID|patient\s*id)\s*[:：]?\s*[A-Z0-9][A-Z0-9\-]{2,29}`,
				),
				confidence: 0.94,
			},

			// Treatment number, chart number, reception number, medical record number
			{
				entityType: EntityMedicalRecordID,
				regex: regexp.MustCompile(
					`(?i)(?:차트번호|진료번호|접수번호|의무기록번호|MRN)\s*[:：]?\s*[A-Z0-9][A-Z0-9\-]{2,29}`,
				),
				confidence: 0.94,
			},
		},

		// Korean Name Detection
		// ex:
		// Patient Name: 홍길동
		// Guardian : 김영희
		// Attending physician: 박철수
		contextNamePattern: regexp.MustCompile(
			`(?:환자명|성명|이름|보호자|담당의|주치의)\s*[:：]?\s*([가-힣]{2,4})`,
		),
	}
}

// Detect PHI candidates in input strings
func (d *Detector) Detect(text string) []Entity {
	if text == "" {
		return []Entity{}
	}

	entities := make([]Entity, 0)

	// PHI detection
	for _, pattern := range d.patterns {
		matches := pattern.regex.FindAllStringIndex(text, -1)

		for _, match := range matches {
			if len(match) != 2 {
				continue
			}

			start := match[0]
			end := match[1]

			if start < 0 || end > len(text) || start >= end {
				continue
			}

			candidate := text[start:end]

			// IP validity check
			if pattern.entityType == EntityIP {
				if net.ParseIP(candidate) == nil {
					continue
				}
			}

			entities = append(entities, Entity{
				Type:       pattern.entityType,
				Start:      start,
				End:        end,
				Confidence: pattern.confidence,
				Source:     "regex",
			})
		}
	}

	// Context detection
	entities = append(
		entities,
		d.detectContextNames(text)...,
	)

	return removeOverlaps(entities)
}

// Detect only the name part
func (d *Detector) detectContextNames(text string) []Entity {
	matches := d.contextNamePattern.FindAllStringSubmatchIndex(text, -1)

	entities := make([]Entity, 0, len(matches))

	for _, match := range matches {
		if len(match) < 4 {
			continue
		}

		start := match[2]
		end := match[3]

		if start < 0 || end > len(text) || start >= end {
			continue
		}

		entities = append(entities, Entity{
			Type:       EntityName,
			Start:      start,
			End:        end,
			Confidence: 0.90,
			Source:     "context-regex",
		})
	}

	return entities
}

// removeOverlaps resolves overlapping entities.
//
// Resolution criteria:
// 1. Prioritize the entity with the earlier start position.
// 2. If start positions are identical, prioritize the longer entity.
// 3. In case of overlap, prioritize the entity with higher confidence.
func removeOverlaps(entities []Entity) []Entity {
	if len(entities) == 0 {
		return []Entity{}
	}

	sort.Slice(entities, func(i, j int) bool {
		if entities[i].Start == entities[j].Start {
			if entities[i].End == entities[j].End {
				return entities[i].Confidence > entities[j].Confidence
			}

			return entities[i].End > entities[j].End
		}

		return entities[i].Start < entities[j].Start
	})

	result := make([]Entity, 0, len(entities))

	for _, current := range entities {
		if len(result) == 0 {
			result = append(result, current)
			continue
		}

		lastIndex := len(result) - 1
		last := result[lastIndex]

		// does not overlap with the previous entity
		if current.Start >= last.End {
			result = append(result, current)
			continue
		}

		// overlap
		// replaced with the entity that has higher reliability.
		if current.Confidence > last.Confidence {
			result[lastIndex] = current
			continue
		}

		// wider range takes precedence.
		currentLength := current.End - current.Start
		lastLength := last.End - last.Start

		if current.Confidence == last.Confidence &&
			currentLength > lastLength {
			result[lastIndex] = current
		}
	}

	return result
}