# -*- coding: utf-8 -*-
import json, time, requests, urllib3
urllib3.disable_warnings()

class ApiError(Exception):
    def __init__(self, status, payload):
        self.status = status
        self.payload = payload
        super().__init__(f"HTTP {status}: {json.dumps(payload, ensure_ascii=False)[:300]}")

class ApiClient:
    def __init__(self, base, token=None, timeout=20):
        self.base = base.rstrip("/")
        self.token = token
        self.timeout = timeout
        self.s = requests.Session()

    def headers(self, extra=None):
        h = {"Accept": "application/json", "Content-Type": "application/json"}
        if self.token:
            h["Authorization"] = "Bearer " + self.token
        if extra:
            h.update(extra)
        return h

    def request(self, method, path, body=None, headers=None, raw_body=None, timeout=None, allow_errors=True):
        url = self.base + path
        kwargs = dict(headers=self.headers(headers), timeout=timeout or self.timeout)
        if raw_body is not None:
            kwargs["data"] = raw_body
        elif body is not None:
            kwargs["json"] = body
        r = self.s.request(method, url, **kwargs)
        try:
            payload = r.json()
        except Exception:
            payload = {"raw": r.text[:500]}
        if not allow_errors and r.status_code >= 400:
            raise ApiError(r.status_code, payload)
        return r.status_code, payload

    def login(self, username, password):
        st, p = self.request("POST", "/api/v1/auth/login", {"username": username, "password": password})
        if st != 200 or not p.get("data", {}).get("access_token"):
            raise ApiError(st, p)
        self.token = p["data"]["access_token"]
        return self.token

    def get(self, path, **kw): return self.request("GET", path, **kw)
    def post(self, path, body=None, **kw): return self.request("POST", path, body=body, **kw)
    def put(self, path, body=None, **kw): return self.request("PUT", path, body=body, **kw)
    def patch(self, path, body=None, **kw): return self.request("PATCH", path, body=body, **kw)
    def delete(self, path, **kw): return self.request("DELETE", path, **kw)

def make_jwt(secret, claims, algo="HS256", key=None):
    import hmac, hashlib, base64
    def b64(b):
        return base64.urlsafe_b64encode(b).rstrip(b"=").decode()
    hdr = b64(json.dumps({"alg": algo, "typ": "JWT"}).encode())
    payload = b64(json.dumps(claims).encode())
    signing_input = (hdr + "." + payload).encode()
    if algo == "HS256":
        sig = hmac.new((key or secret).encode(), signing_input, hashlib.sha256).digest()
    else:
        raise ValueError("unsupported")
    return hdr + "." + payload + "." + b64(sig)
