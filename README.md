# Сервис капчи (gRPC) + демо-балансер (WebSocket) + фронтенд (iframe)

Готов к заливке в репозиторий **github.com/SlavaVdovchenko/service-captcha**.

## Что внутри
- gRPC `CaptchaService` (`NewChallenge`, `MakeEventStream`), `.proto` в `proto/`, генерация в `pkg/pb/...`
- Демо WebSocket-хаб (`/ws`) — прокидывает события браузера в gRPC-стрим
- Фронтенд: iframe (инлайн-HTML), обмен через `postMessage`
- Конфиг: `config/config.go` на Viper (`.env` + переменные окружения)
- Makefile: `proto`, `build`, `run`, Dockerfile

## Быстрый старт
```bash
make -B proto
go mod tidy
make build
./bin/captcha
# http://localhost:8080
```

## Docker
```bash
make docker-build
make docker-run
# http://localhost:8080
```

## Переменные окружения
`HTTP_PORT` (8080), `MIN_PORT` (38000), `MAX_PORT` (40000), `WS_PATH` (/ws).
