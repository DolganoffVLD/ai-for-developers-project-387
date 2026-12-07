# Automatic tests

After completing all the steps in the project, automatic tests will become available to you. Tests are run on each commit - once all tasks in the Hexlet interface are completed, make a commit, and the tests will run automatically.

The hexlet-check.yml file is responsible for running these tests - do not delete this file, edit it, or rename the repository.

## Релизы

`release-please.yml` запускается на каждый push в `main`: release-please открывает или обновляет release-PR с `CHANGELOG.md`, а после слияния release-PR создаёт тег `vX.Y.Z` и GitHub Release. Настройки — `release-please-config.json` и `.release-please-manifest.json` в корне. Пуш от `GITHUB_TOKEN` не запускает `check.yml`, поэтому workflow сам вызывает его на ветке release-PR через `workflow_dispatch`.
