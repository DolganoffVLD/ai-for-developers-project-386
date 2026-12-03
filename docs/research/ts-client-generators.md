# Генераторы TS-клиента из OpenAPI

Исследование к
[#37](https://github.com/DolganoffVLD/ai-for-developers-project-386/issues/37)
(карта —
[#36](https://github.com/DolganoffVLD/ai-for-developers-project-386/issues/36)).
Дата: 2026-12-03. Решение принимается позже, в тикете-обсуждении #39; здесь —
факты и рекомендация.

## Вопрос

Какой генератор клиентского SDK из `api/openapi.yaml` подходит фронтенду
(React + TanStack Query; сейчас — ручной `fetch` в `frontend/src/api/client.ts`
поверх типов `openapi-typescript`)? Сравниваются openapi-fetch,
@hey-api/openapi-ts и orval: генерируется ли сам клиент, а не только типы,
одной командой из `mise run gen`; как выражаются ошибки 404/409/422 с телом
`{message}` и полями; поддержка TanStack Query; зрелость; объём изменений в
`client.ts` и тестах vitest.

Требование карты, ради которого вопрос задан: «клиентский SDK генерируется
одной командой» и «фронтенд обращается к API через сгенерированный клиентский
SDK».

## Короткий ответ

Рекомендация: **orval с `client: 'fetch'`, без генерации хуков TanStack Query**.
Он генерирует по функции на каждый `operationId` в одном файле, возвращает
ответ как размеченное объединение по статусу (`{ status: 409, data:
ConflictError }` и т. д.) и вызывает глобальный `fetch(url, init)` со строкой
URL в момент запроса. Поэтому `client.ts` превращается в тонкий переходник от
этого объединения к нынешнему `Result`, страницы с `useQuery`/`useMutation` не
меняются, а подмена `fetch` в тестах vitest работает как есть — проверено
опытом.

Запасной вариант — **openapi-fetch**: самый лёгкий (тот же `schema.d.ts`, новых
шагов генерации нет), но сам клиент не генерируется — это общая библиотека,
типизированная `paths`. Выполняет ли это требование «сгенерированного SDK» —
вопрос к обсуждению в #39. Кроме того, тесты придётся переписать (см. ниже).
**@hey-api/openapi-ts** функционально богаче всех, но он в версии 0.x
(«закрепите точную версию»), генерирует 17 файлов, а в тестах у него та же
проблема с `Request`, что и у openapi-fetch.

## Как устроено сейчас

- `mise run gen` → `npm run gen -w frontend` →
  `openapi-typescript ../api/openapi.yaml -o src/api/schema.d.ts`; `gen:check`
  сравнивает `frontend/src/api/schema.d.ts` до и после генерации.
- `client.ts` (~80 строк): `get<T>()` с `as T`, `getEventType` превращает 404
  в `null`, `post()` превращает 404/409 (`ConflictError {field?, message}`) и
  422 (`ValidationError {errors: [{field, message}]}`) в
  `Result<T, Partial<Record<поле | "form", string>>>`. Пути — строки, руками.
- Страницы вызывают функции из `client.ts` в `queryFn`/`mutationFn`.
- Тесты (5 файлов в `frontend/src/pages`) подменяют `fetch` через
  `vi.stubGlobal("fetch", vi.fn(...))` внутри теста, то есть **после** импорта
  модулей; маршрутизируют по `input.toString()` и `init?.method`, а
  `EventTypePage.test.tsx` и `AdminEventTypesPage.test.tsx` проверяют
  `toHaveBeenCalledWith("/api/…", expect.objectContaining({ method: "POST",
  body: JSON.stringify(…) }))`.
- Окружение vitest — `jsdom`, но `fetch`/`Request` в нём — из Node (undici).
- Ошибки в контракте: `createBooking` — 404 `NotFoundError`, 409
  `ConflictError`, 422 `ValidationError`; `createEventType` — 409 и 422;
  `getEventType` и `listSlots` — 404.

## Что проверено опытом

Одноразовая песочница (не в репозитории): все три генератора запущены на текущем
`api/openapi.yaml` с версиями из раздела «Сравнение», сгенерированный код
проверен `tsc` с флагами из `frontend/tsconfig.json` (`strict`,
`noUnusedLocals`, `noUnusedParameters`, `verbatimModuleSyntax`) —
**все три компилируются без ошибок**. Затем vitest 5.1.2 + jsdom 31.0.1: `fetch`
подменяется так же, как в тестах проекта (после импорта), сервер «отвечает» 409
`{message}` на `POST /api/bookings`.

| Клиент | Как в тестах проекта (относительный URL, подмена после импорта) | С абсолютным `baseUrl` |
|---|---|---|
| openapi-fetch, клиент создан при импорте | **исключение** `Failed to parse URL from /api/bookings`, подмена не вызвана | **подмена не вызвана**: клиент запомнил настоящий `fetch` при `createClient()`, ушёл в сеть — `fetch failed` |
| openapi-fetch, `fetch: (r) => globalThis.fetch(r)` | то же исключение | работает: `error = {message}`, `response.status = 409`; подмена получает **один аргумент — `Request`**, `url = http://localhost:3000/api/bookings` |
| hey-api (`@hey-api/client-fetch`) | исключение не бросается: возвращается `{ error: TypeError }`, подмена не вызвана | работает: `error = {message}`, `response.status = 409`; подмена получает `Request` |
| orval (`client: 'fetch'`) | **работает**: `{ status: 409, data: {message} }`; подмена получает `("/api/bookings", { method: "POST", body, headers })`, проходит существующая проверка `toHaveBeenCalledWith` | не нужно |

Причины (по исходникам):

- openapi-fetch 0.17.0 берёт `fetch: baseFetch = globalThis.fetch` при вызове
  `createClient()` и делает `new Request(url, init)`, затем `fetch(request)` —
  [`packages/openapi-fetch/src/index.js`](https://github.com/openapi-ts/openapi-typescript/blob/openapi-fetch%400.17.0/packages/openapi-fetch/src/index.js)
  (строки 28, 120, 171).
- hey-api: `fetch: options.fetch ?? _config.fetch ?? globalThis.fetch` —
  на каждый запрос, но тоже `new Request(url, requestInit)` и `_fetch(request)`
  (сгенерированный `client/client.gen.ts`); базовый URL в сгенерированном
  `client.gen.ts` — `'/'`.
- `Request` из Node не знает `location` jsdom, поэтому относительный URL —
  ошибка (`node -e 'new Request("/api/x")'` → `Failed to parse URL`). В
  браузере относительный URL работает; проблема только в тестах.
- orval генерирует `await fetch(getCreateBookingUrl(), { ...options, method:
  'POST', headers, body: JSON.stringify(...) })` — глобальный `fetch` берётся в
  момент вызова, URL — строка `/api/bookings`.

## Факты из первоисточников

### openapi-fetch (+ openapi-react-query)

- Версии: `openapi-fetch` 0.17.0 (2026-02-11), `openapi-react-query` 0.5.4
  (2026-02-11), `openapi-typescript` 7.13.0 (2026-02-11) — уже стоит в проекте.
  Один монорепозиторий
  [openapi-ts/openapi-typescript](https://github.com/openapi-ts/openapi-typescript)
  ([релизы](https://github.com/openapi-ts/openapi-typescript/releases)), MIT,
  ~8,4 тыс. звёзд, последний коммит 2026-11-29, ~17,4 млн загрузок в неделю
  ([npm](https://www.npmjs.com/package/openapi-fetch)). Версии 0.x; после
  февраля 2026 релизов не было. В npm у `openapi-react-query` есть ошибочно
  опубликованная `1.0.0` (2025-10-14), но тег `latest` — 0.5.4.
- Что генерируется: ничего нового — клиент общий, типы берутся из того же
  `schema.d.ts` (`createClient<paths>()`). Рантайм — «6 kb»
  ([docs/openapi-fetch/index.md](https://github.com/openapi-ts/openapi-typescript/blob/main/docs/openapi-fetch/index.md)),
  на диске 260 КБ.
- Ошибки: ответ `{ data, error, response }`; «`data` — только при 2XX,
  `error` — только при 4XX или 5XX», оба типизированы
  ([там же](https://github.com/openapi-ts/openapi-typescript/blob/main/docs/openapi-fetch/index.md)).
  Для `POST /api/bookings` `error` — объединение тел `NotFoundError |
  ConflictError | ValidationError` **без привязки к статусу** (проверено `tsc`);
  статус — в `response.status`. Не-JSON тело ошибки возвращается строкой.
- TanStack Query: `openapi-react-query` — `$api.useQuery("get", "/path")`,
  `$api.useMutation("post", "/path")`, ключ — `[method, path]`, `data` и
  `error` типизированы
  ([use-mutation.md](https://github.com/openapi-ts/openapi-typescript/blob/main/docs/openapi-react-query/use-mutation.md)).
  Пиры: `@tanstack/react-query ^5.80.0`, `openapi-fetch ^0.17.0`.
- Тесты: официальный совет — передать шпиона в опцию `fetch` при
  `createClient` и читать `mockFetch.mock.calls[0][0]` как `Request`
  (`req.url`, `await req.json()`), а для ответов «настоятельно рекомендуется»
  MSW, причём `server.listen` — до `createClient`
  ([testing.md](https://github.com/openapi-ts/openapi-typescript/blob/main/docs/openapi-fetch/testing.md)).

### @hey-api/openapi-ts

- Версия 0.99.0 (2026-06-22); после неё до 2026-12-03 — только пререлизы
  `0.0.0-next-…` (последний 2026-09-30)
  ([npm](https://www.npmjs.com/package/@hey-api/openapi-ts),
  [релизы](https://github.com/hey-api/hey-api/releases)). MIT, ~5,6 тыс.
  звёзд, последний коммит 2026-11-08, ~7,5 млн загрузок в неделю. Требует Node
  22+ и TypeScript ≥ 5.5.3.
- Зрелость: «пакет в начальной разработке. Закрепите точную версию»; к каждому
  ломающему релизу — заметки о миграции
  ([get-started.mdx](https://github.com/hey-api/hey-api/blob/main/web/src/content/docs/docs/openapi/typescript/get-started.mdx)).
  Отдельный пакет `@hey-api/client-fetch` (0.13.1, 2025-06-12) больше не нужен:
  клиент генерируется в выходной каталог.
- Что генерируется (проверено,
  `-p @hey-api/client-fetch @tanstack/react-query`): 17 файлов, ~2600 строк —
  `sdk.gen.ts` (функции по `operationId`), `types.gen.ts`, `client/`, `core/`,
  `@tanstack/react-query.gen.ts`.
- Ошибки: `{ data, error, request, response }` или исключение при
  `throwOnError: true`. Тип ошибок — карта по статусу (`CreateBookingErrors =
  { 404: NotFoundError; 409: ConflictError; 422: ValidationError }`), но
  `error` в ответе — объединение тел без статуса; статус — в `response.status`.
- TanStack Query: плагин генерирует `listEventTypesOptions()`,
  `listEventTypesQueryKey()`, `createBookingMutation()` для `useQuery`/
  `useMutation`; мутации и запросы вызывают SDK с `throwOnError: true`, так что
  `error` мутации — тело ошибки без статуса.
- Тесты: плагин MSW — в статусе «in progress»
  ([plugins/msw.mdx](https://github.com/hey-api/hey-api/blob/main/web/src/content/docs/docs/openapi/typescript/plugins/msw.mdx)).

### orval

- Версия 8.51.0 (2026-11-30), релизы примерно раз в неделю (8.46–8.51 за
  октябрь–ноябрь 2026) ([npm](https://www.npmjs.com/package/orval),
  [репозиторий](https://github.com/orval-labs/orval)). MIT, ~6,7 тыс. звёзд,
  последний коммит 2026-12-03, ~4,2 млн загрузок в неделю. Мажорная версия 8 —
  semver-стабильная. Тяжёлый: тянет все `@orval/*` (axios, angular, swr, zod,
  mock, mcp…) и esbuild; на диске ~7,7 МБ против 260 КБ у openapi-fetch.
- Что генерируется (проверено): с `client: 'fetch'` — один файл ~590 строк
  (типы схем, по функции и `get…Url()` на операцию); с `client: 'react-query',
  httpClient: 'fetch'` — ~1200 строк, плюс хуки `useListEventTypes`,
  `useCreateBooking`, `get…QueryOptions`, `get…QueryKey`.
- Ошибки: по умолчанию ответ — объединение по статусу,
  `includeHttpResponseReturnType` по умолчанию `true`; «`forceSuccessResponse` —
  бросать на ответах-ошибках вместо возврата», по умолчанию `false`
  ([reference/configuration/output.mdx](https://github.com/orval-labs/orval/blob/master/docs/content/docs/reference/configuration/output.mdx),
  [guides/fetch-client.mdx](https://github.com/orval-labs/orval/blob/master/docs/content/docs/guides/fetch-client.mdx)).
  Для нашего контракта `createBookingResponse` — объединение
  `{status: 201, data: Booking}`, `{status: 404, data: NotFoundError}`,
  `{status: 409, data: ConflictError}` и `{status: 422, data: ValidationError}`
  (+ `headers`); проверка `r.status === 422` сужает `r.data` до
  `ValidationError` (проверено `tsc`).
- Оговорки по коду: необъявленный статус (500) приводится к объединению через
  `as` и в типах не виден; тело читается `JSON.parse(await res.text())`, так
  что не-JSON ответ (например, текстовая 502 от прокси) бросит `SyntaxError`.
- TanStack Query: в режиме `react-query` + `fetch` хуки по умолчанию
  **не бросают** на 4xx — мутация «успешна» с `data.status === 409`, а
  объявленный тип `TError = NotFoundError | ConflictError | ValidationError`
  при этом никогда не наступает. Чтобы `error` был настоящим, нужен
  `forceSuccessResponse: true` (тогда теряется размеченное объединение) или
  свой `mutator`.
- Моки: `mock: true` генерирует обработчики MSW и данные на faker — новые
  зависимости `msw` и `@faker-js/faker`
  ([guides/msw.mdx](https://github.com/orval-labs/orval/blob/master/docs/content/docs/guides/msw.mdx)).

## Сравнение

| | openapi-fetch (+ openapi-react-query) | @hey-api/openapi-ts | orval (`client: 'fetch'`) |
|---|---|---|---|
| Последняя версия | 0.17.0 / 0.5.4, 2026-02-11 | 0.99.0, 2026-06-22 (дальше — `next`) | 8.51.0, 2026-11-30 |
| Стабильность версий | 0.x, релизы редкие | 0.x, «закрепите точную версию», частые ломающие | 8.x, semver, еженедельно |
| Загрузок в неделю | ~17,4 млн | ~7,5 млн | ~4,2 млн |
| Генерируется ли клиент | нет — общая библиотека над `schema.d.ts` | да, 17 файлов ~2600 строк | да, 1 файл ~590 строк |
| Шаг в `mise run gen` | не меняется | `openapi-ts` с конфигом вместо `openapi-typescript` | `orval` с конфигом вместо `openapi-typescript` |
| Ошибки 404/409/422 | `error`: объединение тел, статус в `response` | `error`: объединение тел, статус в `response`; или исключение | объединение `{status, data}`, сужается по статусу |
| Необъявленный статус / не-JSON | `error` — строка | `error` — тело или текст | 500 скрыт `as`; не-JSON — исключение |
| TanStack Query | отдельный пакет, хуки `$api.useQuery` | плагин: `…Options()`, `…Mutation()` | хуки есть, но с `fetch` не бросают на 4xx |
| Нынешние тесты с `vi.stubGlobal` | ломаются: `Request` с относительным URL, `fetch` запомнен при создании | ломаются: `Request` с относительным URL | работают без изменений |
| Зависимость на диске | ~260 КБ | ~5,1 МБ | ~7,7 МБ |

## Объём изменений по вариантам

Общее для генераторов (hey-api, orval): новая devDependency с конфигом;
сгенерированные файлы — в `gen:check` (список `files` в `mise.toml`), в список
«Generated, never edit by hand» в `AGENTS.md`, в `ignorePatterns` в
`frontend/.oxlintrc.json` и `frontend/.oxfmtrc.json`; проверить `knip`
(неиспользуемые экспорты сгенерированного кода) и `typos` на сгенерированных
описаниях. `schema.d.ts` и `openapi-typescript` уходят, если типы берутся из
генератора.

- **orval, `client: 'fetch'`.** `client.ts` сохраняет нынешний интерфейс для
  страниц (`listEventTypes`, `getEventType → null` при 404, `createBooking →
  Result`), но внутри — вызовы сгенерированных функций и `switch (r.status)`;
  исчезают строки путей, `as T` и `response.json()`. Страницы не меняются.
  Тесты не меняются (подтверждено опытом на `toHaveBeenCalledWith`). Для
  необъявленных статусов в `client.ts` нужна ветка `default` с исключением.
- **openapi-fetch.** `gen` не меняется. `client.ts`: `createClient<paths>({
  baseUrl, fetch: (r) => globalThis.fetch(r) })`, вызовы `client.GET(...)`/
  `client.POST(...)`, ветвление по `response.status`; размер примерно тот же.
  Тесты: `baseUrl` должен быть абсолютным в тестах (например,
  `location.origin`), помощники `stubApi` во всех 5 файлах — разбирать
  `Request` (`input.url`, `input.method`, `await input.json()`), а проверки
  `toHaveBeenCalledWith(путь, {method, body})` переписать. Альтернатива — MSW
  (новая зависимость и переделка тех же помощников).
- **hey-api.** Конфиг `openapi-ts.config.ts`, 17 сгенерированных файлов.
  `client.ts` — тонкий слой над `sdk.gen.ts` либо страницы переходят на
  `…Options()`/`…Mutation()` плагина. Тесты — как у openapi-fetch: абсолютный
  `baseUrl` (`client.setConfig` в `src/test/setup.ts`) и разбор `Request`;
  `fetch` берётся на каждый запрос, так что `vi.stubGlobal` после импорта
  работает.

## Рекомендация (основа обсуждения в #39)

**orval 8.x, `client: 'fetch'`, без хуков; `client.ts` остаётся переходником к
`Result`.** Довод — он закрывает требование «сгенерированный SDK одной
командой» буквально (функции по `operationId`), его модель ошибок ложится на
наш `Result` без потерь (статус и тело вместе), а тесты и страницы не
меняются. Это самое маленькое изменение из тех, что выполняют требование.

Компромиссы, которые стоит обсудить:

- **Вес и шум.** Тяжёлая devDependency и ~590 строк сгенерированного кода
  против 0 у openapi-fetch. Если в #39 решат, что типизированный общий клиент
  над сгенерированными типами — это и есть «сгенерированный SDK», openapi-fetch
  дешевле в зависимостях, но дороже в тестах.
- **Хуки TanStack Query.** Не генерировать: с `fetch` они не бросают на 4xx и
  объявляют неверный `TError`; ключи и `queryFn` у нас уже свои и простые.
- **Необъявленные статусы.** Сгенерированный код прячет 500 за `as`;
  обработку оставить в `client.ts` (как сейчас — исключение).
- **Если важнее всего богатая интеграция с TanStack Query** — hey-api с
  плагином, но с ценой 0.x (точная версия, миграции) и переделкой тестов.
