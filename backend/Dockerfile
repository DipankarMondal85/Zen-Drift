FROM python:3.12-slim AS runtime

ENV PYTHONDONTWRITEBYTECODE=1 \
    PYTHONUNBUFFERED=1 \
    PIP_NO_CACHE_DIR=1

WORKDIR /app

COPY requirements.txt ./
RUN pip install --no-cache-dir -r requirements.txt

COPY backend ./backend
# The game files live next to the backend in the repo; the image carries a copy.
COPY public ./public

ENV PORT=8080 \
    STATIC_DIR=/app/public

RUN useradd -u 10001 -m app && chown -R app:app /app
USER app

EXPOSE 8080
CMD ["python", "-m", "backend.main"]
