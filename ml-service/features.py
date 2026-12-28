from __future__ import annotations

import numpy as np
import pandas as pd

ANOMALY_FEATURES = [
    "response_time_ms",
    "rolling_mean",
    "rolling_std",
    "latency_ratio",
    "delta_ms",
    "is_down",
    "is_error_code",
]

RISK_FEATURES = [
    "recent_failure_rate",
    "recent_error_code_rate",
    "latency_ratio_recent",
    "latency_slope_norm",
    "anomaly_rate",
    "consecutive_failures",
    "max_latency_ratio",
]


def build_check_dataframe(checks: list[dict]) -> pd.DataFrame:
    """Convert raw health check dicts into a time-sorted feature DataFrame."""
    df = pd.DataFrame(checks)
    df["checked_at"] = pd.to_datetime(df["checked_at"], utc=True)
    # Go API returns newest first; ML rolling features MUST run oldest -> newest.
    df = df.sort_values("checked_at").reset_index(drop=True)

    df["response_time_ms"] = pd.to_numeric(df["response_time_ms"], errors="coerce").fillna(0.0)
    df["is_down"] = (df["status"] != "UP").astype(float)
    df["is_error_code"] = (
        pd.to_numeric(df["http_status_code"], errors="coerce").fillna(0) >= 400
    ).astype(float)

    window = min(5, max(2, len(df)))
    # Shift by 1 so the current spike doesn't inflate its own baseline.
    prev_rt = df["response_time_ms"].shift(1)
    df["rolling_mean"] = prev_rt.rolling(window=window, min_periods=1).mean()
    df["rolling_mean"] = df["rolling_mean"].fillna(df["response_time_ms"].median() or 1.0)

    df["rolling_std"] = prev_rt.rolling(window=window, min_periods=1).std().fillna(0.0)
    safe_mean = df["rolling_mean"].clip(lower=1.0)
    df["latency_ratio"] = (df["response_time_ms"] / safe_mean).clip(upper=50.0)
    df["delta_ms"] = df["response_time_ms"].diff().fillna(0.0)

    return df


def extract_risk_features(df: pd.DataFrame, anomaly_flags: np.ndarray) -> dict[str, float]:
    """Summarize the latest monitoring window into 7 features for outage risk prediction."""
    recent = df.tail(10)
    baseline_df = df.iloc[:-10] if len(df) > 15 else df
    baseline_mean = float(baseline_df["response_time_ms"].median())
    baseline_mean = max(baseline_mean, 1.0)

    recent_rt = recent["response_time_ms"].to_numpy(dtype=float)
    recent_mean = float(np.mean(recent_rt))
    recent_max = float(np.max(recent_rt))

    # Slope of response time over the recent window (ms per check), normalized by baseline.
    if len(recent_rt) >= 2:
        x = np.arange(len(recent_rt), dtype=float)
        slope = float(np.polyfit(x, recent_rt, 1)[0])
    else:
        slope = 0.0

    # Consecutive failures at the tail (most recent checks).
    consecutive = 0
    for val in reversed(recent["is_down"].to_numpy(dtype=float)):
        if val >= 1.0:
            consecutive += 1
        else:
            break

    recent_anomalies = anomaly_flags[-len(recent):] if len(anomaly_flags) else np.array([])

    return {
        "recent_failure_rate": float(recent["is_down"].mean()),
        "recent_error_code_rate": float(recent["is_error_code"].mean()),
        "latency_ratio_recent": float(min(recent_mean / baseline_mean, 20.0)),
        "latency_slope_norm": float(np.clip(slope / baseline_mean, -5.0, 5.0)),
        "anomaly_rate": float(np.mean(recent_anomalies)) if len(recent_anomalies) else 0.0,
        "consecutive_failures": float(consecutive),
        "max_latency_ratio": float(min(recent_max / baseline_mean, 30.0)),
    }