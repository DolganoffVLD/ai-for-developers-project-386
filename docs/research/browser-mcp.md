# Playwright MCP и Chrome DevTools MCP

Исследование к тикету #45 (карта #36). Дата: 2026-12-03. Выводы ниже —
рекомендации; решение принимает владелец.

## Вопрос

Как подключить к проекту Playwright MCP и Chrome DevTools MCP: пакеты, версии и
их закрепление, формат проектного `.mcp.json`, требования к машине,
переиспользование браузера из `mise install`, headless и изоляция профиля,
конфликты с e2e и `mise run dev`, какой сервер для какой задачи.

## Коротко

- Оба сервера запускаются через `npx` с точной версией в проектном `.mcp.json`:
  `@playwright/mcp@0.0.86` и `chrome-devtools-mcp@1.15.0`.
- Playwright MCP с флагом `--browser chromium` использует тот же Chrome for
  Testing, который ставит `mise install`. Без этого флага он ищет установленный
  Google Chrome.
- Chrome DevTools MCP работает только с Google Chrome или Chrome for Testing и
  по умолчанию запускает системный Google Chrome (канал stable). Значит, на
  машине нужен Google Chrome.
- Рекомендуемые флаги для обоих серверов: `--headless --isolated`. У Chrome
  DevTools MCP ещё стоит отключить телеметрию и CrUX.
- С e2e и `mise run dev` они не конфликтуют. Серверы работают по stdio и портов
  не открывают, а e2e поднимает свой сервер на порту 4180 со своей временной
  базой.
- Playwright MCP подходит для прохождения сценариев (запись гостя) и для
  заготовок e2e-тестов. Chrome DevTools MCP — для отладки: консоль с source
  maps, сеть, трассы производительности, Lighthouse, память.

## Версии

| Пакет | Версия | Дата выпуска | Зависимости и движок |
|---|---|---|---|
| [`@playwright/mcp`](https://www.npmjs.com/package/@playwright/mcp) | 0.0.86 (`latest`) | 2026-11-18 | `playwright`/`playwright-core` 1.66.0-alpha-2026-11-18, Node ≥ 20 |
| [`chrome-devtools-mcp`](https://www.npmjs.com/package/chrome-devtools-mcp) | 1.15.0 (`latest`) | 2026-12-02 | puppeteer; Node `^20.19.0 \|\| ^22.12.0 \|\| >=23` |
| `@playwright/test` в `frontend/package.json` | 1.65.1 | — | Chromium ревизии 1255 (Chrome for Testing 159.0.8154.6) |

Источник: `npm view <пакет> version time engines dependencies` от 2026-12-03 и
`browsers.json` из пакетов `playwright-core@1.65.1` и
`playwright-core@1.66.0-alpha-2026-11-18`.

Node из `mise.toml` (26.14.0) подходит обоим серверам. Учтите, что Claude Code
запускает `npx` из своего `PATH`. Если оболочка, в которой запущен агент, не
активирована через mise, используется системный Node.

## Как закрепить версии

Рекомендация: указать точную версию прямо в аргументах `npx` в `.mcp.json`
(`@playwright/mcp@0.0.86`), а не `@latest`, как в README обоих проектов. Это
самый короткий путь: в `package.json` ничего не добавляется, `npm ci` в CI не
ставит лишнего, Knip не ругается на неиспользуемую зависимость. Обновлять версию
придётся вручную.

Альтернатива — добавить оба пакета в `devDependencies` корневого `package.json`
и запускать `npx --no -- playwright-mcp`. Тогда версия попадёт в
`package-lock.json`, но пакеты будут ставиться в CI, а Knip придётся объяснять,
зачем они нужны (исключение в `knip.jsonc`). Ради двух dev-инструментов агента
это лишнее.

Флаг `-y` нужен, чтобы `npx` не спрашивал подтверждения при первой загрузке
пакета: процесс MCP-сервера не интерактивный.

## Пример `.mcp.json`

```json
{
  "mcpServers": {
    "playwright": {
      "command": "npx",
      "args": [
        "-y",
        "@playwright/mcp@0.0.86",
        "--headless",
        "--isolated",
        "--browser",
        "chromium"
      ]
    },
    "chrome-devtools": {
      "command": "npx",
      "args": [
        "-y",
        "chrome-devtools-mcp@1.15.0",
        "--headless",
        "--isolated",
        "--no-usage-statistics",
        "--no-performance-crux"
      ],
      "env": { "CHROME_DEVTOOLS_MCP_NO_UPDATE_CHECKS": "1" }
    }
  }
}
```

Что делают флаги:

- `--headless` — без окна браузера. Оба сервера по умолчанию запускают браузер с
  окном. В headless-режиме Playwright MCP по умолчанию ставит окно 1280×720.

- `--isolated` — профиль в памяти (Playwright) или во временном каталоге,
  который удаляется после закрытия браузера (Chrome DevTools). Без флага:
  - Playwright MCP хранит профиль в
    `~/Library/Caches/ms-playwright/mcp-{channel}-{workspace-hash}` (на macOS).
    Профиль один на рабочий каталог, и два параллельных агента в одном каталоге
    будут конфликтовать — так написано в README;
  - Chrome DevTools MCP хранит профиль в
    `$HOME/.cache/chrome-devtools-mcp/chrome-profile`, общем для всех проектов.

  Для проекта без входа в систему (гость записывается без аккаунта, ADR 0005)
  сохранять профиль незачем.

- `--browser chromium` — Playwright MCP берёт Chrome for Testing из кэша
  Playwright, а не системный Chrome (подробнее в разделе ниже).

- `--no-usage-statistics` — отключает сбор статистики Google, который у Chrome
  DevTools MCP включён по умолчанию.

- `--no-performance-crux` — не отправлять URL из трасс производительности в
  Google CrUX API. Для `localhost` эти данные всё равно бесполезны.

- `CHROME_DEVTOOLS_MCP_NO_UPDATE_CHECKS` — не проверять npm на новые версии:
  версия закреплена.

Если разработчику нужно видеть окно браузера, он может переопределить сервер у
себя в local scope, не меняя файл в репозитории. Local scope в Claude Code
приоритетнее project scope при совпадении имени:

```sh
claude mcp add --scope local playwright -- \
  npx -y @playwright/mcp@0.0.86 --isolated --browser chromium
```

## Как Claude Code читает `.mcp.json`

По [документации Claude Code](https://code.claude.com/docs/en/mcp):

- Файл лежит в корне проекта, в формате
  `{"mcpServers": {"<имя>": {"command", "args", "env"}}}`, и коммитится в
  репозиторий. Его же создаёт `claude mcp add --scope project`.
- В интерактивной сессии Claude Code один раз на рабочий каталог спрашивает,
  разрешить ли серверы из `.mcp.json`. Без вопроса они загружаются в
  `claude -p`, в Agent SDK и в режиме `bypassPermissions` со
  `skipDangerousModePermissionPrompt`.
- Ответ можно сбросить командой `claude mcp reset-project-choices`, а заранее
  разрешить — настройками `enableAllProjectMcpServers` или
  `enabledMcpjsonServers`. Разрешения из настроек действуют только в доверенном
  каталоге.
- В `command`, `args` и `env` раскрываются `${VAR}` и `${VAR:-default}`. В
  примере выше это не нужно: адрес приложения агент получает в запросе, а не в
  конфиге.
- Порядок приоритета при одинаковом имени сервера: local, затем project
  (`.mcp.json`), затем user, затем плагины.

Для других агентов формат свой. Например, Codex читает `[mcp_servers.<имя>]` с
теми же `command`/`args`/`env` из `~/.codex/config.toml` или из проектного
`.codex/config.toml`, но проектный файл — только для доверенных проектов
([документация Codex](https://learn.chatgpt.com/docs/extend/mcp?surface=cli)).
Рекомендация: сейчас ограничиться `.mcp.json` для Claude Code.

## Что нужно на машине

- Node (из `mise install`) и доступ к npm при первом запуске `npx`.
- Для Playwright MCP с `--browser chromium` — Chromium из `mise install` (задача
  `setup` выполняет `playwright install chromium`). Больше ничего не нужно.
- Для Chrome DevTools MCP — установленный Google Chrome текущей стабильной
  версии. README: «officially supports Google Chrome and Chrome for Testing
  only» и требует «Chrome current stable version or newer». Сервер запускает
  канал `stable`, по умолчанию сам находит системный Chrome. Можно указать путь
  к Chrome for Testing через `--executablePath`, но путь зависит от машины и
  ревизии, поэтому в проектный конфиг его лучше не класть.

## Можно ли переиспользовать браузер из `mise install`

Для Playwright MCP можно, но только с флагом `--browser chromium`:

- Без флага Playwright MCP по умолчанию выбирает канал `chrome`, то есть
  установленный Google Chrome. Это видно в исходниках: `validateBrowserConfig` в
  `playwright-core/lib/coreBundle.js` 1.66.0-alpha ставит `channel = "chrome"`,
  если браузер не задан.
- `--browser chromium` превращается в канал `chrome-for-testing`, а это
  псевдоним Chromium из кэша Playwright
  (`~/Library/Caches/ms-playwright/chromium-<ревизия>`). Туда же его ставит
  `mise install`.
- Сейчас ревизии совпадают: и `playwright-core@1.65.1` (наш `@playwright/test`),
  и `1.66.0-alpha-2026-11-18` (внутри `@playwright/mcp@0.0.86`) ожидают
  `chromium` ревизии 1255. Проверено 2026-12-03:
  `@playwright/mcp@0.0.86 --headless --isolated --browser chromium` открыл
  страницу через `browser_navigate` и ничего не скачивал. В кэше остались те же
  `chromium-1255` и `chromium_headless_shell-1255`.
- Совпадение не гарантировано: `@playwright/mcp` тянет свою версию Playwright.
  Рекомендация: при обновлении любой из двух версий сверять ревизию `chromium` в
  `node_modules/playwright-core/browsers.json` и в пакете MCP. Если ревизии
  разошлись, недостающую можно поставить командой
  `npx -y @playwright/mcp@<версия> install-browser chromium` (поддерживается в
  `cli.js`) или подобрать версию MCP под `@playwright/test`.

Chrome DevTools MCP браузер Playwright по умолчанию не использует (см. выше).
Проверено 2026-12-03: `chrome-devtools-mcp@1.15.0 --headless --isolated` открыл
страницу через `new_page` в системном Google Chrome 158.

## Конфликты с e2e и `mise run dev`

- Порты. По stdio (так их запускает `.mcp.json`) серверы портов не открывают.
  `--port` у Playwright MCP нужен только для HTTP/SSE-транспорта. `mise run dev`
  занимает `$PORT` (8080) и `$VITE_PORT` (5173), e2e — 4180
  (`frontend/playwright.config.ts`), так что пересечений нет.
- Данные. e2e запускает собранный `bin/server` с базой во временном каталоге
  (`call-calendar-e2e.db`), а `mise run dev` — с `data/app.db`. Агент через MCP
  ходит в dev-приложение: рекомендуемый адрес `http://127.0.0.1:5173` (или
  `$VITE_PORT` из `.env`), Vite проксирует `/api` на бэкенд. Записи, созданные
  агентом, попадают в dev-базу и e2e не мешают.
- Браузеры. e2e и MCP запускают отдельные процессы браузера. С `--isolated` у
  них нет общего профиля, а значит, нет и блокировки каталога профиля.
- Мусор в репозитории. Playwright MCP складывает снимки и скриншоты без явного
  имени в `.playwright-mcp/` в текущем каталоге (функция `outputDir` в
  `coreBundle.js`). Рекомендация: добавить `.playwright-mcp/` в `.gitignore`
  вместе с `.mcp.json`. Другой вариант — `--output-dir` во временный каталог.

## Какой сервер для какой задачи

| Задача | Сервер | Почему |
|---|---|---|
| Пройти пользовательский сценарий (запись гостя, страницы владельца) и записать результат | Playwright MCP | Работает по дереву доступности (`browser_snapshot`), без скриншотов; после каждого действия показывает выполненный код Playwright — это готовая заготовка для e2e |
| Проверить, что вёрстка и тексты на месте, сделать скриншот | любой; по умолчанию Playwright MCP | Оба умеют `snapshot` и `screenshot` |
| Разобрать ошибку в консоли или неудачный запрос к `/api` | Chrome DevTools MCP | `list_console_messages` со стеком по source maps, `list_network_requests`/`get_network_request` |
| Производительность, LCP, Lighthouse | Chrome DevTools MCP | `performance_start_trace`/`performance_analyze_insight`, `lighthouse_audit` |
| Утечки памяти | Chrome DevTools MCP | Инструменты heap snapshot |
| Подменить ответ API | Chrome DevTools MCP (`--category-network-mocks`) или Playwright MCP (`--caps=network`) | У обоих это включается отдельно |

У Playwright MCP есть дополнительные возможности за `--caps` (`devtools`,
`network`, `storage`, `testing`, `vision`, `pdf`). Рекомендация: не включать их,
пока нет задачи. Отладку отдавать Chrome DevTools MCP, чтобы роли не
пересекались.

Ещё одно наблюдение. В README Playwright MCP прямо сказано, что агентам для кода
часто удобнее
[Playwright CLI со skills](https://github.com/microsoft/playwright-cli): он
тратит меньше токенов. MCP там советуют для долгих исследовательских сессий с
постоянным состоянием браузера. Владелец уже выбрал MCP, так что это лишь повод
вернуться к вопросу, если контекст агента начнёт переполняться.

## Предложения для заметки в `docs/agents/`

- Перед работой с браузером запустить `mise run dev` и открыть
  `http://127.0.0.1:$VITE_PORT` (по умолчанию 5173).
- Сценарии проходить через Playwright MCP, отладку консоли, сети и
  производительности — через Chrome DevTools MCP.
- Для Chrome DevTools MCP нужен установленный Google Chrome. Если его нет,
  пользоваться только Playwright MCP.
- После прохождения сценария, которого нет в e2e, переносить показанный
  Playwright-код в `frontend/e2e/`.

## Источники

- [microsoft/playwright-mcp](https://github.com/microsoft/playwright-mcp):
  README пакета `@playwright/mcp@0.0.86` — разделы Configuration и User profile.
- [`@playwright/mcp` на npm](https://www.npmjs.com/package/@playwright/mcp):
  версии и даты по `npm view`, 2026-12-03.
- Исходники `playwright-core@1.66.0-alpha-2026-11-18`, файл `lib/coreBundle.js`:
  `validateBrowserConfig`, `resolveBrowserParam`, `outputDir`. Файлы
  `browsers.json` из `playwright-core@1.65.1` и `1.66.0-alpha-2026-11-18`.
- [ChromeDevTools/chrome-devtools-mcp](https://github.com/ChromeDevTools/chrome-devtools-mcp):
  README,
  [docs/configuration.md](https://github.com/ChromeDevTools/chrome-devtools-mcp/blob/main/docs/configuration.md),
  [docs/tool-reference.md](https://github.com/ChromeDevTools/chrome-devtools-mcp/blob/main/docs/tool-reference.md),
  [docs/client-configurations.md](https://github.com/ChromeDevTools/chrome-devtools-mcp/blob/main/docs/client-configurations.md)
  — ветка `main` на 2026-12-03.
- [`chrome-devtools-mcp` на npm](https://www.npmjs.com/package/chrome-devtools-mcp):
  версия 1.15.0 от 2026-12-02.
- [Claude Code: Connect Claude Code to tools via MCP](https://code.claude.com/docs/en/mcp):
  project scope, `.mcp.json`, подтверждение серверов, раскрытие переменных,
  приоритет scope.
- [Codex: MCP](https://learn.chatgpt.com/docs/extend/mcp?surface=cli):
  `config.toml`, проектный `.codex/config.toml`.
- Локально: `mise.toml` (задача `setup`, демоны `backend` и `frontend`),
  `frontend/playwright.config.ts`, `frontend/vite.config.ts`,
  `frontend/package.json`, `.gitignore`.
- Проверка запуском 2026-12-03 на macOS (arm64), Node 26.3: оба сервера через
  `npx` с флагами `--headless --isolated` (плюс `--browser chromium` и
  `--no-usage-statistics` соответственно), один вызов инструмента по stdio.
