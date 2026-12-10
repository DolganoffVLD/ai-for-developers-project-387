# Automatic tests

After completing all the steps in the project, automatic tests will become available to you. Tests are run on each commit - once all tasks in the Hexlet interface are completed, make a commit, and the tests will run automatically.

The hexlet-check.yml file is responsible for running these tests - do not delete this file, edit it, or rename the repository.

## Релизы

`release-please.yml` запускается на каждый push в `main`: release-please открывает или обновляет release-PR с `CHANGELOG.md`, а после слияния release-PR создаёт тег `vX.Y.Z` и GitHub Release. Настройки — `release-please-config.json` и `.release-please-manifest.json` в корне. Пуш от `GITHUB_TOKEN` не запускает `check.yml`, поэтому workflow сам вызывает его на ветке release-PR через `workflow_dispatch`.

## Агент OpenCode

`opencode.yml` запускает агента OpenCode по команде `/oc` или `/opencode` в новом комментарии к issue или PR от владельца, участника или коллаборатора; боты и ревью-комментарии к PR из fork игнорируются. Модель `opencode/glm-5.3`, тайм-аут 45 минут, один прогон на issue или PR. Подробности — в разделе «Агент в GitHub» корневого `README.md`.

## Автотриаж OpenCode

`opencode-triage.yml` запускает агента OpenCode на каждое новое issue (`issues: opened`) от владельца, участника или коллаборатора; боты и issues с меткой `ready-for-agent` (тикеты от скиллов `to-spec` и `to-tickets`) пропускаются. Инструкция передаётся через `prompt`: агент отвечает одним комментарием и ставит метку `needs-info` или `needs-triage`, код не меняет. Тайм-аут 15 минут, одна общая очередь прогонов. Подробности — в разделе «Агент в GitHub» корневого `README.md`.

## Авторевью OpenCode

`opencode-review.yml` запускает независимое авторевью на каждый pull request (`pull_request`: `opened`, `synchronize`, `reopened`, `ready_for_review`), кроме черновиков и PR из fork. Модель `opencode/deepseek-v4-pro` — не та, что пишет код. Модель запускается OpenCode CLI (`opencode run --format json`, бинарник 1.19.6 со сверкой SHA-256), а не GitHub-action: action отказывает PR, открытым GitHub App агента. Критерии из `REVIEW.md` базовой ветки передаются в prompt; итоговый ответ воркфлоу публикует общим комментарием, комментарии к строкам diff ревьюер оставляет сам, всё токеном воркфлоу. Тайм-аут 15 минут, новый коммит отменяет устаревшее ревью. До вызова модели шаг на bash проверяет предел запусков на PR (`AUTOREVIEW_MAX_RUNS`, по умолчанию 5); после исчерпания — комментарий с причиной, SHA и ссылкой на лог вместо ревью. Подробности — в разделе «Агент в GitHub» корневого `README.md`.

## Браузерная проверка

`browser-check.yml` на каждый pull request собирает приложение из head PR и прогоняет e2e Playwright в Chromium. Артефакт `browser-check-<head SHA>` содержит `result.md` (результат, PR, SHA, ссылка на прогон) и HTML-отчёт; выгружается и при падении. Тайм-аут 20 минут, новый коммит отменяет устаревшую проверку. Подробности — в разделе «Браузерная проверка pull request» корневого `README.md`.

## Плановый аудит

`audit.yml` запускается раз в сутки (`schedule`, `17 4 * * *` UTC) и вручную (`workflow_dispatch`). Lighthouse CI снимает отчёт со страницы из переменной репозитория `APP_URL`; шаг на jq выделяет находки — проваленные аудиты, влияющие на оценку, с ключом `lighthouse:<id>`. Агент OpenCode (`opencode/deepseek-v4-pro`, CLI) сверяет их с issues с меткой `audit` по строке `audit-key: <ключ>` и создаёт issue только по новой находке или по регрессии уже исправленной. После агента шаг на bash проверяет, что у ключа нет двух открытых issues. Недоступное приложение — «нет данных»: агент не запускается, прогон падает. Отчёт Lighthouse, находки и вывод агента — артефакт `audit-<run_id>` на 30 дней. Тайм-аут 20 минут, аудиты не идут параллельно. Подробности — в разделе «Плановый аудит» корневого `README.md`.
