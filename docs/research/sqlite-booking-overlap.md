# Непересечение бронирований в SQLite при одновременных запросах

Исследование к
[#22](https://github.com/DolganoffVLD/ai-for-developers-project-386/issues/22)
(карта —
[#16](https://github.com/DolganoffVLD/ai-for-developers-project-386/issues/16)).
Дата: 2026-12-02. Версии: `modernc.org/sqlite` v1.64.0, sqlc 1.31.1 (как в
`backend/go.mod` и `mise.toml`).

## Вопрос

Как гарантировать, что два бронирования одного владельца с пересекающимися
полуинтервалами `[start, end)` никогда не будут приняты оба — в том числе при
одновременных запросах и для разных типов встреч; как вернуть понятный 409 и
как проверить гонку в `go test`.

Условие пересечения для полуинтервалов: `existing.start < new.end AND
new.start < existing.end`. Соседние встречи (`[10:00, 10:30)` и
`[10:30, 11:00)`) не пересекаются. Проверяются все неотменённые бронирования
владельца независимо от типа встречи (отмена освобождает слот — `GLOSSARY.md`).

## Короткий ответ

Рекомендация: **одна SQL-команда «вставить, если свободно»** —
`INSERT … SELECT … WHERE NOT EXISTS (пересечение) RETURNING *` как запрос sqlc
`:one`. Если строка не вставлена, sqlc возвращает `sql.ErrNoRows`, обработчик
отвечает 409. Команда атомарна на уровне SQLite: проверка и вставка выполняются
внутри одной транзакции записи, а писатель в SQLite всегда один. Корректность
не зависит ни от размера пула соединений, ни от режима журнала (rollback/WAL),
ни от того, не забудет ли кто-то обернуть код в транзакцию. Перенос
бронирования — так же: `UPDATE … WHERE id = ? AND NOT EXISTS (пересечение с
другими)`.

Если создание бронирования станет многошаговым (несколько запросов, которые
должны видеть одно состояние), — транзакция `BEGIN IMMEDIATE` через DSN-параметр
`_txlock=immediate`. Опора только на `SetMaxOpenConns(1)` и триггер — хуже (см.
ниже).

## Что проверено опытом

Все варианты прогнаны в одноразовом тесте (не в репозитории) на
`modernc.org/sqlite` v1.64.0: 20 горутин одновременно (общий «стартовый
барьер») бронируют пересекающиеся интервалы разных типов встреч, 20 раундов,
файл БД в `t.TempDir()`, `busy_timeout(5000)`. Между проверкой и вставкой
стоит `time.Sleep(1ms)`, чтобы расширить окно гонки. «Двойные» — сколько
раундов из 20 закончились больше чем одной записью.

| Вариант | Журнал | Пул | Принято / 409 / прочие ошибки | Двойные |
|---|---|---|---|---|
| SELECT, потом INSERT без транзакции | DELETE | 1 | 399 / 1 / 0 | **20/20** |
| SELECT, потом INSERT без транзакции | DELETE | без лимита | 360 / 40 / 0 | **20/20** |
| транзакция DEFERRED (по умолчанию) | DELETE | 1 | 20 / 380 / 0 | 0/20 |
| транзакция DEFERRED | DELETE | без лимита | 20 / 33 / **347 `SQLITE_BUSY` (5)** | 0/20 |
| транзакция IMMEDIATE (`_txlock=immediate`) | DELETE | без лимита | 20 / 380 / 0 | 0/20 |
| триггер `BEFORE INSERT` + `RAISE(ABORT)` | DELETE | без лимита | 20 / 380 / 0 | 0/20 |
| `INSERT … WHERE NOT EXISTS` | DELETE | без лимита | 20 / 380 / 0 | 0/20 |
| `INSERT … WHERE NOT EXISTS … RETURNING` | DELETE | без лимита и 1 | 20 / 380 / 0 | 0/20 |
| транзакция DEFERRED | WAL | без лимита | 20 / 74 / **306 `SQLITE_BUSY_SNAPSHOT` (517) и 5 `SQLITE_BUSY`** | 0/20 |
| остальные варианты | WAL | — | так же, как в DELETE | — |

Выводы:

- Проверка и вставка отдельными командами без транзакции ломаются даже при
  одном соединении: `database/sql` возвращает соединение в пул между
  командами, и чужая горутина успевает вклиниться.
- DEFERRED-транзакция с несколькими соединениями двойных записей не даёт, но
  проигравшие получают `SQLITE_BUSY` сразу, **несмотря на `busy_timeout`** —
  это стало бы 500 вместо 409.
- С `-race` тайминги меняются, и сломанные варианты иногда проходят (в одном
  прогоне «без транзакции, пул без лимита» дал 0/20). Тест на гонку ловит
  регрессию, но не доказывает корректность — корректность должна следовать из
  механизма.

## Факты из первоисточников

### SQLite: транзакции, блокировки, WAL

- Писатель всегда один: «SQLite implements serializable transactions by actually
  serializing the writes. There can only be a single writer at a time to an
  SQLite database» — [isolation.html](https://www.sqlite.org/isolation.html). В
  WAL так же: «there can only be one writer at a time» —
  [wal.html](https://www.sqlite.org/wal.html).
- DEFERRED: «If the first statement after BEGIN DEFERRED is a SELECT, then a
  read transaction is started. Subsequent write statements will upgrade the
  transaction to a write transaction if possible, or return SQLITE_BUSY. If the
  first statement after BEGIN DEFERRED is a write statement, then a write
  transaction is started.» —
  [lang_transaction.html](https://www.sqlite.org/lang_transaction.html).
- Повышение чтения до записи: «If some other database connection has already
  modified the database or is already in the process of modifying the
  database, then upgrading to a write transaction is not possible and the write
  statement will fail with SQLITE_BUSY» — там же.
- IMMEDIATE: «causes the database connection to start a new write immediately,
  without waiting for a write statement. The BEGIN IMMEDIATE might fail with
  SQLITE_BUSY if another write transaction is already active on another
  database connection» — там же. В WAL IMMEDIATE и EXCLUSIVE одинаковы.
- Одиночная команда без `BEGIN` выполняется в неявной транзакции, которая
  фиксируется, когда команда завершается — там же. `INSERT … SELECT` — команда
  записи, поэтому её транзакция сразу транзакция записи (по правилу выше), и
  чтение `NOT EXISTS` идёт под той же блокировкой записи. Опыт это подтверждает.
- `busy_timeout` срабатывает не всегда: «If SQLite determines that invoking the
  busy handler could result in a deadlock, it will go ahead and return
  SQLITE_BUSY to the application instead of invoking the busy handler» (пример —
  соединение с SHARED хочет RESERVED, пока другое держит RESERVED) —
  [c3ref/busy_handler.html](https://www.sqlite.org/c3ref/busy_handler.html).
  Поэтому DEFERRED-транзакция «прочитал → пишу» получает мгновенный
  `SQLITE_BUSY`, а IMMEDIATE ждёт `busy_timeout` в самом `BEGIN`, где
  взаимоблокировки нет.
- `SQLITE_BUSY_SNAPSHOT` (517): в WAL соединение «tries to promote a read
  transaction into a write transaction but finds that another database
  connection has already written to the database and thus invalidated prior
  reads» — [rescode.html](https://www.sqlite.org/rescode.html#busy_snapshot).
  Ожидание тут не поможет никогда — снимок уже устарел.
- `RAISE(ABORT, msg)` в триггере: «the specified ON CONFLICT processing is
  performed and the current query terminates. An error code of SQLITE_CONSTRAINT
  is returned to the application, along with the specified error message» —
  [lang_createtrigger.html](https://www.sqlite.org/lang_createtrigger.html);
  расширенный код `SQLITE_CONSTRAINT_TRIGGER` = 1811 —
  [rescode.html](https://www.sqlite.org/rescode.html#constraint_trigger).
- В SQLite нет ограничений-исключений по диапазону (как `EXCLUDE` в
  PostgreSQL) — непересечение не выразить через `UNIQUE`/`CHECK`.

### modernc.org/sqlite v1.64.0

- `_txlock`: «The locking behavior to use when beginning a transaction. May be
  "deferred" (the default), "immediate", or "exclusive" (case insensitive)» —
  [driver.go:200–202](https://gitlab.com/cznic/sqlite/-/blob/v1.64.0/driver.go#L200),
  [pkg.go.dev](https://pkg.go.dev/modernc.org/sqlite@v1.64.0#Driver.Open).
  Неизвестное значение — ошибка открытия соединения
  ([sqlite.go:426–432](https://gitlab.com/cznic/sqlite/-/blob/v1.64.0/sqlite.go#L426)).
- `BeginTx` выполняет `begin <mode>` из `_txlock`, **кроме** транзакций с
  `TxOptions{ReadOnly: true}` — им остаётся обычный `begin`
  ([tx.go:23–35](https://gitlab.com/cznic/sqlite/-/blob/v1.64.0/tx.go#L23)).
  То есть `_txlock=immediate` действует на все пишущие транзакции базы, а
  чисто читающие можно открывать с `ReadOnly`.
- Драйвер включает расширенные коды ошибок на каждом соединении
  ([conn.go:147](https://gitlab.com/cznic/sqlite/-/blob/v1.64.0/conn.go#L147)),
  а `*sqlite.Error` отдаёт код через `Code()`
  ([error.go:12–21](https://gitlab.com/cznic/sqlite/-/blob/v1.64.0/error.go#L12)):
  ошибка триггера приходит как `Code() == 1811`, нарушение `UNIQUE` — 2067.
  Значит, текущий разбор текста ошибки в `Register` можно заменить проверкой
  кода, хотя имя столбца всё равно есть только в тексте.
- Ожидание блокировки (`busy_timeout`) драйвер прерывает при отмене контекста
  запроса ([busy.go](https://gitlab.com/cznic/sqlite/-/blob/v1.64.0/busy.go)) —
  разорванный клиентом запрос не висит 5 секунд.

### Go `database/sql`

- «Once DB.Begin is called, the returned Tx is bound to a single connection.
  Once Tx.Commit or Tx.Rollback is called on the transaction, that
  transaction's connection is returned to DB's idle connection pool» —
  [pkg.go.dev/database/sql#DB](https://pkg.go.dev/database/sql#DB).
  Следствие при `SetMaxOpenConns(1)`: пока открыта транзакция, никто другой
  к базе не обратится, а запрос через `db` (не через `tx`) внутри транзакции
  навсегда заблокируется в ожидании соединения.
- [`SetMaxOpenConns`](https://pkg.go.dev/database/sql#DB.SetMaxOpenConns)
  ограничивает число открытых соединений; при `n <= 0` лимита нет.

### sqlc 1.31.1

Проверено `sqlc generate` на одноразовой схеме: движок `sqlite` принимает
`CREATE TRIGGER IF NOT EXISTS … BEGIN SELECT RAISE(ABORT, …); END;` в
`schema.sql`, а запрос

```sql
-- name: CreateBookingIfFree :one
INSERT INTO bookings (owner_id, event_type_id, start_at, end_at)
SELECT sqlc.arg(owner_id), sqlc.arg(event_type_id), sqlc.arg(start_at), sqlc.arg(end_at)
WHERE NOT EXISTS (
  SELECT 1 FROM bookings b
  WHERE b.owner_id = sqlc.arg(owner_id) AND b.cancelled_at IS NULL
    AND b.start_at < sqlc.arg(end_at) AND sqlc.arg(start_at) < b.end_at)
RETURNING *;
```

превращается в `CreateBookingIfFree(ctx, CreateBookingIfFreeParams{OwnerID,
EventTypeID, StartAt, EndAt}) (Booking, error)` с нумерованными параметрами
`?1…?4` (повтор `sqlc.arg` не дублирует аргументы). Пустой результат
`RETURNING` даёт `sql.ErrNoRows` из `Scan` — проверено опытом.

## Сравнение вариантов

### 1. Проверка и вставка в одной транзакции `BEGIN IMMEDIATE`

- **Надёжность.** Корректно при любом пуле и журнале: транзакция с первой
  команды держит блокировку записи, поэтому проверка видит всё, что
  зафиксировали раньше, и никто не запишет до `COMMIT`.
- **`busy_timeout`.** Конкуренты ждут в `BEGIN IMMEDIATE` до `busy_timeout`
  (5 с) и затем видят новую запись — 409. `SQLITE_BUSY` наружу только если
  ожидание превысило таймаут (перегрузка → 500/503, а не тихая двойная запись).
- **WAL/rollback.** Одинаково (в WAL IMMEDIATE = EXCLUSIVE).
- **409.** `count > 0` → `CreateBooking409JSONResponse`.
- **sqlc и `db.go`.** Два запроса (`CountOverlapping`, `CreateBooking`) и
  `queries.WithTx(tx)`; в DSN добавить `&_txlock=immediate`. Минус — режим
  действует на все пишущие транзакции базы, и обработчику нужна дисциплина:
  всё внутри — через `tx`.

### 2. Одно соединение (`SetMaxOpenConns(1)`) — уже стоит в `db.go`

- **Надёжность.** Только вместе с транзакцией (даже DEFERRED): транзакция
  занимает единственное соединение, и все запросы выстраиваются в очередь на
  уровне Go. Без транзакции — двойные записи (см. опыт).
- **`busy_timeout`.** Внутри процесса не нужен — `SQLITE_BUSY` не возникает;
  ожидание идёт в пуле `database/sql` (прерывается контекстом).
- **WAL/rollback.** Не важно — одно соединение.
- **409.** Как в варианте 1.
- **sqlc и `db.go`.** Работает «из коробки», но корректность держится на
  настройке пула, а не на SQL. Если кто-то поднимет лимит соединений (скажем,
  ради параллельного чтения в WAL), DEFERRED-транзакция начнёт отдавать
  `SQLITE_BUSY` → 500, а без транзакции — двойные записи. Ещё ловушка: запрос
  через `db` внутри транзакции — вечная блокировка.

### 3. Триггер `BEFORE INSERT` (и `BEFORE UPDATE`) с `RAISE(ABORT, …)`

- **Надёжность.** Корректно при любом пуле и журнале: триггер выполняется
  внутри команды вставки, под её блокировкой записи. Инвариант держится для
  любого пути записи — демо-данных, будущих обработчиков, ручного SQL.
- **`busy_timeout`.** Одиночная команда записи ждёт блокировку штатно.
- **409.** `errors.As(err, &sqliteErr) && sqliteErr.Code() == 1811` →
  обработчику нужен импорт драйвера (или своя ошибка-обёртка в `internal/db`);
  если триггеров станет несколько — различать по тексту сообщения.
- **sqlc и `db.go`.** sqlc принимает триггер; `CREATE TRIGGER IF NOT EXISTS`
  совместим с применением схемы при каждом старте. Минусы: бизнес-правило
  спрятано в схеме, нужен второй триггер на `UPDATE` (перенос) с исключением
  самой записи, и `IF NOT EXISTS` не обновит изменённый триггер в уже
  существующей базе (при эфемерной базе — терпимо).

### 4. Одна команда `INSERT … SELECT … WHERE NOT EXISTS … RETURNING` — рекомендуется

- **Надёжность.** Корректно при любом пуле и журнале: одна команда записи =
  одна неявная транзакция записи; проверка и вставка неразделимы.
- **`busy_timeout`.** Как у любой одиночной записи: ждёт, взаимоблокировок
  чтение→запись нет (команда сразу начинает как запись).
- **409.** `errors.Is(err, sql.ErrNoRows)` → 409; никаких кодов драйвера.
- **sqlc и `db.go`.** Один запрос `:one`, `db.go` менять не нужно; работает и
  с текущим `SetMaxOpenConns(1)`, и без него. Минус: сообщает только «не
  вставлено» без причины — остальные проверки (слот в расписании, окно записи,
  минимальный срок) делаются до вставки в Go; гонки в них нет, кроме изменения
  расписания владельцем в ту же миллисекунду, что не нарушает инвариант
  непересечения.
- **Перенос.** `UPDATE bookings SET start_at = ?, end_at = ? WHERE id = ? AND
  NOT EXISTS (… AND b.id <> ?)` как `:execrows`: 0 строк → 409 (если запись
  может не существовать, сначала отличить 404 обычным `SELECT`).

### 5. Прочее — не подходит

- **Мьютекс в Go** вокруг создания бронирования: работает только в одном
  процессе; инвариант в БД надёжнее, а стоит столько же.
- **`UNIQUE` по ячейкам сетки** (строка на каждые N минут занятого времени):
  слоты идут с шагом длительности типа встречи (`README.md`, п. 6), общей сетки
  нет — пришлось бы вводить искусственную.
- **Индекс R*Tree / `EXCLUDE`**: в SQLite нет ограничения-исключения;
  R*Tree только ускоряет поиск, но не запрещает пересечения.

## Рекомендация (основа ADR)

1. Создание бронирования — одна команда `CreateBookingIfFree` (вариант 4);
   `sql.ErrNoRows` → 409 с понятным сообщением («Это время уже занято,
   выберите другой слот»). Перенос — аналогичный условный `UPDATE`.
2. Индекс `CREATE INDEX … ON bookings (owner_id, start_at)` для запроса
   пересечений (не влияет на корректность).
3. `db.go` не трогать: `SetMaxOpenConns(1)` и `busy_timeout(5000)` остаются,
   но корректность от них не зависит — в ADR это стоит записать явно, чтобы
   смена пула или переход на WAL не стали «тихим» изменением инварианта.
4. Если появится многошаговая запись, которой нужно согласованное чтение, —
   транзакция и `_txlock=immediate` в DSN (вариант 1), а не DEFERRED.
5. Триггер — запасной вариант, если записей в `bookings` станет много путей;
   сейчас путь один, а прятать правило в схему незачем.

Почему так: инвариант обеспечивает SQLite (одна команда = одна транзакция
записи, писатель один), а не настройки пула или дисциплина в обработчике;
решение — один запрос sqlc и одна ветка `if` в обработчике; при переезде на
Turso/libSQL (ADR 0003) SQL переносится без изменений.

## Набросок теста на гонку

Уровень `internal/db` (или `internal/app` через `httptest`, если важно
проверить сам 409). Файл БД — в `t.TempDir()`: с `:memory:` у каждого
соединения своя отдельная база, и тест с пулом проверял бы не то.

```go
func TestCreateBookingIfFree_Race(t *testing.T) {
	ctx := context.Background()
	conn, err := db.Open(ctx, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	// Корректность не должна зависеть от пула: снимаем ограничение db.Open.
	conn.SetMaxOpenConns(8)
	q := db.New(conn)
	ownerID := createTestOwner(t, q) // вспомогательная функция теста

	const workers = 20
	var (
		wg        sync.WaitGroup
		mu        sync.Mutex
		ok, taken int
		start     = make(chan struct{})
	)
	for i := range workers {
		wg.Go(func() {
			<-start
			_, err := q.CreateBookingIfFree(ctx, db.CreateBookingIfFreeParams{
				OwnerID:     ownerID,
				EventTypeID: int64(i%3 + 1),     // разные типы встреч
				StartAt:     1_000 + int64(i),   // все интервалы пересекаются
				EndAt:       1_000 + int64(i) + 1_800,
			})
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				ok++
			case errors.Is(err, sql.ErrNoRows):
				taken++
			default:
				t.Errorf("worker %d: %v", i, err) // SQLITE_BUSY и т. п. — тоже провал
			}
		})
	}
	close(start)
	wg.Wait()
	if ok != 1 || taken != workers-1 {
		t.Fatalf("accepted %d, rejected %d; want 1 and %d", ok, taken, workers-1)
	}
}
```

Рядом — обычные табличные тесты без гонки: соседние интервалы принимаются оба;
частичное и полное перекрытие (в том числе другим типом встречи) — отказ;
отменённое бронирование не мешает; бронирование другого владельца не мешает;
перенос на своё же время проходит, на чужое — отказ. Тест на гонку запускать и
с `-race`, помня, что ускорение/замедление планировщика может скрыть гонку:
он страхует от регрессии, а корректность обоснована механизмом выше.
