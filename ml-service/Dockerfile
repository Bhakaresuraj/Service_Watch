# Slim Debian 64-bit Linux image (gets fast prebuilt NumPy/scikit-learn wheels — no GCC compile!)
FROM python:3.12-slim

# Keeps Python output unbuffered (logs appear instantly in `docker logs`)
ENV PYTHONDONTWRITEBYTECODE=1 \
    PYTHONUNBUFFERED=1

WORKDIR /app

# Layer caching: install libraries before copying code
COPY requirements.txt ./
RUN pip install --no-cache-dir --only-binary=:all: -r requirements.txt

# Copy ML code
COPY features.py train.py app.py ./

# Train & save models/risk_model.joblib right inside the image during build
RUN python train.py

EXPOSE 8000

# IMPORTANT: Bind to 0.0.0.0 (NOT 127.0.0.1!) so other containers can reach port 8000
CMD ["uvicorn", "app:app", "--host", "0.0.0.0", "--port", "8000"]