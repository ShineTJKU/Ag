"""Check MinIO config."""
import os, sys
# Set up path before any imports
sys.path.insert(0, r"c:\Users\29170\Desktop\AegisDrive\packages\core")
sys.path.insert(0, r"c:\Users\29170\Desktop\AegisDrive\apps\cloud-api")
os.environ["DATABASE_URL"] = "mysql+pymysql://aegisdrive_app:aegisdrive_local_dev_password@127.0.0.1:3307/aegisdrive"
os.chdir(r"c:\Users\29170\Desktop\AegisDrive\apps\cloud-api")

from app.config import load_settings
s = load_settings()
print("Profile:", getattr(s, "profile", "N/A"))
print("MinIO endpoint:", s.minio_endpoint)
print("MinIO public:", s.minio_public_endpoint)
print("MinIO bucket:", s.minio_bucket)
print("MinIO access:", s.minio_access_key[:8] + "..." if s.minio_access_key else "EMPTY")
print("Storage backend:", s.ota_storage_backend)
print("Chunk size:", s.ota_chunk_size)

# Test MinIO connection
try:
    from minio import Minio
    client = Minio(
        endpoint=s.minio_endpoint,
        access_key=s.minio_access_key,
        secret_key=s.minio_secret_key,
        secure=False,
    )
    print(f"MinIO connected: {client.list_buckets()}")
except Exception as e:
    print(f"MinIO error: {e}")
