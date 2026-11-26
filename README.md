# Лабораторная работа №11 — Docker и docker-compose

**Студент:** Кучеренко Владимир Александрович
**Группа:** 221331
**Вариант:** 15 — онлайн-школа: каталог курсов

---

## Описание

Сервисы из ЛР 10 (Go и Python) плюс небольшой HTTP-сервис на Rust упакованы в контейнеры
и запускаются одной командой. Код сервисов из ЛР 10 скопирован в репозиторий
(`go-service/`, `py-service/`), Dockerfile'ы лежат в `docker/`.

| Сервис | Порт | Dockerfile | Базовые образы |
|---|---|---|---|
| `go-service` | 8091 | `docker/go.Dockerfile` | golang:1.25-alpine → alpine:3.20 |
| `py-service` | 8092 | `docker/python.Dockerfile` | python:3.12-slim |
| `rust-service` | 8093 | `docker/rust.Dockerfile` | rust:1-slim → debian:bookworm-slim |

## Задания варианта (6, 9, 2)

| Что сделано | Статус |
|---|---|
| Dockerfile для каждого сервиса, multi-stage для Go и Rust | ✅ |
| docker-compose: общая сеть `school-net`, py-service стартует после healthy go-service | ✅ |
| Лимиты ресурсов (`cpus`, `mem_limit`, `pids_limit`) — общий блок `x-limits` | ✅ |
| Все контейнеры работают не от root, у всех есть HEALTHCHECK | ✅ |

У Rust-образа нет curl/wget, поэтому проверка здоровья встроена в сам бинарник:
`rust-service probe` делает запрос на `/health` и возвращает код 0/1.

## Запуск

```bash
git clone https://github.com/kucerenkovova12-tech/LR11_15.git
cd LR11_15
docker compose up -d --build --wait
docker compose ps
```

Проверка:

```bash
curl localhost:8091/ping
curl localhost:8093/info
curl -X POST localhost:8092/orders -H "Content-Type: application/json" \
  -d '{"customer":"Иван","lines":[{"name":"Курс Go","price":2000,"qty":3}]}'
```

На Windows то же самое делает `check_network.ps1`: поднимает стек, пингует все три сервиса, отправляет
заказ, проверяет из контейнера py-service доступ к `go-service` по имени и выводит `docker stats`.

Остановка: `docker compose down`.

## Тесты

```bash
cd go-service && go test ./... && cd ..
cd py-service && pytest && cd ..
cd rust-service && cargo test && cd ..
```

**Результат:** go test 5, cargo test 3, pytest 9 — все прошли; после `docker compose up --wait`
все три контейнера в состоянии healthy, `POST /orders` возвращает 200.
