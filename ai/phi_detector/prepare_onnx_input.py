from pathlib import Path
import json

import numpy as np
from transformers import DistilBertTokenizerFast

MODEL_DIR = Path("model-store/transformer-deid/distilbert")

TEXT = (
    "Patient John Smith visited Boston General Hospital "
    "on March 12, 2024. "
    "His phone number is 555-123-4567."
)

tokenizer = DistilBertTokenizerFast.from_pretrained(
    MODEL_DIR,
    local_files_only=True
)

encoded = tokenizer(
    TEXT,
    return_tensors="np",
    return_offsets_mapping=True,
    truncation=True,
    max_length=512
)

input_ids = np.asarray(
    encoded["input_ids"],
    dtype=np.int64
)

attention_mask = np.asarray(
    encoded["attention_mask"],
    dtype=np.int64
)

offsets = encoded["offset_mapping"][0].tolist()

input_ids.tofile(MODEL_DIR / "test_input_ids.bin")
attention_mask.tofile(MODEL_DIR / "test_attention_mask.bin")

# 테스트용 원문 위치 정보.
# 컨테이너에는 나중에 이 파일을 전달하지 않을 예정.
metadata = {
    "sequence_length": int(input_ids.shape[1]),
    "tokens": tokenizer.convert_ids_to_tokens(input_ids[0]),
    "offsets": offsets,
}

(MODEL_DIR / "test_metadata.json").write_text(
    json.dumps(metadata, indent=2),
    encoding="utf-8"
)

print("================================")
print("ONNX Input Preparation SUCCESS")
print("================================")
print("Sequence length:", input_ids.shape[1])
print("Input IDs shape:", input_ids.shape)
print("Attention mask shape:", attention_mask.shape)
print("================================")
