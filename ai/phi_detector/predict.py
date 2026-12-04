import argparse
import json

import torch

from transformers import (
    AutoModelForTokenClassification,
    DistilBertTokenizerFast,
)

MODEL_PATH = "model-store/transformer-deid/distilbert"


def load_model():
    tokenizer = DistilBertTokenizerFast.from_pretrained(
        MODEL_PATH,
        local_files_only=True,
    )

    model = AutoModelForTokenClassification.from_pretrained(
        MODEL_PATH,
        local_files_only=True,
    )

    model.eval()

    return tokenizer, model


def detect_phi(text, tokenizer, model):

    # 원문 기준 문자 위치를 함께 반환한다.
    inputs = tokenizer(
        text,
        return_tensors="pt",
        return_offsets_mapping=True,
        truncation=True,
        max_length=512,
    )

    offsets = inputs.pop("offset_mapping")[0].tolist()

    with torch.inference_mode():
        outputs = model(**inputs)

    probabilities = torch.softmax(outputs.logits, dim=-1)[0]

    predictions = torch.argmax(probabilities, dim=-1)

    entities = []

    for index, label_id in enumerate(predictions.tolist()):

        label = model.config.id2label[label_id]

        start, end = offsets[index]

        if label == "O" or start == end:
            continue

        confidence = float(
            probabilities[index, label_id].item()
        )

        # 동일 라벨이 연속된 토큰은 하나의 개체로 합친다.
        if (
            entities
            and entities[-1]["type"] == label
            and text[entities[-1]["end"]:start].strip() == ""
        ):
            entities[-1]["end"] = end
            entities[-1]["text"] = text[
                entities[-1]["start"]:end
            ]
            entities[-1]["confidence"] = min(
                entities[-1]["confidence"],
                confidence,
            )

        else:
            entities.append({
                "type": label,
                "text": text[start:end],
                "start": start,
                "end": end,
                "confidence": confidence,
            })

    return entities


def main():

    parser = argparse.ArgumentParser()

    parser.add_argument(
        "--text",
        default=(
            "Patient John Smith visited Boston General Hospital "
            "on March 12, 2024. "
            "His phone number is 555-123-4567."
        ),
    )

    args = parser.parse_args()

    tokenizer, model = load_model()

    entities = detect_phi(
        args.text,
        tokenizer,
        model,
    )

    result = {
        "model": "transformer-deid-distilbert",
        "text": args.text,
        "entities": entities,
    }

    print(
        json.dumps(
            result,
            indent=2,
            ensure_ascii=False,
        )
    )


if __name__ == "__main__":
    main()
