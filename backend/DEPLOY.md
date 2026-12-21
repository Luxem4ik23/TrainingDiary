# Local development run

Docker Compose starts PostgreSQL and the Go API. The sample values in `docker-compose.yml` are only for local development; change them before sharing the service.

1. Install Docker Desktop and start its engine.
2. Open PowerShell in the `backend` directory.
3. Copy `.env.example` to `.env` and replace the local password and JWT secret. Do not commit `.env`.
4. Run `docker compose up --build -d`.
5. Confirm both services are healthy with `docker compose ps`.
6. Open `http://localhost:8080/health` or send `GET /health` in Postman. The successful response is `{"status":"ok"}`.
7. Register with `POST /auth/register`, copy `accessToken`, and set it as a Bearer token for `/me`, `/exercises` and `/workouts`.
8. Stop the services with `docker compose down`. Use `docker compose down -v` only when intentionally deleting the local database volume.

The SQL migration is mounted into PostgreSQL's initialization directory and runs automatically when the database volume is created for the first time. If the schema changes after the volume already exists, apply a new migration; initialization scripts are not rerun automatically.

## Manual run without Docker

Install PostgreSQL, create a database and user, apply `migrations/001_init.sql` with `psql`, set `DATABASE_URL` and a random `JWT_SECRET` of at least 32 bytes, then run `go run ./cmd/api`. This is a fallback for a workstation without Docker and is not the containerized run.

## Демонстрация на Windows и Android

При первом запуске из корня проекта выполните:
```powershell
cd backend
Copy-Item .env.example .env
# Задайте локальный пароль PostgreSQL и случайный JWT_SECRET в .env.
docker compose up --build -d --wait
docker compose ps
Invoke-RestMethod http://127.0.0.1:8080/health
```
Для ранее созданной базы примените также migrations/002_diary.sql. На новых томах обе миграции выполняются автоматически. POST /auth/register и POST /auth/login возвращают JWT. GET /diary читает копию, PUT /diary записывает массив entries с номером revision. Устаревший номер возвращает 409. В Android используется ручное сохранение всей копии. Маршруты /workouts и /exercises предоставляют независимый структурированный REST API.

Если порты заняты, задайте API_PORT и DB_PORT перед запуском. Для Android настройте adb reverse tcp:8080 tcp:НОМЕР_ПОРТА_API. Для запуска без Docker на этом компьютере выполните powershell -ExecutionPolicy Bypass -File .\Start-Server.ps1 из корня проекта. Скрипт создаёт отдельную БД PostgreSQL на порту 55439 и использует output/training-api.exe. Запускайте один сервер на выбранном порту.
