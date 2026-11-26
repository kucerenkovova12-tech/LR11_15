import httpx
import pytest
from fastapi.testclient import TestClient

from app.main import app, calc_discount, go_client

SUMMARY = {
    "customer": "c1", "total": 6000.0, "item_count": 3, "average_line": 3000.0,
    "top": [{"name": "a", "total": 4000.0}, {"name": "b", "total": 2000.0}],
}


def go_stub(request: httpx.Request) -> httpx.Response:
    routes = {
        ("POST", "/analyze"): httpx.Response(200, json=SUMMARY),
        ("GET", "/courses"): httpx.Response(200, json=[]),
        ("GET", "/broken"): httpx.Response(500, text="oops"),
    }
    return routes.get((request.method, request.url.path), httpx.Response(422, json={"error": "bad"}))


@pytest.fixture()
def client():
    stub = httpx.AsyncClient(transport=httpx.MockTransport(go_stub), base_url="http://go")
    app.dependency_overrides[go_client] = lambda: stub
    with TestClient(app) as tc:
        yield tc
    app.dependency_overrides.clear()


def test_ping(client):
    assert client.get("/ping").json() == {"message": "pong"}


def test_courses_list(client):
    assert client.get("/courses").json() == []


def test_order_gets_discount(client):
    body = {"customer": "c1", "lines": [{"name": "a", "price": 2000, "qty": 2}, {"name": "b", "price": 2000, "qty": 1}]}
    data = client.post("/orders", json=body).json()
    assert (data["discount"], data["to_pay"]) == (300.0, 5700.0)


def test_empty_order_rejected(client):
    assert client.post("/orders", json={"customer": "c", "lines": []}).status_code == 422


def test_go_validation_error_passed_through(client):
    assert client.post("/courses", json={}).status_code == 422


@pytest.mark.parametrize(("total", "expected"), [(4999.99, 0), (5000, 250), (19999, 999.95), (20000, 2000)])
def test_calc_discount(total, expected):
    assert calc_discount(total) == expected
