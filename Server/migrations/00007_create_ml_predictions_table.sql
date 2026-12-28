-- +goose Up

CREATE TABLE ml_predictions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    service_id UUID NOT NULL
        REFERENCES services(id) ON DELETE CASCADE,

    status VARCHAR(30) NOT NULL,
    sample_count INTEGER NOT NULL DEFAULT 0,
    anomaly_count INTEGER NOT NULL DEFAULT 0,
    failure_probability DOUBLE PRECISION NOT NULL DEFAULT 0,
    risk_level VARCHAR(20) NOT NULL,
    predicted_next_ms DOUBLE PRECISION,
    latency_trend VARCHAR(20) NOT NULL,
    model_version VARCHAR(50) NOT NULL,
    reasons TEXT[] NOT NULL DEFAULT '{}',

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_ml_risk_level
        CHECK (risk_level IN ('LOW', 'MEDIUM', 'HIGH')),

    CONSTRAINT chk_ml_prob
        CHECK (failure_probability >= 0 AND failure_probability <= 1)
);

CREATE INDEX idx_ml_predictions_service_id
ON ml_predictions(service_id);

CREATE INDEX idx_ml_predictions_created_at
ON ml_predictions(created_at DESC);

-- +goose Down

DROP TABLE ml_predictions;