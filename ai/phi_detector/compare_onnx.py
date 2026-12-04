import numpy as np
import torch
import onnxruntime as ort

from transformers import (
    AutoModelForTokenClassification,
    DistilBertTokenizerFast,
)

MODEL_DIR = "model-store/transformer-deid/distilbert"
ONNX_PATH = MODEL_DIR + "/model.onnx"

# CPU 메모리 및 스레드 사용 제한
torch.set_num_threads(2)

print("[1/4] Loading tokenizer and models...")

tokenizer = DistilBertTokenizerFast.from_pretrained(
    MODEL_DIR,
    local_files_only=True
)

pytorch_model = AutoModelForTokenClassification.from_pretrained(
    MODEL_DIR,
    local_files_only=True
)
pytorch_model.eval()

options = ort.SessionOptions()
options.intra_op_num_threads = 2
options.inter_op_num_threads = 1

onnx_session = ort.InferenceSession(
    ONNX_PATH,
    sess_options=options,
    providers=["CPUExecutionProvider"]
)

print("ONNX inputs:")
for item in onnx_session.get_inputs():
    print(" ", item.name, item.shape, item.type)

print("ONNX outputs:")
for item in onnx_session.get_outputs():
    print(" ", item.name, item.shape, item.type)


texts = [
    (
        "Patient John Smith visited Boston General Hospital "
        "on March 12, 2024. His phone number is 555-123-4567."
    ),
    (
        "Dr. Emily Wilson examined patient Robert Brown "
        "at Boston Medical Center on 04/15/2023."
    ),
]


for test_index, text in enumerate(texts, start=1):

    print()
    print("=" * 65)
    print(f"[TEST {test_index}]")
    print("=" * 65)

    inputs = tokenizer(
        text,
        return_tensors="pt",
        truncation=True,
        max_length=512
    )

    # PyTorch 추론
    with torch.inference_mode():
        torch_logits = pytorch_model(
            input_ids=inputs["input_ids"],
            attention_mask=inputs["attention_mask"]
        ).logits.numpy()

    # ONNX Runtime 추론
    onnx_inputs = {
        "input_ids": inputs["input_ids"].numpy().astype(np.int64),
        "attention_mask": inputs["attention_mask"].numpy().astype(np.int64),
    }

    onnx_logits = onnx_session.run(
        ["logits"],
        onnx_inputs
    )[0]

    # 결과 비교
    max_diff = np.max(
        np.abs(torch_logits - onnx_logits)
    )

    torch_predictions = np.argmax(
        torch_logits, axis=-1
    )

    onnx_predictions = np.argmax(
        onnx_logits, axis=-1
    )

    same_predictions = np.array_equal(
        torch_predictions,
        onnx_predictions
    )

    close_logits = np.allclose(
        torch_logits,
        onnx_logits,
        rtol=1e-3,
        atol=1e-4
    )

    print("PyTorch shape:", torch_logits.shape)
    print("ONNX shape:", onnx_logits.shape)
    print("Maximum difference:", max_diff)
    print("Logits close:", close_logits)
    print("Predictions identical:", same_predictions)

    tokens = tokenizer.convert_ids_to_tokens(
        inputs["input_ids"][0]
    )

    print()
    print("Detected PHI (ONNX):")

    found = False

    for token, label_id in zip(
        tokens,
        onnx_predictions[0]
    ):
        label = pytorch_model.config.id2label[
            int(label_id)
        ]

        if label != "O":
            print(f"  {token} -> {label}")
            found = True

    if not found:
        print("  No PHI detected")

    if not close_logits or not same_predictions:
        raise RuntimeError(
            f"PyTorch/ONNX comparison failed on test {test_index}"
        )

print()
print("================================")
print("PyTorch vs ONNX comparison PASS")
print("================================")
