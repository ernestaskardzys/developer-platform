import pytest
from fastapi.testclient import TestClient

from app import app

client = TestClient(app)


def test_health():
    response = client.get("/health")
    assert response.status_code == 200
    assert response.json() == {"status": "ok"}


def test_hello_default():
    response = client.get("/api/hello")
    assert response.status_code == 200
    data = response.json()
    assert data["message"] == "Hello, world!"
    assert data["service"] == "ernestas-service"


def test_hello_with_name():
    response = client.get("/api/hello?name=Alice")
    assert response.status_code == 200
    assert response.json()["message"] == "Hello, Alice!"


def test_hello_no_redis_fields_without_redis_configured():
    # Without REDIS_ADDR set, _rdb is None — redis fields must not appear
    response = client.get("/api/hello")
    assert response.status_code == 200
    data = response.json()
    assert "redis_key" not in data
    assert "redis_value" not in data
