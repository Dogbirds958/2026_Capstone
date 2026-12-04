import torch

from transformers import (
    AutoModelForTokenClassification,
    DistilBertTokenizerFast,
)

MODEL_PATH = "model-store/transformer-deid/distilbert"

TEXT = (
    "Patient John Smith visited Boston General Hospital "
    "on March 12, 2024. "
    "His phone number is 555-123-4567."
)

tokenizer = DistilBertTokenizerFast.from_pretrained(
    MODEL_PATH,
    local_files_only=True,
)

model = AutoModelForTokenClassification.from_pretrained(
    MODEL_PATH,
    local_files_only=True,
)

model.eval()

inputs = tokenizer(
    TEXT,
    return_tensors="pt",
    return_offsets_mapping=True,
)

offsets = inputs.pop("offset_mapping")[0].tolist()

with torch.inference_mode():
    outputs = model(**inputs)

probabilities = torch.softmax(outputs.logits, dim=-1)[0]

predictions = torch.argmax(probabilities, dim=-1)

tokens = tokenizer.convert_ids_to_tokens(
    inputs["input_ids"][0]
)

print("=" * 85)
print("TOKEN-LEVEL PHI DETECTION DEBUG")
print("=" * 85)

print(
    f"{'TOKEN':<20}"
    f"{'TEXT':<25}"
    f"{'LABEL':<15}"
    f"{'CONFIDENCE':<12}"
)

print("-" * 85)

for i, token in enumerate(tokens):

    start, end = offsets[i]

    if start == end:
        continue

    label_id = predictions[i].item()

    label = model.config.id2label[label_id]

    confidence = probabilities[i, label_id].item()

    original_text = TEXT[start:end]

    print(
        f"{token:<20}"
        f"{original_text:<25}"
        f"{label:<15}"
        f"{confidence:.4f}"
    )

print("=" * 85)
