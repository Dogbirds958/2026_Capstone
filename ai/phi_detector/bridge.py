import json
import re
import sys

from predict import load_model, detect_phi


# 개인정보 항목명을 NAME으로 오탐하는 경우 제외
FIELD_LABELS = {
    "주민등록번호",
    "환자번호",
    "의무기록번호",
    "차트번호",
    "연락처",
    "전화번호",
    "환자명",
    "성명",
    "이름",
}


def convert_to_go_entities(text, ai_entities):
    result = []

    for entity in ai_entities:
        label = entity["type"]
        value = entity["text"]

        start = entity["start"]
        end = entity["end"]

        # 1. 위치 검증
        if not (0 <= start < end <= len(text)):
            continue

        # 2. 원문과 탐지 문자열 비교
        if text[start:end] != value:
            continue

        # 3. NAME 오탐 필터링
        if label == "NAME":
            if value.strip() in FIELD_LABELS:
                continue

        # 4. Go PHI 유형으로 변환
        if label in (
            "NAME",
            "AGE",
            "DATE",
            "LOCATION",
            "PROFESSION",
        ):
            go_type = label

        elif label == "CONTACT":
            if re.fullmatch(
                r"[^@\s]+@[^@\s]+\.[^@\s]+",
                value,
            ):
                go_type = "EMAIL"

            elif re.fullmatch(
                r"\+?[\d()\-\s]{7,20}",
                value,
            ):
                go_type = "PHONE"

            else:
                continue

        elif label == "ID":
            # 주민등록번호
            if re.fullmatch(
                r"\d{6}[- ]?[1-8]\d{6}",
                value,
            ):
                go_type = "RRN"

            # 환자 ID
            elif re.search(
                r"(?:Patient\s*ID|환자\s*ID|환자번호)"
                r"\s*[:：]?\s*$",
                text[:start],
                flags=re.IGNORECASE,
            ):
                go_type = "PATIENT_ID"

            # 의료기록번호
            elif re.search(
                r"(?:MRN|Medical\s*Record\s*ID|"
                r"의무기록번호|차트번호)"
                r"\s*[:：]?\s*$",
                text[:start],
                flags=re.IGNORECASE,
            ):
                go_type = "MEDICAL_RECORD_ID"

            else:
                continue

        else:
            continue

        # 5. Python 문자 위치 → Go UTF-8 바이트 위치
        byte_start = len(text[:start].encode("utf-8"))
        byte_end = len(text[:end].encode("utf-8"))

        # 6. Go 마스킹 엔티티 생성
        result.append({
            "type": go_type,
            "start": byte_start,
            "end": byte_end,
            "confidence": entity["confidence"],
            "source": "ai-distilbert",
        })

    return result


def main():
    text = sys.stdin.read()

    tokenizer, model = load_model()

    ai_entities = detect_phi(
        text,
        tokenizer,
        model,
    )

    go_entities = convert_to_go_entities(
        text,
        ai_entities,
    )

    # 원문 개인정보는 JSON에 포함하지 않음
    print(
        json.dumps(
            {"entities": go_entities},
            ensure_ascii=False,
        )
    )


if __name__ == "__main__":
    main()
