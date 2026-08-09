# keri-verifier — RM2-01 (Decision A: isolated container + version lock; no host
# Python 3.14 dependency). keri (KERI reference implementation, keripy) requires
# the system libsodium23 (pysodium native binding); building on the host Windows
# CPython fails on the _socket/python314.dll native link, so this is the ONLY
# supported runtime for the verifier.
FROM python:3.12-slim

RUN apt-get update && apt-get install -y --no-install-recommends \
        libsodium23 \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY requirements.lock ./requirements.lock
RUN pip install --no-cache-dir -r requirements.lock

COPY src ./src

ENV PYTHONPATH=/app/src
EXPOSE 8600

# waitress (pure-Python) hosts the falcon WSGI app; bind 0.0.0.0 for compose.
CMD ["python", "-m", "keriverifier", "--listen", "0.0.0.0", "--port", "8600"]

