"""Шлюз онлайн-школы: курсы и заказы. Итоги заказа считает Go-сервис, скидку — шлюз."""
import logging
import os
import time
from contextlib import asynccontextmanager

import httpx
from fastapi import Depends, FastAPI, HTTPException, Request
from pydantic import BaseModel, Field

GO_SERVICE_URL = os.getenv("GO_SERVICE_URL", "http://localhost:8091")
REQUEST_TIMEOUT = 5.0
# (порог суммы, доля скидки) — от большего порога к меньшему
DISCOUNT_TIERS = ((20_000, 0.10), (5_000, 0.05))

logging.basicConfig(level=logging.INFO, format="%(asctime)s [%(levelname)s] %(name)s: %(message)s")
log = logging.getLogger("courses-gateway")


class OrderLine(BaseModel):
    name: str = Field(min_length=1, description="Название курса")
    price: float = Field(ge=0)
    qty: int = Field(gt=0, description="Количество мест")


class Order(BaseModel):
    customer: str = Field(min_length=1)
    lines: list[OrderLine] = Field(min_length=1)


class LineSum(BaseModel):
    name: str
    total: float


class OrderResult(BaseModel):
    customer: str
    total: float
    item_count: int
    average_line: float
    top: list[LineSum]
    discount: float
    to_pay: float


def calc_discount(total: float) -> float:
    for threshold, share in DISCOUNT_TIERS:
        if total >= threshold:
            return round(total * share, 2)
    return 0.0


@asynccontextmanager
async def lifespan(app: FastAPI):
    app.state.go = httpx.AsyncClient(base_url=GO_SERVICE_URL, timeout=REQUEST_TIMEOUT)
    log.info("Go-сервис: %s", GO_SERVICE_URL)
    try:
        yield
    finally:
        await app.state.go.aclose()
        log.info("шлюз остановлен")


app = FastAPI(title="Онлайн-школа — шлюз", version="1.0.0", lifespan=lifespan)


def go_client(request: Request) -> httpx.AsyncClient:
    return request.app.state.go


@app.middleware("http")
async def timing(request: Request, call_next):
    started = time.perf_counter()
    response = await call_next(request)
    log.info("%s %s %d %.1fms", request.method, request.url.path, response.status_code,
             (time.perf_counter() - started) * 1000)
    return response


async def forward(go: httpx.AsyncClient, method: str, path: str, payload: dict | None = None):
    """Запрос к Go-сервису; его ошибки возвращаются клиенту с тем же кодом."""
    try:
        resp = await go.request(method, path, json=payload)
    except httpx.HTTPError as exc:
        log.error("Go-сервис не отвечает: %s", exc)
        raise HTTPException(502, "Go-сервис недоступен") from exc
    if resp.is_error:
        try:
            detail = resp.json()
        except ValueError:
            detail = resp.text
        raise HTTPException(resp.status_code, detail)
    return resp.json()


@app.get("/ping", tags=["service"])
async def ping() -> dict[str, str]:
    return {"message": "pong"}


@app.get("/courses", tags=["courses"])
async def list_courses(go: httpx.AsyncClient = Depends(go_client)) -> list[dict]:
    return await forward(go, "GET", "/courses")


@app.post("/courses", status_code=201, tags=["courses"])
async def create_course(course: dict, go: httpx.AsyncClient = Depends(go_client)) -> dict:
    return await forward(go, "POST", "/courses", course)


@app.post("/orders", response_model=OrderResult, tags=["orders"])
async def place_order(order: Order, go: httpx.AsyncClient = Depends(go_client)) -> OrderResult:
    summary = await forward(go, "POST", "/analyze", order.model_dump())
    discount = calc_discount(summary["total"])
    return OrderResult(**summary, discount=discount, to_pay=round(summary["total"] - discount, 2))
