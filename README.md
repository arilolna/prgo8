# pr8go — Практична робота № 8

**Тема:** Асинхронна обробка черг (RabbitMQ / AMQP 0-9-1) та роздача потокового медіа HLS на Go.

## Опис

Конвеєр відеообробки з трьох сервісів:

| Сервіс | Шлях | Призначення |
|---|---|---|
| Producer | `cmd/producer` | Публікує `VideoTask` (JSON, `amqp.Persistent`) у чергу `video_tasks` |
| Worker | `cmd/worker` | Пул із 3 горутин, `Qos(3)`, ручний `Ack`, `Nack(false,false)` → DLX, graceful shutdown |
| Server | `cmd/server` | Роздає HLS з `hls/` (`/hls/`) та сторінку `static/index.html` (`/`) |

Топологія RabbitMQ (спільна для producer і worker, `internal/mq`):

```
video_tasks ──(Nack, requeue=false)──► tasks_dlx (direct) ──dead_letter──► video_tasks_dlq
```

## Структура

```
pr8go/
├── cmd/{producer,worker,server}/main.go
├── internal/mq/mq.go        # DLX, DLQ, основна черга
├── model/task.go            # VideoTask + валідація
├── static/index.html        # hls.js плеєр
├── hls/                     # playlist.m3u8 + segment_XXX.ts
├── scripts/make_hls.sh      # генерація HLS через ffmpeg
├── docker-compose.yml
└── go.mod
```

## Запуск

Потрібні: Go ≥ 1.22, Docker + Docker Compose, FFmpeg (для перегенерації HLS).

```bash
# 1. Залежності
go mod tidy

# 2. Брокер (панель: http://localhost:15672, guest/guest)
docker compose up -d

# 3. Worker (термінал 1)
go run ./cmd/worker

# 4. Producer (термінал 2)
go run ./cmd/producer -n 5 -res 720p         # 5 коректних завдань
go run ./cmd/producer -n 2 -bad -bad-res     # + пошкоджений JSON і непідтримувана роздільна здатність

# 5. HLS-сервер (термінал 3)
go run ./cmd/server
```

Каталог `hls/` уже містить тестовий потік (15 с, сегменти по 3 с). Свій ролик:

```bash
./scripts/make_hls.sh test.mp4
```

## Перевірка

**Рівень 1–2 (черга):** у панелі RabbitMQ → Queues лічильники `video_tasks` Ready/Unacked змінюються під час обробки; у логах worker-а видно `[WORKER-1..3]` та `ACK`.

**Рівень 3 (DLX):** після `-bad -bad-res` у логах worker-а з'являється `Sending NACK (requeue=false) to DLX`, а в черзі `video_tasks_dlq` — 2 повідомлення (Get messages у панелі).

**HLS:**

```bash
curl -I http://localhost:8080/hls/playlist.m3u8
# Content-Type: application/vnd.apple.mpegurl, Cache-Control: no-cache, Access-Control-Allow-Origin: *
curl -I http://localhost:8080/hls/segment_000.ts
# Content-Type: video/MP2T, Cache-Control: max-age=3600
```

Браузер: <http://localhost:8080/> (вкладка Network → послідовні `.ts`). VLC: Media → Open Network Stream → `http://localhost:8080/hls/playlist.m3u8`.

Graceful shutdown: `Ctrl+C` у worker-і — він припиняє приймати нові повідомлення, дочікується активних горутин (`sync.WaitGroup`) і виходить.

## Відповіді на контрольні питання (коротко)

1. Брокер розв'язує producer і consumer за часом і доступністю, дає буферизацію, ретраї, масштабування споживачів; HTTP/RPC — пряма синхронна залежність.
2. `direct` (точний routing key), `fanout` (у всі черги), `topic` (шаблони `*`/`#`), `headers` (за заголовками).
3. Повідомлення залишається unacked; при розриві з'єднання брокер поверне його в чергу і воно буде доставлене знову (at-least-once).
4. Обмежує кількість unacked повідомлень на споживача. Занадто велике — нерівномірне навантаження та пам'ять; занадто мале — простої й низька пропускна здатність.
5. DLX — обмінник, куди переспрямовуються відхилені (`Nack` без requeue), прострочені або переповнені повідомлення; вони потрапляють у DLQ для аналізу.
6. Медіасегменти (`.ts`/`.m4s`) і плейлист `.m3u8` — індекс із переліком сегментів та метаданими.
7. Сегменти незмінні, тож кешуються; плейлист у live постійно оновлюється новими сегментами.
8. Обмежена кількість горутин, контроль ресурсів, відсутність необмеженого росту й накладних витрат на створення.
