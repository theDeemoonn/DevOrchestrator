# Contributing to DevOrchestrator

Спасибо за интерес к проекту! DevOrchestrator построен исключительно на стандартной библиотеке Go (`go 1.23+`) без внешних зависимостей.

## Структура проекта

- `cmd/devorchestrator/main.go` — точка входа CLI
- `internal/version/` — метаданные сборки (инжектятся через `-ldflags`)
- `internal/platform/` — определение ОС, WSL, root, systemd, пакетных менеджеров и поиск бинарников
- `internal/catalog/` — реестр инструментов, AI-агентов, харнесов, стеков и плагинов Rex
- `internal/editors/` — JSONC-парсер, синхронизатор Zed/VS Code, конфигуратор Rex `init.lua`, AstroNvim
- `internal/config/` — декларативные профили (`devorchestrator.yaml` / JSON) и собственный строгий YAML-парсер
- `internal/executor/` — топологический планировщик волн (Kahn), lock-группы и синхронный `SystemRunner`
- `internal/doctor/` — аудит окружения, `PATH` и конфигов редакторов
- `internal/ui/` — интерактивный TUI-мастер без сторонних библиотек
- `internal/cli/` — парсинг флагов и подкоманды CLI

## Как добавить новый инструмент

1. Добавьте запись `Tool` в `internal/catalog/tools_core.go` или `internal/catalog/tools_ai.go`.
2. Укажите `CheckBin` (и при необходимости `CheckPaths`), `Requires` / `RequiresByOS`, `LockGroup`, стратегии для `linux`, `darwin`, `windows` (или `AnyStrategy`).
3. Добавьте ссылку в нужный стек в `internal/catalog/stacks.go` (при необходимости).
4. Проверьте целостность каталога и тесты:

```bash
make fmt-check
make vet
make test-race
make cross-build
```

## Как добавить плагин Rex или расширение Zed

- Для **Zed**: добавьте проверенный ID из `zed-industries/extensions/extensions.toml` в `ZedExtensions` нужного стека в `internal/catalog/stacks.go`.
- Для **Rex**: добавьте `RexPlugin` в `internal/catalog/rex_plugins.go`.

## Выпуск релиза

1. Обновите `CHANGELOG.md`.
2. Создайте и отправьте тег вида `v1.0.0`:
   ```bash
   git tag -a v1.0.0 -m "Release v1.0.0"
   git push origin v1.0.0
   ```
3. GitHub Actions (`release.yml`) автоматически соберёт бинарники для всех 6 платформ через GoReleaser v2 и опубликует релиз с `checksums.txt`.
