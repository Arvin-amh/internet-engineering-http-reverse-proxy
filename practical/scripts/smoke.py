#!/usr/bin/env python3
import base64
import hashlib
import hmac
import json
import os
from pathlib import Path
import time
import urllib.error
import urllib.request

BASE = os.environ.get("PROXY_URL", "http://127.0.0.1").rstrip("/")
KEY = (Path(__file__).resolve().parent.parent / ".secrets/jwt.key").read_bytes().strip()


def b64(value):
    return base64.urlsafe_b64encode(json.dumps(value).encode()).rstrip(b"=")


def token(**changes):
    claims = {"sub": "student", "iss": "web-programming", "aud": "go-httpbin",
              "iat": int(time.time()), "exp": int(time.time()) + 300}
    claims.update(changes)
    data = b64({"alg": "HS256", "typ": "JWT"}) + b"." + b64(claims)
    signature = hmac.new(KEY, data, hashlib.sha256).digest()
    return (data + b"." + base64.urlsafe_b64encode(signature).rstrip(b"=")).decode()


def request(path, jwt=None, body=None, headers=None):
    headers = dict(headers or {})
    if jwt:
        headers["Authorization"] = "Bearer " + jwt
    data = None if body is None else json.dumps(body).encode()
    if data is not None:
        headers["Content-Type"] = "application/json"
    req = urllib.request.Request(BASE + path, data=data, headers=headers)
    # The local test must not go through a machine-wide HTTP proxy.
    opener = urllib.request.build_opener(urllib.request.ProxyHandler({}))
    try:
        response = opener.open(req, timeout=5)
    except urllib.error.HTTPError as error:
        response = error
    with response:
        return response.status, response.headers, response.read()


for _ in range(30):
    try:
        if request("/get")[0] == 401:
            break
    except OSError:
        pass
    time.sleep(1)
else:
    raise SystemExit("proxy did not become ready")

for name, value in [("missing", None), ("malformed", "bad"),
                    ("expired", token(exp=int(time.time()) - 60)),
                    ("wrong issuer", token(iss="other")),
                    ("wrong audience", token(aud="other"))]:
    status, headers, _ = request("/get", value)
    assert status == 401 and headers.get("WWW-Authenticate"), (name, status)
    print("PASS:", name, "-> 401")

valid = token()
status, _, body = request("/get?a=1&a=2", valid,
                          headers={"X-Authenticated-User": "admin", "X-Forwarded-For": "1.1.1.1"})
result = json.loads(body)
assert status == 200 and result["args"]["a"] == ["1", "2"], (status, result)
headers = {k.lower(): v for k, v in result["headers"].items()}
assert "authorization" not in headers
assert headers["x-authenticated-user"] == ["student"]
assert "1.1.1.1" not in headers.get("x-forwarded-for", [])
print("PASS: valid GET, repeated query and trusted identity -> 200")

status, _, body = request("/anything", valid, body={"message": "hello"})
result = json.loads(body)
assert status == 200 and result["method"] == "POST" and result["json"] == {"message": "hello"}
print("PASS: POST body and method preserved -> 200")

status, _, _ = request("/status/418", valid)
assert status == 418
print("PASS: legacy response status preserved -> 418")
