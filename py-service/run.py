"""python run.py — поднимает py-service на PORT (по умолчанию 8092).

Ctrl+C / SIGTERM: uvicorn ждёт до 5 с, пока закончатся текущие запросы,
затем отрабатывает lifespan (закрывается httpx-клиент к Go).
"""
import os

import uvicorn

DEFAULT_PORT = 8092
GRACEFUL_S = 5


def main() -> None:
    port = int(os.environ.get("PORT", DEFAULT_PORT))
    uvicorn.run("app.main:app", host="0.0.0.0", port=port, timeout_graceful_shutdown=GRACEFUL_S)


if __name__ == "__main__":
    main()
