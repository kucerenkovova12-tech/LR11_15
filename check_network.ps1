# Поднимает стек и проверяет, что сервисы видят друг друга по именам в сети school-net.
$ErrorActionPreference = 'Stop'

docker compose up -d --build --wait
if ($LASTEXITCODE -ne 0) { throw 'compose не поднялся' }

foreach ($port in 8091, 8092, 8093) {
    $code = curl.exe -s -o NUL -w '%{http_code}' "http://localhost:$port/ping"
    Write-Host "ping :$port -> $code"
}

# заказ идёт в py-service, тот считает скидку и за итогами ходит в go-service
$order = '{"customer":"check","lines":[{"name":"Курс Go","price":2000,"qty":3}]}'
curl.exe -s -X POST 'http://localhost:8092/orders' -H 'Content-Type: application/json' --data-raw $order
Write-Host ''

# из контейнера python к go по DNS-имени сервиса
docker compose exec -T py-service python -c "import urllib.request as u; print(u.urlopen('http://go-service:8091/ping').status)"

docker stats --no-stream --format 'table {{.Name}}\t{{.CPUPerc}}\t{{.MemUsage}}'
