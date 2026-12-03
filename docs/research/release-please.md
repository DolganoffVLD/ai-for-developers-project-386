# release-please в этом репозитории

Исследование к
[#38](https://github.com/DolganoffVLD/ai-for-developers-project-386/issues/38)
(карта —
[#36](https://github.com/DolganoffVLD/ai-for-developers-project-386/issues/36)).
Дата: 2026-12-03. Решения принимаются позже: параметры — в
[#40](https://github.com/DolganoffVLD/ai-for-developers-project-386/issues/40),
чек-лист владельца — в
[#41](https://github.com/DolganoffVLD/ai-for-developers-project-386/issues/41).
Ниже — факты и рекомендации.

## Вопрос

Как подключить release-please через release-please-action к репозиторию, где
Go-бэкенд и npm-workspace фронтенда, релиз один на весь репозиторий, а версии
пока нет: версия action, формат конфигурации, `release-type`, запуск
проверок на release-PR при `GITHUB_TOKEN` и обходы, права и настройки
репозитория, отношение к merge-коммитам и коммитам не по Conventional Commits,
совместимость с commitlint и pin по SHA.

## Короткий ответ

- **Action:** `googleapis/release-please-action` v5.0.0 (2026-04-22, коммит
  `45996ed1f6d02564a971a2fa1b5860e934307cf7`, рантайм `node24`, внутри
  release-please 17.6.0). README action до сих пор показывает `@v4`.
- **Конфигурация:** manifest — `release-please-config.json` и
  `.release-please-manifest.json` в корне, один пакет `"."`.
- **`release-type`:** рекомендация — `simple`. Он трогает только
  `CHANGELOG.md` (и `version.txt`, если такой файл есть). `node` вдобавок
  пишет `version` в корневые `package.json` и `package-lock.json`; `go`
  обновляет только `CHANGELOG.md`.
- **Проверки на release-PR:** с `GITHUB_TOKEN` пуш ветки release-PR
  `check.yml` **не запускает**. Рекомендация без секретов — после action
  вызывать `gh workflow run check.yml --ref <ветка release-PR>`:
  `workflow_dispatch` от `GITHUB_TOKEN` запускается. Альтернативы — PAT или
  GitHub App.
- **Настройки:** включить «Allow GitHub Actions to create and approve pull
  requests» (сейчас выключено). Workflow просит `contents`, `pull-requests`,
  `issues: write` (и `actions: write` для варианта с `workflow_dispatch`).
- **Merge-коммиты:** коммиты «Merge pull request …» release-please пропускает
  как неразобранные, а коммиты ветки PR попадают в changelog по одному.
  `BEGIN_COMMIT_OVERRIDE` при обычном merge не работает.
- **commitlint:** коммит release-PR `chore(main): release X.Y.Z` проходит
  `config-conventional`. Зато сгенерированный `CHANGELOG.md` **ломает
  `mise run check`**: rumdl (MD012, MD013) и typos (короткие SHA). Нужно
  узкое исключение `CHANGELOG.md` с согласия владельца.
- **Pin по SHA:** работает как с любым action; в репозитории это пока не
  обязательно (`sha_pinning_required: false`), но `check.yml` уже так делает.

## Источники

| Источник | Что взято | Версия или дата |
|---|---|---|
| [release-please-action README](https://github.com/googleapis/release-please-action/blob/main/README.md) | входы, выходы, права, предупреждение о `GITHUB_TOKEN` | ветка `main`, прочитано 2026-12-03 |
| [release-please-action v5.0.0](https://github.com/googleapis/release-please-action/releases/tag/v5.0.0) | версия, `node24`, release-please 17.6.0 | 2026-04-22 |
| [`action.yml`](https://github.com/googleapis/release-please-action/blob/main/action.yml) | входы, `runs.using: node24` | v5.0.0 |
| [`src/index.ts` action](https://github.com/googleapis/release-please-action/blob/main/src/index.ts) | выходы `prs_created`, `pr` | `main` |
| [release-please README](https://github.com/googleapis/release-please/blob/main/README.md) | release-PR, squash и merge, `Release-As`, releasable units | `main`; последний релиз v17.11.2 (2026-08-24) |
| [manifest-releaser.md](https://github.com/googleapis/release-please/blob/main/docs/manifest-releaser.md) | формат конфигурации и манифеста, `bootstrap-sha` | `main` |
| [customizing.md](https://github.com/googleapis/release-please/blob/main/docs/customizing.md) | `extra-files`, стратегии версий, заголовок PR | `main` |
| [`schemas/config.json`](https://github.com/googleapis/release-please/blob/main/schemas/config.json) | `include-v-in-tag`, `include-component-in-tag`, `initial-version`, `changelog-sections` | `main` |
| Исходники release-please: [`strategies/simple.ts`](https://github.com/googleapis/release-please/blob/main/src/strategies/simple.ts), [`go.ts`](https://github.com/googleapis/release-please/blob/main/src/strategies/go.ts), [`node.ts`](https://github.com/googleapis/release-please/blob/main/src/strategies/node.ts), [`base.ts`](https://github.com/googleapis/release-please/blob/main/src/strategies/base.ts), [`manifest.ts`](https://github.com/googleapis/release-please/blob/main/src/manifest.ts), [`commit.ts`](https://github.com/googleapis/release-please/blob/main/src/commit.ts), [`github.ts`](https://github.com/googleapis/release-please/blob/main/src/github.ts), [`util/pull-request-title.ts`](https://github.com/googleapis/release-please/blob/main/src/util/pull-request-title.ts), [`util/branch-name.ts`](https://github.com/googleapis/release-please/blob/main/src/util/branch-name.ts) | какие файлы обновляются, начальная версия, разбор коммитов, имя ветки и заголовок PR | `main`, 2026-12-03 |
| [GitHub Docs: Triggering a workflow from a workflow](https://docs.github.com/en/actions/how-tos/write-workflows/choose-when-workflows-run/trigger-a-workflow) | события от `GITHUB_TOKEN` не запускают workflow, исключения | прочитано 2026-12-03 |
| [GitHub Changelog: Bot-created pull requests can run workflows if approved](https://github.blog/changelog/2026-06-11-bot-created-pull-requests-can-run-workflows-if-approved/) | `pull_request` от бота — запуск после одобрения | 2026-06-11 |
| [GitHub Docs: Managing GitHub Actions settings for a repository](https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/enabling-features-for-your-repository/managing-github-actions-settings-for-a-repository) | «Allow GitHub Actions to create and approve pull requests», права `GITHUB_TOKEN` по умолчанию, требование pin по SHA | прочитано 2026-12-03 |
| [actions/create-github-app-token](https://github.com/actions/create-github-app-token) | токен GitHub App | v3.4.0 (2026-11-18), коммит `f418cff399f7aef4c2f0ad47e25ca7a6abbdd6fc` |
| [commitlint `is-ignored/src/defaults.ts`](https://github.com/conventional-changelog/commitlint/blob/master/%40commitlint/is-ignored/src/defaults.ts) | какие коммиты commitlint пропускает | `master` |
| `gh api repos/DolganoffVLD/ai-for-developers-project-386/actions/permissions/workflow` и `…/actions/permissions` | текущие настройки репозитория | 2026-12-03 |

## Контекст репозитория

- `.github/workflows/check.yml` запускается на `push` во **все** ветки
  (`branches: ["**"]`), на `schedule` и `workflow_dispatch`; `permissions:
  contents: read`; actions закреплены по SHA с комментарием версии. Шаг
  commitlint выполняется только для `push` не в `main`:
  `commitlint --from origin/main --to HEAD`.
- `.github/workflows/hexlet-check.yml` (не трогать) запускается на `push` во
  все ветки **и теги**.
- `commitlint.config.mjs` — `@commitlint/config-conventional`
  (`@commitlint/cli` 21.3.0).
- Корневой `package.json` — `private`, workspace `frontend`, поля `version`
  нет; `frontend/package.json` тоже без `version`; `backend/go.mod` — модуль
  без версии (у Go версия живёт только в тегах).
- История `main`: 65 коммитов, из них 17 merge-коммитов «Merge pull request
  #N from …» (PR вливаются merge-коммитом), остальные — по Conventional
  Commits; `feat`/`fix` — 20. Тегов и релизов нет.
- Настройки (2026-12-03): `default_workflow_permissions: read`,
  `can_approve_pull_request_reviews: false`, `sha_pinning_required: false`,
  защиты ветки `main` нет, разрешены merge, squash и rebase.

## Версия action и pin по SHA

Последний релиз — v5.0.0 от 2026-04-22: переход на `node24` (единственное
ломающее изменение) и release-please 17.6.0. Плавающий тег `v5` и тег
`v5.0.0` указывают на один коммит
`45996ed1f6d02564a971a2fa1b5860e934307cf7`. Предыдущая — v4.4.1
(2026-04-13). Сама библиотека release-please ушла дальше (v17.11.2,
2026-08-24), но в action упакован собранный `dist`, так что работает версия,
с которой он собран.

Pin в стиле `check.yml`:

```yaml
# v5.0.0
- uses: googleapis/release-please-action@45996ed1f6d02564a971a2fa1b5860e934307cf7
```

В `check.yml` версия стоит комментарием в конце той же строки; здесь она
перенесена на строку выше только ради ширины строк в документе.

Настройка «Require actions to be pinned to a full-length commit SHA»
сейчас выключена; если её включить, `hexlet-check.yml` с `actions/checkout@v7`
и `hexlet/project-action@release` перестанет работать, а править его нельзя.
Поэтому pin — соглашение, а не настройка.

## Формат конфигурации

Action с входом `release-type` работает без файлов, но тогда, по README,
другие настройки недоступны. Для `bootstrap-sha`, `initial-version`,
`changelog-sections` и тегов нужен manifest: action по умолчанию читает
`release-please-config.json` и `.release-please-manifest.json` из корня
целевой ветки, оба файла должны уже лежать в `main`.

`release-please-config.json` (пример под рекомендации ниже; комментариев JSON
не допускает, пояснения — после блока):

```json
{
  "$schema": "https://raw.githubusercontent.com/googleapis/release-please/main/schemas/config.json",
  "bootstrap-sha": "<полный SHA коммита main, после которого начинается первый changelog>",
  "packages": {
    ".": {
      "release-type": "simple",
      "include-component-in-tag": false,
      "initial-version": "0.1.0",
      "changelog-sections": [
        { "type": "feat", "section": "Новое" },
        { "type": "fix", "section": "Исправления" },
        { "type": "perf", "section": "Производительность" },
        { "type": "revert", "section": "Откаты" },
        { "type": "docs", "section": "Документация", "hidden": true },
        { "type": "refactor", "section": "Рефакторинг", "hidden": true },
        { "type": "test", "section": "Тесты", "hidden": true },
        { "type": "build", "section": "Сборка", "hidden": true },
        { "type": "ci", "section": "CI", "hidden": true },
        { "type": "chore", "section": "Прочее", "hidden": true }
      ]
    }
  }
}
```

`.release-please-manifest.json` до первого релиза:

```json
{}
```

Пояснения:

- **`"."`** — корень репозитория, один релиз на всё. Ключ — каталог, не файл.
- **Теги.** По умолчанию `include-v-in-tag: true`, а
  `include-component-in-tag` в manifest — `true`. У `simple` без
  `package-name` компонента нет, тег и так `v0.1.0`; явное `false` защищает
  от тега вида `<имя>-v0.1.0`, если позже появится `package-name` или
  `release-type: node`, который берёт имя из `package.json`.
- **Начальная версия.** Если в манифесте версии нет или там `0.0.0`,
  release-please берёт `initial-version`, без неё — `1.0.0`
  (`base.ts`, `initialReleaseVersion`; `manifest.ts` пропускает `0.0.0`).
  Документация manifest-releaser упоминает «0.1.0 для node» — по коду это
  устарело. Для `0.x` есть `bump-minor-pre-major` и
  `bump-patch-for-minor-pre-major`. Разовая версия — футер `Release-As: X.Y.Z`
  в теле коммита или `release-as` в конфиге (его потом надо убрать).
- **`bootstrap-sha`.** Без него первый release-PR соберёт всю историю
  (до `commit-search-depth`, по умолчанию 500 — у нас 65 коммитов), включая
  `feat(auth)`, которые потом откатили (`revert(auth)` в `1f0ed4c`). Коммит
  с этим SHA в changelog **не входит** (граница исключающая). После первого
  слитого release-PR значение игнорируется.
- **`changelog-sections`.** Записи changelog — это описания коммитов, то есть
  по-русски; заголовки разделов по умолчанию английские (`Features`, `Bug
  Fixes` и т. д.). Русские заголовки — пример выше; язык выбирается в #40.
- В JSON-схеме есть ещё `pull-request-title-pattern` (по умолчанию
  `chore${scope}: release${component} ${version}`), `draft-pull-request`,
  `changelog-type: github` и другие — для текущей задачи не нужны.

## Какой `release-type`

Все три стратегии создают `CHANGELOG.md`, если его нет. Различаются
остальные файлы (по исходникам `src/strategies/*.ts`):

| Тип | Что обновляет | Плюсы | Минусы |
|---|---|---|---|
| `simple` | `CHANGELOG.md`; `version.txt` (имя меняется через `version-file`), только если файл уже есть | не зависит от языка, не трогает npm- и Go-файлы | версия видна только в тегах, манифесте и changelog (или заводим `version.txt`) |
| `go` | `CHANGELOG.md`; файл из `version-file`, если задан | то же, что `simple` | название вводит в заблуждение: фронтенд тоже в релизе |
| `node` | `CHANGELOG.md`, корневые `package.json` (добавит `version`), `package-lock.json` (`version` и `packages[""].version`), `npm-shrinkwrap.json`, `samples/package.json` если есть | версия в `package.json`; компонент — имя из `package.json` | правит `package-lock.json`, который в `AGENTS.md` числится генерируемым; `frontend/package.json` не трогает без `node-workspace` и отдельного пакета |

Рекомендация — `simple`: в репозитории не публикуется ни npm-пакет, ни
Go-модуль, а значит, версия в `package.json` ничего не даёт, зато `node`
добавил бы правки в генерируемый `package-lock.json`. Если версию нужно
показывать в приложении или в `package.json`, её дописывает `extra-files`
(аннотация `x-release-please-version` или `{"type": "json", "path":
"frontend/package.json", "jsonpath": "$.version"}`).

## Проверки на release-PR

### Почему с `GITHUB_TOKEN` они не запускаются

По умолчанию action использует `GITHUB_TOKEN`. GitHub: события, вызванные
`GITHUB_TOKEN`, новых запусков workflow не создают; исключения —
`workflow_dispatch`, `repository_dispatch` и (с 2026-06-11) `pull_request`
с `opened`/`synchronize`/`reopened`, но эти запуски ждут, пока человек
с правом записи нажмёт «Approve workflows to run». README action прямо
предупреждает: тег и release-PR, созданные release-please с `GITHUB_TOKEN`,
не запускают другие workflow, и для CI на release-PR советует PAT.

У нас `check.yml` слушает `push`, а не `pull_request`, поэтому release-PR
с `GITHUB_TOKEN` остаётся **совсем без проверок**: пуш в ветку
`release-please--branches--main` (имя по `util/branch-name.ts`) ничего не
запускает. По той же причине тег `v…` не запустит `hexlet-check.yml`, хотя
тот слушает теги. Для Хекслета это неважно: `hexlet-check` и так
запускается пушем в `main` при слиянии release-PR.

### Варианты

| Вариант | Как | Плюсы | Минусы |
|---|---|---|---|
| **A. `GITHUB_TOKEN` + `workflow_dispatch`** (рекомендация) | после action, если `prs_created == 'true'`, шаг `gh workflow run check.yml --ref <headBranchName>`; права `actions: write` | без секретов, ничего не истекает, проверки запускаются сами при каждом обновлении PR; `check.yml` уже умеет `workflow_dispatch`; результат привязан к коммиту и виден в PR | лишний шаг; шаг commitlint в `check.yml` пропускается (условие `event_name == 'push'`) — для коммита release-PR это не страшно; нужна настройка «Allow GitHub Actions to create and approve pull requests» |
| B. Fine-grained PAT владельца | секрет, например `RELEASE_PLEASE_TOKEN`, во вход `token`; права токена: Contents, Pull requests, Issues — Read and write | проще всего: `check.yml` запускается пушем в ветку как обычно, тег запускает `hexlet-check`; настройка про создание PR не нужна | токен с правами владельца живёт в секретах и истекает — надо обновлять; PR и коммиты от имени владельца |
| C. GitHub App | своё приложение на репозиторий, `actions/create-github-app-token@f418cff399f7aef4c2f0ad47e25ca7a6abbdd6fc # v3.4.0` с `client-id` (переменная) и `private-key` (секрет), токен — во вход `token` | токен короткоживущий, права минимальные, автор — бот приложения | больше всего ручной настройки (создать App, установить, хранить ключ) — для учебного проекта избыточно |
| D. `GITHUB_TOKEN` + `pull_request` | добавить в `check.yml` (или отдельный workflow) триггер `pull_request` | без секретов | каждый раз нужно вручную нажимать «Approve workflows to run»; обычные PR станут запускать проверки дважды (`push` и `pull_request`), если не ограничить условием |
| E. Ничего не делать | только `GITHUB_TOKEN` | минимум настройки | release-PR сливается без проверок; поломка (например, линтер на `CHANGELOG.md`, см. ниже) всплывёт уже в `main` |

### Пример workflow (вариант A)

`.github/workflows/release-please.yml`:

```yaml
name: release-please

on:
  push:
    branches: [main]

# Не отменяем начатый запуск: release-please должен довести PR или релиз до конца
concurrency:
  group: release-please
  cancel-in-progress: false

permissions: {}

jobs:
  release-please:
    runs-on: ubuntu-latest
    timeout-minutes: 10
    permissions:
      contents: write # ветка release-PR, теги и GitHub Release
      pull-requests: write # release-PR
      issues: write # метки autorelease: pending / tagged
      actions: write # workflow_dispatch для check.yml
    steps:
      # v5.0.0
      - id: release
        uses: googleapis/release-please-action@45996ed1f6d02564a971a2fa1b5860e934307cf7

      # Пуш от GITHUB_TOKEN не запускает check.yml, а workflow_dispatch — запускает
      - name: Проверки на ветке release-PR
        if: steps.release.outputs.prs_created == 'true'
        env:
          GH_TOKEN: ${{ github.token }}
          BRANCH: ${{ fromJSON(steps.release.outputs.pr).headBranchName }}
        run: gh workflow run check.yml --repo "$GITHUB_REPOSITORY" --ref "$BRANCH"
```

Заметки:

- `actions/checkout` не нужен: release-please работает через API GitHub.
- `prs_created` — `true`, если PR создан **или обновлён**; `pr` — JSON
  объекта `PullRequest` с полем `headBranchName` (`src/index.ts`,
  `src/pull-request.ts`).
- Явный `permissions` в workflow расширяет права `GITHUB_TOKEN` сверх
  значения по умолчанию (`read`), поэтому менять «Workflow permissions»
  в настройках не нужно.
- Для вариантов B и C шаг с `gh workflow run` и `actions: write` убираются,
  в action добавляется `token: ${{ secrets.RELEASE_PLEASE_TOKEN }}` (или
  токен из `create-github-app-token`), а `permissions` job можно сократить
  до `{}`, потому что `GITHUB_TOKEN` тогда не используется.
- Workflow проверит `jactionlint` из `mise run lint`; запускать его локально
  в рамках исследования не требовалось.

## Права и настройки репозитория

- Права workflow (README action): `contents: write`, `pull-requests: write`,
  `issues: write`; для варианта A — ещё `actions: write`.
- **Settings → Actions → General → Workflow permissions → «Allow GitHub
  Actions to create and approve pull requests»** — включить для вариантов A,
  D, E (иначе `GITHUB_TOKEN` не сможет открыть PR). В личных репозиториях
  по умолчанию выключено; у нас сейчас `can_approve_pull_request_reviews:
  false`. Для B и C не нужна.
- «Workflow permissions: Read repository contents and packages
  permissions» можно оставить: права задаются в самом workflow.
- Для B — создать PAT и секрет; для C — App, его установку, переменную
  `APP_CLIENT_ID` и секрет `APP_PRIVATE_KEY`.
- Метки `autorelease: pending` и `autorelease: tagged` release-please
  ставит сам. Если метка `autorelease: pending` застряла на старом PR, новый
  release-PR не создаётся — README советует снять её вручную.

## Merge-коммиты и коммиты не по Conventional Commits

- Release-please получает историю ветки через GraphQL (`history` в
  `github.ts`) — туда входят и коммиты веток PR, а не только merge-коммиты.
  Каждый коммит разбирается парсером Conventional Commits (`commit.ts`); что
  не разобралось — например «Merge pull request #35 from …», — молча
  пропускается (лог `commit could not be parsed`). Значит, при нашем способе
  слияния в changelog попадает каждый `feat`/`fix`-коммит ветки по
  отдельности.
- README «настоятельно рекомендует» squash-merge: при merge в changelog
  попадают промежуточные коммиты вроде `fix` к ещё не вышедшей фиче, а
  `BEGIN_COMMIT_OVERRIDE` в описании PR **не работает** при обычном merge.
  Сам release-PR можно сливать и squash, и merge — README говорит, что
  работают оба.
- Release-PR появляется, только когда после последнего релиза (или после
  `bootstrap-sha`) в `main` есть «releasable unit» — `feat`, `fix` или
  `deps`; `chore`, `build`, `docs` его не создают. **Важно для требования
  «release-please создаёт release-PR»:** если `bootstrap-sha` поставить на
  `main` прямо перед подключением, а PR подключения состоит из `ci:`/`build:`
  коммитов, PR не появится до первого `feat`/`fix`. Выход — футер
  `Release-As: 0.1.0` в теле коммита (README: открывает PR на указанную
  версию) или `bootstrap-sha` раньше последнего `feat`/`fix`.
- Несколько изменений в одном коммите можно описать дополнительными
  заголовками внизу тела (README, «What if my PR contains multiple fixes or
  features?»).

## Совместимость с commitlint и линтерами

- **Коммит release-PR.** Сообщение коммита — заголовок PR (`github.ts`), по
  умолчанию `chore(main): release 0.1.0`. Он проходит `config-conventional`: тип
  `chore`, тема в нижнем регистре, короче 100 символов. Merge-коммиты «Merge
  pull request …» commitlint по умолчанию игнорирует
  (`is-ignored/src/defaults.ts`), так что они ему не мешают. В CI шаг commitlint
  на ветке release-PR запустится только в варианте B/C (пуш), и там он пройдёт.

- **`CHANGELOG.md` против `mise run check`.** Проверено на
  `CHANGELOG.md` самого release-please-action (тот же генератор) нашими
  инструментами из `mise.toml`:
  - rumdl 0.3.10 с `.rumdl.toml`: MD012 (release-please ставит две пустые
    строки после заголовка версии) и MD013 (строки со ссылками на коммиты
    длиннее 80 символов);
  - typos 1.53.0: куски коротких SHA в ссылках на коммиты принимаются за
    опечатки (в проверенном файле — хвост SHA из двух букв, который typos
    предлагает заменить на английское слово).

  `hk check --all` идёт и в CI на `main`, и на ветке release-PR, так что
  первый же релиз сломает проверки. `rumdl fmt` не выход: release-please
  перезаписывает файл при каждом обновлении PR. Рекомендация — узкие
  исключения одного файла: `CHANGELOG.md` в `[global] exclude` файла
  `.rumdl.toml` и в `extend-exclude` файла `_typos.toml`, с комментарием о
  причине. По `AGENTS.md` такое исключение требует согласия владельца —
  вынести в #40/#41.

- `release-please-config.json` и `.release-please-manifest.json` лежат в
  корне, а `oxfmt` в `hk.pkl` смотрит только в `frontend/` — форматтер их
  не трогает. Release-please сохраняет отступы JSON, который правит.

- Как футер `Refs: #N` (вопрос
  [#42](https://github.com/DolganoffVLD/ai-for-developers-project-386/issues/42))
  выглядит в changelog, здесь не проверялось.

## Рекомендации для #40 и #41

1. Action v5.0.0, pin по SHA
   `45996ed1f6d02564a971a2fa1b5860e934307cf7`, workflow на `push` в `main`.
2. Manifest-конфигурация с одним пакетом `"."`, `release-type: simple`,
   `include-component-in-tag: false` (теги `vX.Y.Z`).
3. Начальная версия — решить в #40: `initial-version: 0.1.0` (с
   `bump-minor-pre-major`) или `1.0.0` по умолчанию.
4. `bootstrap-sha`, чтобы первый changelog не тащил откатанную авторизацию,
   и одновременно гарантировать первый release-PR — `Release-As` или
   граница до последнего `feat`/`fix`.
5. Токен — вариант A (`GITHUB_TOKEN` + `workflow_dispatch` для
   `check.yml`); запасной — fine-grained PAT (B).
6. Владельцу (#41): включить «Allow GitHub Actions to create and approve
   pull requests»; для B — создать PAT и секрет.
7. Согласовать исключение `CHANGELOG.md` из rumdl и typos до первого
   релиза.
8. Язык заголовков changelog — `changelog-sections` (по умолчанию
   английские, записи всё равно русские).
9. Merge-коммиты оставить можно: changelog получится по коммитам веток;
   squash — по желанию, тогда заработает `BEGIN_COMMIT_OVERRIDE`.
