import requests

class CloudApiClient:
    def __init__(self, base_url: str):
        self.base_url = base_url.rstrip("/")

    def get(self, path: str):
        try:
            response = requests.get(f"{self.base_url}{path}", timeout=2)
            return response.status_code, response.json()
        except Exception as exc:
            return None, {"error": str(exc)}
