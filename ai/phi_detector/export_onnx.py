from pathlib import Path

import torch
import onnx

from transformers import (
    AutoModelForTokenClassification,
    DistilBertTokenizerFast,
)

MODEL_DIR = Path("model-store/transformer-deid/distilbert")
OUTPUT_PATH = MODEL_DIR / "model.onnx"


class ONNXWrapper(torch.nn.Module):
    def __init__(self, model):
        super().__init__()
        self.model = model

    def forward(self, input_ids, attention_mask):
        outputs = self.model(
            input_ids=input_ids,
            attention_mask=attention_mask,
        )
        return outputs.logits


def main():
    print("[1/4] Loading DistilBERT...")

    tokenizer = DistilBertTokenizerFast.from_pretrained(
        MODEL_DIR,
        local_files_only=True,
    )

    model = AutoModelForTokenClassification.from_pretrained(
        MODEL_DIR,
        local_files_only=True,
    )

    model.eval()
    wrapper = ONNXWrapper(model).eval()

    print("[2/4] Preparing input...")

    sample = tokenizer(
        "Patient John Smith visited Boston.",
        return_tensors="pt",
    )

    print("[3/4] Exporting ONNX...")

    with torch.inference_mode():
        torch.onnx.export(
            wrapper,
            (
                sample["input_ids"],
                sample["attention_mask"],
            ),
            str(OUTPUT_PATH),
            input_names=[
                "input_ids",
                "attention_mask",
            ],
            output_names=["logits"],
            dynamic_axes={
                "input_ids": {0: "batch", 1: "sequence"},
                "attention_mask": {0: "batch", 1: "sequence"},
                "logits": {0: "batch", 1: "sequence"},
            },
            opset_version=17,
            do_constant_folding=True,
        )

    print("[4/4] Validating ONNX...")

    onnx_model = onnx.load(
        str(OUTPUT_PATH),
        load_external_data=True,
    )

    onnx.checker.check_model(onnx_model)

    print("================================")
    print("ONNX Export SUCCESS")
    print("Model:", OUTPUT_PATH)
    print("Size:", OUTPUT_PATH.stat().st_size, "bytes")
    print("================================")


if __name__ == "__main__":
    main()
