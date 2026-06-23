import logging
import os
import random

import redis as redis_lib
from fastapi import FastAPI

app = FastAPI(title="ernestas-service", version="0.1.0")

_rdb: redis_lib.Redis | None = None

if addr := os.getenv("REDIS_ADDR"):
    host, _, port = addr.rpartition(":")
    _rdb = redis_lib.Redis(
        host=host,
        port=int(port),
        password=os.getenv("REDIS_PASSWORD") or None,
        decode_responses=True,
        socket_connect_timeout=2,
    )


@app.get("/health")
def health() -> dict:
    return {"status": "ok"}


@app.get("/api/hello")
def hello(name: str = "world") -> dict:
    resp: dict = {"message": f"Hello, {name}!", "service": "ernestas-service"}

    if _rdb is not None:
        val = random.randint(1, 10**15)
        key = f"hello:{val}"
        try:
            _rdb.set(key, val, ex=60)
            resp["redis_key"] = key
            resp["redis_value"] = val
        except Exception as exc:
            logging.warning("redis set failed: %s", exc)

    return resp
