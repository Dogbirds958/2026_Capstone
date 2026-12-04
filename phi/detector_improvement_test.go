package phi

import "testing"

func TestPatientIDValueOnly(t *testing.T) {
	text := "Patient ID: P123456"

	entities := NewDetector().Detect(text)

	found := false

	for _, entity := range entities {
		if entity.Type != EntityPatientID {
			continue
		}

		value := text[entity.Start:entity.End]

		if value != "P123456" {
			t.Fatalf(
				"expected P123456, got %q",
				value,
			)
		}

		found = true
	}

	if !found {
		t.Fatal("patient ID not detected")
	}
}

func TestMedicalRecordIDValueOnly(t *testing.T) {
	text := "MRN: ABC12345"

	entities := NewDetector().Detect(text)

	found := false

	for _, entity := range entities {
		if entity.Type != EntityMedicalRecordID {
			continue
		}

		value := text[entity.Start:entity.End]

		if value != "ABC12345" {
			t.Fatalf(
				"expected ABC12345, got %q",
				value,
			)
		}

		found = true
	}

	if !found {
		t.Fatal("medical record ID not detected")
	}
}

func TestEnglishPHIDetection(t *testing.T) {
	text := "Patient John Smith visited a clinic on March 12, 2024. Call 555-123-4567."

	result := NewMasker().Mask(text)

	expected := "Patient [NAME] visited a clinic on [DATE]. Call [PHONE]."

	if result.MaskedText != expected {
		t.Fatalf(
			"expected %q, got %q",
			expected,
			result.MaskedText,
		)
	}
}
