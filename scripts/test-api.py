#!/usr/bin/env python3
import json
import urllib.request

def post(path, body):
    req = urllib.request.Request(
        f"http://127.0.0.1:8080{path}",
        data=json.dumps(body).encode(),
        headers={"Content-Type": "application/json"},
        method="POST",
    )
    return urllib.request.urlopen(req).read().decode()

def get(path, token):
    req = urllib.request.Request(
        f"http://127.0.0.1:8080{path}",
        headers={"Authorization": f"Bearer {token}"},
    )
    return urllib.request.urlopen(req).read().decode()

print("health:", urllib.request.urlopen("http://127.0.0.1:8080/healthz").read().decode())
login = post("/api/auth/login", {"email": "admin@example.com", "password": "Admin123456"})
print("login:", login)
token = json.loads(login)["data"]["access_token"]
print("me:", get("/api/auth/me", token))
