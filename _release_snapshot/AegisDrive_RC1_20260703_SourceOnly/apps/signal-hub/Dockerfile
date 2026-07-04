FROM python:3.12-slim
WORKDIR /workspace/apps/signal-hub
COPY apps/signal-hub /workspace/apps/signal-hub
COPY packages /workspace/packages
RUN pip install --no-cache-dir -r requirements.txt
CMD ["python", "-m", "app.main"]
