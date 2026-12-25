# Changelog

Все заметные изменения в **DevOrchestrator** документируются в этом файле.
Формат основан на [Keep a Changelog](https://keepachangelog.com/ru/1.1.0/), проект придерживается [Semantic Versioning](https://semver.org/).

## [1.0.0] - 2026-12-25

### Добавлено
- Полная модульная архитектура (`cmd/devorchestrator`, `internal/*`) без внешних Go-зависимостей (чистая стандартная библиотека Go 1.23+).
- Поддержка пакетных менеджеров: `apt`, `dnf`, `yum`, `pacman`, `apk`, `zypper`, `brew` (включая `--cask`), `winget`, `choco`, `scoop`, а также автоопределение WSL, root и systemd.
- Установка **Superlogical Rex** (macOS cask `rex-app`, Linux сервер + `rex server install` на systemd, Windows WinGet), неразрушающее управление блоком в `init.lua`, `rex skill setup`, `rex config check && reload` и установка плагинов (`rex-open`, `rex-extensions`).
- Установка **Zed** и автоматическая синхронизация `auto_install_extensions` в `settings.json` с поддержкой JSONC-комментариев, trailing commas, резервного копирования (`.bak`) и атомарной записи.
- Поддержка расширения **VS Code** (`code --install-extension`) и **AstroNvim** (`~/.config/nvim`).
- **9 готовых стеков** с рантаймами, пакетными менеджерами, LSP, линтерами, форматтерами, дебаггерами и плагинами: `go`, `frontend`, `python`, `rust`, `java`, `cpp`, `devops`, `essential`, `ai`.
- **AI-агенты**: `claude-code`, `codex`, `opencode`, `antigravity` (`agy`), `pi`, `goose`, `crush`, `aider`, `cline`.
- **AI-харнесы**: `rex`, `herdr`, `herdr-core`, `t3-code`, `orca` (`stablyai/orca/orca`), `gitbutler`, `mcp-inspector`.
- Топологический планировщик волн (алгоритм Кана) с автоподтягиванием зависимостей (`gopls -> go`, `ruff -> uv`, `pi -> node`, `oh-my-zsh -> zsh/git/curl`), блокировками по `LockGroup` (`pm:*`, `go`, `npm`, `uv`, `cargo`) и однократным `apt-get update`.
- Декларативные профили `devorchestrator.yaml` / JSON (`profile init | validate | apply | export`).
- Команда `doctor` (аудит утилит с таймаутом на `--version`, проверка `PATH`, аудит конфигов Zed и Rex, вывод в тексте и `--json`).
- Интерактивный TUI-мастер с чекбоксами (стрелки + `Space` + `a` + `Enter` на Unix TTY и нумерованный режим на Windows/non-TTY).
- Автодополнение для `bash`, `zsh`, `fish` и `powershell`.
- Релизная инфраструктура: `Makefile`, `.goreleaser.yaml` (6 целей: linux/darwin/windows × amd64/arm64), GitHub Actions (`ci.yml`, `release.yml`), скрипты установки `scripts/install.sh` и `scripts/install.ps1` с проверкой SHA-256.
- Набор unit- и integration-тестов во всех пакетах (`platform`, `catalog`, `config`, `editors`, `executor`, `doctor`, `ui`, `cli`).

### Изменено
- Исправлены устаревшие баги прототипа: `sudo apt` для не-apt дистрибутивов, отсутствие `go build` для всего пакета, литеральная `~` в путях Git-клона, потеря `stderr`/`stdout` из-за гонок в горутинах, отсутствие реального мультивыбора.
