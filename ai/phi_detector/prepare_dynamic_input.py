import json
import sys
from pathlib import Path

import numpy as np
from transformers import DistilBertTokenizerFast

MODEL_DIR = Path("model-store/transformer-deid/distilbert")

# 입력 데이터를 모델 저장소와 분리
OUTPUT_DIR = Path("build/phi-input")

MAX_TOKENS = 512


def main():
    text = sys.stdin.read().rstrip("\r\n")

    if not text.strip():
        raise ValueError("Input text is empty")

    OUTPUT_DIR.mkdir(parents=True, exist_ok=True)

    tokenizer = DistilBertTokenizerFast.from_pretrained(
        MODEL_DIR,
        local_files_only=True
    )

    # 먼저 전체 토큰 수 검사
    encoded = tokenizer(
        text,
        return_offsets_mapping=True,
        truncation=False
    )

    if len(encoded["input_ids"]) > MAX_TOKENS:
        raise ValueError(
            "Input exceeds 512 tokens; "
            "chunking is not implemented yet"
        )

    input_ids = np.asarray(
        [encoded["input_ids"]],
        dtype=np.int64
    )

    attention_mask = np.asarray(
        [encoded["attention_mask"]],
        dtype=np.int64
    )

    offsets = encoded["offset_mapping"]

    # C++ 추론기 입력
    input_ids.tofile(
        OUTPUT_DIR / "input_ids.bin"
    )

    attention_mask.tofile(
        OUTPUT_DIR / "attention_mask.bin"
    )

    # 원문 문자 위치를 Go UTF-8 바이트 위치로 변환
    byte_offsets = []

    for start, end in offsets:
        byte_start = len(
            text[:start].encode("utf-8")
        )

        byte_end = len(
            text[:end].encode("utf-8")
        )

        byte_offsets.append([byte_start, byte_end])

    metadata = {
        "sequence_length": int(input_ids.shape[1]),
        "offsets": byte_offsets,
    }

    (OUTPUT_DIR / "offsets.json").write_text(
        json.dumps(metadata, indent=2),
        encoding="utf-8"
    )

    print("Input preparation success")
    print("Sequence length:", input_ids.shape[1])
    print("Input directory:", OUTPUT_DIR)


if __name__ == "__main__":
    main()
