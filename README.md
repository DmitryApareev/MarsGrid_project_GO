# MarsGrid

MarsGrid — pet-проект на Go, в котором симулируется работа автономной колонии на Марсе.

В колонии есть энергия, кислород и вода, а также системы, которые производят и потребляют эти ресурсы. Во время симуляции могут происходить аварии и внешние события: например, пылевая буря снижает выработку солнечных панелей, из-за чего колонии приходится перераспределять оставшуюся энергию между критически важными системами.

Главная цель проекта — на практике разобраться с архитектурой backend-приложений, событиями, состоянием системы, PostgreSQL и алгоритмами планирования.

## Как это работает

Упрощённо колония выглядит так:

```text
Solar Farm
    ↓
  Energy
    ↓
Power Grid
    ↓
 ┌───────────────┐
 ↓               ↓
Oxygen Plant   Water Recycler
 ↓               ↓
Oxygen          Water
 └───────┬───────┘
         ↓
      Habitat
```

Если энергии хватает, все системы работают в обычном режиме.

Если энергии становится меньше, Scheduler распределяет её в зависимости от приоритета систем. Критически важные системы получают ресурс первыми, а остальные могут перейти в состояние `degraded` или `offline`.

Например:

```text
Пылевая буря
      ↓
Солнечные панели вырабатывают меньше энергии
      ↓
Возникает дефицит энергии
      ↓
Scheduler перераспределяет ресурс
      ↓
Часть систем работает в ограниченном режиме
```

## Что уже реализовано

- виртуальное время
- discrete-event simulation
- очередь событий на базе min-heap
- производство и потребление ресурсов
- распределение энергии между системами
- приоритеты систем
- пылевые бури
- поломка и деградация систем
- восстановление систем
- история событий симуляции
- snapshots состояния
- REST API
- PostgreSQL
- unit и integration tests
- Docker Compose

## Системы и ресурсы

В первой версии используются три основных ресурса:

- Energy
- Oxygen
- Water

И пять систем:

- Solar Farm
- Power Grid
- Oxygen Plant
- Water Recycler
- Habitat

Система может находиться в одном из состояний:

- `healthy` — работает нормально
- `degraded` — работает с пониженной эффективностью
- `offline` — временно отключена
- `failed` — сломана

## Simulation Engine

MarsGrid использует виртуальное время.

Вместо того чтобы ждать реальные часы через `time.Sleep`, движок хранит будущие события в очереди и последовательно обрабатывает их.

Например:

```text
01:00 — Solar Farm произвела энергию
02:00 — Scheduler распределил энергию
03:00 — Oxygen Plant произвёл кислород
04:00 — Habitat потребил ресурсы
```

Это позволяет быстро запускать симуляцию на десятки или сотни виртуальных часов.

## Стек

- Go
- PostgreSQL
- pgx
- REST API
- Docker
- Docker Compose
- golang-migrate
- log/slog

Проект сделан как модульный монолит. Почему выбран такой подход, описано в [ADR 0001](docs/adr/0001-v1-architecture.md).

## Структура проекта

```text
MarsGrid/
├── cmd/
│   └── api/
├── internal/
│   ├── app/
│   ├── config/
│   ├── domain/
│   ├── event/
│   ├── resource/
│   ├── scheduler/
│   ├── simulation/
│   ├── storage/
│   └── transport/
├── migrations/
├── docs/
│   └── adr/
├── Dockerfile
├── compose.yaml
├── Makefile
└── README.md
```

## Запуск

Самый простой вариант — через Docker Compose:

```bash
docker compose up --build
```

API будет доступно по адресу:

```text
http://localhost:8080
```

Проверка состояния приложения:

```text
GET /healthz
```

Остановить контейнеры:

```bash
docker compose down
```

## Основные API endpoints

```text
POST /api/v1/colonies
GET  /api/v1/colonies
GET  /api/v1/colonies/{id}

GET  /api/v1/colonies/{id}/systems
GET  /api/v1/colonies/{id}/resources

POST /api/v1/colonies/{id}/simulations
GET  /api/v1/simulations/{id}
POST /api/v1/simulations/{id}/run
POST /api/v1/simulations/{id}/pause

POST /api/v1/simulations/{id}/failures
GET  /api/v1/simulations/{id}/events

POST /api/v1/simulations/{id}/snapshots
GET  /api/v1/simulations/{id}/snapshots
```

Пример запуска симуляции на 24 виртуальных часа:

```json
{
  "hours": 24
}
```

Пример создания пылевой бури:

```json
{
  "type": "dust_storm",
  "duration_hours": 12,
  "severity": 0.7
}
```

## Тесты

Запуск обычных тестов:

```bash
make test
```

Проверка race conditions:

```bash
make test-race
```

Integration tests:

```bash
make test-integration
```

## Что планируется дальше

Следующие основные задачи:

- сделать состояние каждого запуска симуляции независимым
- добавить защиту от одновременного изменения одной симуляции
- добавить зависимости между системами и каскадные аварии
- восстановление и создание новой ветки симуляции из snapshot
- асинхронное выполнение долгих симуляций
- worker pool
- брокер сообщений
- Redis
- Prometheus и Grafana
- frontend для визуального наблюдения за колонией

В дальнейшем MarsGrid должен объединить симулятор марсианской колонии и модель распределённой backend-системы, в которой отдельные узлы могут зависеть друг от друга, деградировать и создавать каскадные сбои.
# MarsGrid_project_GO
