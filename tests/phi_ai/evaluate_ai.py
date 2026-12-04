import json
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "ai" / "phi_detector"))

from predict import load_model, detect_phi


DATASET = ROOT / "tests" / "phi_ai" / "evaluation.json"


def normalize_type(label):
    if label in ("PHONE", "EMAIL"):
        return "CONTACT"

    if label in ("PATIENT_ID", "MEDICAL_RECORD_ID", "RRN"):
        return "ID"

    return label


def main():
    dataset = json.loads(DATASET.read_text(encoding="utf-8"))

    tokenizer, model = load_model()

    tp = 0
    fp = 0
    fn = 0

    print("===================================")
    print(" DistilBERT PHI Evaluation")
    print("===================================")

    for index, sample in enumerate(dataset, start=1):
        text = sample["text"]
        expected = sample["entities"]

        predicted = detect_phi(text, tokenizer, model)

        # 동일한 (텍스트, 유형)이 여러 번 등장할 수 있으므로
        # 개별 엔티티를 순서대로 일대일 매칭한다.
        unmatched_expected = [
            {
                "text": e["text"],
                "type": normalize_type(e["type"])
            }
            for e in expected
        ]

        sample_tp = 0
        sample_fp = 0

        for p in predicted:
            key = {
                "text": p["text"],
                "type": normalize_type(p["type"])
            }

            if key in unmatched_expected:
                unmatched_expected.remove(key)
                sample_tp += 1
            else:
                sample_fp += 1

        sample_fn = len(unmatched_expected)

        tp += sample_tp
        fp += sample_fp
        fn += sample_fn

        print(f"\n[TEST {index}]")
        print("Expected:", expected)
        print("Predicted:", predicted)
        print(
            f"TP={sample_tp}, FP={sample_fp}, FN={sample_fn}"
        )

    precision = tp / (tp + fp) if tp + fp else 0
    recall = tp / (tp + fn) if tp + fn else 0

    f1 = (
        2 * precision * recall / (precision + recall)
        if precision + recall else 0
    )

    print("\n===================================")
    print("Evaluation Result")
    print("===================================")

    print("True Positives :", tp)
    print("False Positives:", fp)
    print("False Negatives:", fn)

    print(f"Precision: {precision:.4f}")
    print(f"Recall:    {recall:.4f}")
    print(f"F1 Score:  {f1:.4f}")

    print("===================================")


if __name__ == "__main__":
    main()
