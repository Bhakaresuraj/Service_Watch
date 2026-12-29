from __future__ import annotations

from datetime import datetime
from pathlib import Path
from typing import Optional

import joblib
import numpy as np
import pandas as pd
from fastapi import FastAPI, HTTPException
from pydantic import BaseModel, Field
from sklearn.ensemble import IsolationForest
from sklearn.linear_model import LinearRegression

from features import (
    ANOMALY_FEATURES,
    RISK_FEATURES,
    build_check_dataframe,
    extract_risk_features,
)

MODEL_PATH = Path(__file__).parent / "models" / "risk_model.joblib"
MIN_CHECKS_FOR_ML = 15

app = FastAPI(title="ServiceWatch ML Service", version="1.0.0")

# Load pre-trained failure-risk classifier once at startup.
risk_model = joblib.load(MODEL_PATH) if MODEL_PATH.exists() else None


class HealthCheckInput(BaseModel):
    id: str
    status: str
    http_status_code: Optional[int] = None
    response_time_ms: Optional[float] = 0.0
    error_message: Optional[str] = None
    checked_at: datetime


class AnalyzeRequest(BaseModel):
    service_id: str
    service_name: str = ""
    checks: list[HealthCheckInput] = Field(default_factory=list)


class AnomalyPoint(BaseModel):
    health_check_id: str
    checked_at: datetime
    response_time_ms: float
    anomaly_score: float
    reason: str


class AnalyzeResponse(BaseModel):
    service_id: str
    status: str  # "OK" or "INSUFFICIENT_DATA"
    sample_count: int
    anomaly_count: int
    anomalies: list[AnomalyPoint]
    failure_probability: float
    risk_level: str  # "LOW", "MEDIUM", "HIGH"
    predicted_next_ms: Optional[float]
    latency_trend: str  # "IMPROVING", "STABLE", "DEGRADING", "UNKNOWN"
    baseline_avg_ms: Optional[float]
    reasons: list[str]
    model_version: str = "iforest-rf-v1"


@app.get("/health")
def health() -> dict:
    return {
        "status": "ok",
        "risk_model_loaded": risk_model is not None,
    }


def _describe_anomaly(row: pd.Series) -> str:
    parts = []
    if row["is_down"] >= 1.0:
        parts.append("check failed (DOWN)")
    if row["is_error_code"] >= 1.0:
        parts.append(f"HTTP error status")
    if row["latency_ratio"] >= 2.0:
        parts.append(f"latency {row['latency_ratio']:.1f}x baseline")
    if not parts:
        parts.append("unusual response pattern")
    return ", ".join(parts)


@app.post("/analyze", response_model=AnalyzeResponse)
def analyze(payload: AnalyzeRequest) -> AnalyzeResponse:
    if risk_model is None:
        raise HTTPException(
            status_code=503,
            detail="Risk model not found. Run 'python train.py' first.",
        )

    checks = [c.model_dump() for c in payload.checks]
    n = len(checks)

    if n < MIN_CHECKS_FOR_ML:
        return AnalyzeResponse(
            service_id=payload.service_id,
            status="INSUFFICIENT_DATA",
            sample_count=n,
            anomaly_count=0,
            anomalies=[],
            failure_probability=0.0,
            risk_level="LOW",
            predicted_next_ms=None,
            latency_trend="UNKNOWN",
            baseline_avg_ms=None,
            reasons=[f"Need at least {MIN_CHECKS_FOR_ML} health checks (currently {n})."],
        )

    df = build_check_dataframe(checks)

    # 1. Anomaly Detection with IsolationForest
    X_anom = df[ANOMALY_FEATURES].to_numpy(dtype=float)
    iso = IsolationForest(
        n_estimators=100,
        contamination=0.08,
        random_state=42,
    )
    preds = iso.fit_predict(X_anom)  # -1 = anomaly, 1 = normal
    raw_scores = iso.decision_function(X_anom)  # lower = more anomalous

    # Normalize score to [0, 1] where higher means more anomalous.
    norm_scores = np.clip((0.15 - raw_scores) / 0.45, 0.0, 1.0)
    is_anomaly = (preds == -1) | (df["is_down"].to_numpy() == 1.0) | (df["latency_ratio"].to_numpy() >= 3.0)

    anomalies: list[AnomalyPoint] = []
    for idx in np.where(is_anomaly)[0]:
        row = df.iloc[idx]
        anomalies.append(
            AnomalyPoint(
                health_check_id=str(row["id"]),
                checked_at=row["checked_at"].to_pydatetime(),
                response_time_ms=round(float(row["response_time_ms"]), 2),
                anomaly_score=round(float(norm_scores[idx]), 3),
                reason=_describe_anomaly(row),
            )
        )
    # Show newest anomalies first
    anomalies.sort(key=lambda a: a.checked_at, reverse=True)

    # 2. Failure Risk Prediction with RandomForestClassifier
    risk_feats = extract_risk_features(df, is_anomaly.astype(float))
    X_risk = pd.DataFrame([risk_feats], columns=RISK_FEATURES)
    failure_prob = float(risk_model.predict_proba(X_risk)[0, 1])

    if failure_prob >= 0.65:
        risk_level = "HIGH"
    elif failure_prob >= 0.35:
        risk_level = "MEDIUM"
    else:
        risk_level = "LOW"

    # 3. Latency Forecast & Trend with Linear Regression (on recent healthy checks)
    recent_up = df[df["is_down"] == 0].tail(20)
    baseline_avg = float(df[df["is_down"] == 0]["response_time_ms"].mean()) if (df["is_down"] == 0).any() else None
    predicted_next_ms: Optional[float] = None
    latency_trend = "UNKNOWN"

    if len(recent_up) >= 5:
        y_rt = recent_up["response_time_ms"].to_numpy(dtype=float)
        x_idx = np.arange(len(y_rt)).reshape(-1, 1)
        reg = LinearRegression().fit(x_idx, y_rt)
        pred = float(reg.predict([[len(y_rt)]])[0])
        predicted_next_ms = round(max(0.0, pred), 1)
        slope = float(reg.coef_[0])
        scale = max(float(np.mean(y_rt)), 10.0)
        rel_slope = slope / scale
        if rel_slope > 0.05:
            latency_trend = "DEGRADING"
        elif rel_slope < -0.05:
            latency_trend = "IMPROVING"
        else:
            latency_trend = "STABLE"

    # 4. Human-readable explanations (great for UI & viva demo)
    reasons: list[str] = []
    if risk_feats["consecutive_failures"] >= 2:
        reasons.append(f"{int(risk_feats['consecutive_failures'])} consecutive failed checks detected.")
    if risk_feats["recent_failure_rate"] > 0:
        reasons.append(f"Recent failure rate is {risk_feats['recent_failure_rate'] * 100:.0f}%.")
    if risk_feats["latency_ratio_recent"] >= 1.5:
        reasons.append(f"Recent latency is {risk_feats['latency_ratio_recent']:.1f}x above normal baseline.")
    if latency_trend == "DEGRADING":
        reasons.append("Response time trend is steadily increasing.")
    if not reasons:
        reasons.append("Latency and status codes are within normal operating range.")

    return AnalyzeResponse(
        service_id=payload.service_id,
        status="OK",
        sample_count=n,
        anomaly_count=len(anomalies),
        anomalies=anomalies[:15],
        failure_probability=round(failure_prob, 3),
        risk_level=risk_level,
        predicted_next_ms=predicted_next_ms,
        latency_trend=latency_trend,
        baseline_avg_ms=round(baseline_avg, 1) if baseline_avg is not None else None,
        reasons=reasons,
    )