from pathlib import Path

import joblib
import numpy as np
import pandas as pd
from sklearn.ensemble import RandomForestClassifier
from sklearn.metrics import classification_report, roc_auc_score
from sklearn.model_selection import train_test_split

from features import RISK_FEATURES

MODEL_DIR = Path(__file__).parent / "models"
MODEL_PATH = MODEL_DIR / "risk_model.joblib"


def generate_training_data(n_samples: int = 4000, seed: int = 42) -> tuple[pd.DataFrame, np.ndarray]:
    """Generate realistic service-health window examples for bootstrapping."""
    rng = np.random.default_rng(seed)
    rows = []
    labels = []

    for _ in range(n_samples):
        # 35% failing/degrading, 65% healthy/noisy
        scenario = rng.choice(["healthy", "noisy", "degrading", "failing"], p=[0.45, 0.20, 0.20, 0.15])

        if scenario == "healthy":
            failure_rate = rng.uniform(0.0, 0.05)
            error_rate = rng.uniform(0.0, 0.05)
            lat_ratio = rng.normal(1.0, 0.15)
            slope = rng.normal(0.0, 0.05)
            anomaly_rate = rng.uniform(0.0, 0.1)
            consecutive = 0
            max_ratio = lat_ratio + rng.uniform(0.05, 0.4)
            will_fail = int(rng.random() < 0.03)
        elif scenario == "noisy":
            failure_rate = rng.uniform(0.0, 0.15)
            error_rate = rng.uniform(0.0, 0.15)
            lat_ratio = rng.normal(1.3, 0.3)
            slope = rng.normal(0.02, 0.15)
            anomaly_rate = rng.uniform(0.05, 0.25)
            consecutive = int(rng.choice([0, 0, 1]))
            max_ratio = lat_ratio + rng.uniform(0.5, 2.0)
            will_fail = int(rng.random() < 0.18)
        elif scenario == "degrading":
            failure_rate = rng.uniform(0.1, 0.4)
            error_rate = rng.uniform(0.1, 0.45)
            lat_ratio = rng.uniform(1.7, 4.5)
            slope = rng.uniform(0.1, 0.8)
            anomaly_rate = rng.uniform(0.2, 0.6)
            consecutive = int(rng.choice([0, 1, 2]))
            max_ratio = lat_ratio + rng.uniform(0.8, 4.0)
            will_fail = int(rng.random() < 0.78)
        else:  # failing
            failure_rate = rng.uniform(0.4, 1.0)
            error_rate = rng.uniform(0.3, 1.0)
            lat_ratio = rng.uniform(2.0, 8.0)
            slope = rng.uniform(0.0, 1.2)
            anomaly_rate = rng.uniform(0.3, 0.9)
            consecutive = int(rng.integers(2, 7))
            max_ratio = lat_ratio + rng.uniform(1.0, 6.0)
            will_fail = int(rng.random() < 0.95)

        rows.append({
            "recent_failure_rate": np.clip(failure_rate, 0.0, 1.0),
            "recent_error_code_rate": np.clip(error_rate, 0.0, 1.0),
            "latency_ratio_recent": np.clip(lat_ratio, 0.2, 20.0),
            "latency_slope_norm": np.clip(slope, -5.0, 5.0),
            "anomaly_rate": np.clip(anomaly_rate, 0.0, 1.0),
            "consecutive_failures": float(consecutive),
            "max_latency_ratio": np.clip(max_ratio, 0.2, 30.0),
        })
        labels.append(will_fail)

    return pd.DataFrame(rows, columns=RISK_FEATURES), np.array(labels)


def main() -> None:
    MODEL_DIR.mkdir(parents=True, exist_ok=True)
    X, y = generate_training_data()
    X_train, X_test, y_train, y_test = train_test_split(
        X, y, test_size=0.2, random_state=42, stratify=y
    )

    model = RandomForestClassifier(
        n_estimators=150,
        max_depth=8,
        min_samples_leaf=5,
        class_weight="balanced",
        random_state=42,
    )
    model.fit(X_train, y_train)

    y_pred = model.predict(X_test)
    y_prob = model.predict_proba(X_test)[:, 1]
    print("=== Failure Risk Model Evaluation ===")
    print(classification_report(y_test, y_pred, target_names=["STABLE", "AT_RISK"]))
    print(f"ROC-AUC: {roc_auc_score(y_test, y_prob):.4f}")

    joblib.dump(model, MODEL_PATH)
    print(f"Saved model to {MODEL_PATH}")


if __name__ == "__main__":
    main()