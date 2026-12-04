import argparse
import json

import torch
from transformers import (
    AutoModelForTokenClassification,
    DistilBertTokenizerFast,
)

MODEL_PATH = "model-store/transformer-deid/distilbert"


def detect(text):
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
        text,
        return_tensors="pt",
        return_offsets_mapping=True,
        truncation=True,
        max_length=512,
    )

    encoding = inputs.encodings[0]
    word_ids = encoding.word_ids
    offsets = inputs.pop("offset_mapping")[0].tolist()

    with torch.inference_mode():
        logits = model(**inputs).logits[0]

    probabilities = torch.softmax(logits, dim=-1)
    predictions = probabilities.argmax(dim=-1).tolist()

    words = []
    previous_word_id = None

    for i, word_id in enumerate(word_ids):
        if word_id is None or word_id == previous_word_id:
            continue

        previous_word_id = word_id

        label_id = predictions[i]
        label = model.config.id2label[label_id]

        word_span = encoding.word_to_chars(word_id)

        start, end = word_span
        words.append({
            "text": text[start:end],
            "type": label,
            "start": start,
            "end": end,
            "confidence": round(
                probabilities[i, label_id].item(), 4
            ),
        })

    return words


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--text", required=True)
    args = parser.parse_args()

    words = detect(args.text)

    print(json.dumps({
        "text": args.text,
        "words": words,
        "entities": [
            word for word in words
            if word["type"] != "O"
        ],
    }, indent=2, ensure_ascii=False))
