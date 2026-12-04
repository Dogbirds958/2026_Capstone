package phi

import (
	"strings"
	"testing"
)

// phone and email masking
func TestMaskPhoneAndEmail(t *testing.T) {
	masker := NewMasker()

	input := "연락처는 010-1234-5678이고 이메일은 patient@example.com입니다."

	result := masker.Mask(input)

	if strings.Contains(result.MaskedText, "010-1234-5678") {
		t.Error("phone number was not masked")
	}

	if strings.Contains(result.MaskedText, "patient@example.com") {
		t.Error("email was not masked")
	}

	if !strings.Contains(result.MaskedText, "[PHONE]") {
		t.Error("[PHONE] marker is missing")
	}

	if !strings.Contains(result.MaskedText, "[EMAIL]") {
		t.Error("[EMAIL] marker is missing")
	}
}

// name masking
func TestMaskContextName(t *testing.T) {
	masker := NewMasker()

	input := "환자명: 홍길동, 증상: 복통"

	result := masker.Mask(input)

	expected := "환자명: [NAME], 증상: 복통"

	if result.MaskedText != expected {
		t.Errorf(
			"expected: %s\nactual: %s",
			expected,
			result.MaskedText,
		)
	}
}

// patient id masking
func TestMaskPatientID(t *testing.T) {
	masker := NewMasker()

	input := "환자번호: P-20260727-001"

	result := masker.Mask(input)

	if strings.Contains(result.MaskedText, "P-20260727-001") {
		t.Error("patient id was not masked")
	}

	if !strings.Contains(result.MaskedText, "[PATIENT_ID]") {
		t.Error("[PATIENT_ID] marker is missing")
	}
}

// medical record id masking
func TestMaskMedicalRecordID(t *testing.T) {
	masker := NewMasker()

	input := "차트번호: MR-12345"

	result := masker.Mask(input)

	if strings.Contains(result.MaskedText, "MR-12345") {
		t.Error("medical record id was not masked")
	}

	if !strings.Contains(result.MaskedText, "[MEDICAL_RECORD_ID]") {
		t.Error("[MEDICAL_RECORD_ID] marker is missing")
	}
}

// valid ipv4 masking
func TestValidIPv4IsMasked(t *testing.T) {
	masker := NewMasker()

	input := "접속 IP는 192.168.0.10입니다."

	result := masker.Mask(input)

	if strings.Contains(result.MaskedText, "192.168.0.10") {
		t.Error("ipv4 was not masked")
	}

	if !strings.Contains(result.MaskedText, "[IP]") {
		t.Error("[IP] marker is missing")
	}
}

// invalid ipv4 check
func TestInvalidIPv4IsNotMasked(t *testing.T) {
	masker := NewMasker()

	input := "검사값은 999.999.999.999입니다."

	result := masker.Mask(input)

	if result.MaskedText != input {
		t.Errorf(
			"expected: %s\nactual: %s",
			input,
			result.MaskedText,
		)
	}
}

// medical terms check
func TestMedicalTermsRemain(t *testing.T) {
	masker := NewMasker()

	input := "환자는 고혈압과 당뇨병 진단을 받았습니다."

	result := masker.Mask(input)

	if result.MaskedText != input {
		t.Errorf(
			"expected: %s\nactual: %s",
			input,
			result.MaskedText,
		)
	}
}

// empty text check
func TestEmptyText(t *testing.T) {
	masker := NewMasker()

	result := masker.Mask("")

	if result.MaskedText != "" {
		t.Errorf(
			"expected empty text, got: %s",
			result.MaskedText,
		)
	}

	if len(result.Entities) != 0 {
		t.Errorf(
			"expected zero entities, got: %d",
			len(result.Entities),
		)
	}
}

func TestMaskEnglishNames(t *testing.T) {
	tests := []struct{ input, expected string }{
		{"patient: honggildong, phonenumber: 010-1234-5678", "patient: [NAME], phonenumber: [PHONE]"},
		{"patient name: John Doe, phone: 010-1234-5678", "patient name: [NAME], phone: [PHONE]"},
		{"guardian: Mary Jane", "guardian: [NAME]"},
	}
	for _, tt := range tests {
		result := NewMasker().Mask(tt.input)
		if result.MaskedText != tt.expected {
			t.Errorf("input: %q\nwant: %q\ngot: %q", tt.input, tt.expected, result.MaskedText)
		}
	}
}
