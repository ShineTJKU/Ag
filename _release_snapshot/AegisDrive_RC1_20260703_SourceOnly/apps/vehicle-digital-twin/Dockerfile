FROM python:3.12-slim
WORKDIR /workspace/apps/vehicle-digital-twin
COPY apps/vehicle-digital-twin /workspace/apps/vehicle-digital-twin
COPY packages /workspace/packages
RUN pip install --no-cache-dir -r requirements.txt
CMD ["python", "-m", "app.main"]
