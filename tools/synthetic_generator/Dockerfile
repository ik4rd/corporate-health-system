FROM python:3.12-slim

ENV PYTHONDONTWRITEBYTECODE=1 \
    PYTHONUNBUFFERED=1

WORKDIR /app

RUN groupadd --system wellora && useradd --system --gid wellora --home /app wellora \
    && install -d -o wellora -g wellora /seed

COPY synthetic_generator ./synthetic_generator

USER wellora

CMD ["python", "-m", "synthetic_generator", "generate", "--output", "/seed/generated"]
