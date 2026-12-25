# DevOrchestrator

**DevOrchestrator** — кроссплатформенная CLI-утилита на чистом Go (ноль внешних зависимостей), позволяющая **одной командой** или через интерактивный мастер развернуть полное окружение разработчика: **Superlogical Rex**, **Zed** (с автоустановкой расширений для выбранных языков и MCP), все зависимости и LSP/линтеры/дебаггеры для нужного стека, а также **AI-агенты и AI-харнесы**.

---

## Содержание

- [Возможности](#-возможности)
- [Установка](#-установка)
- [Быстрый старт](#-быстрый-старт)
- [Поддерживаемые стеки и плагины](#-поддерживаемые-стеки-и-плагины)
- [Rex и Zed](#-rex-и-zed)
- [AI-агенты и харнесы](#-ai-агенты-и-харнесы)
- [Декларативные профили (`devorchestrator.yaml`)](#-декларативные-профили)
- [Справочник команд](#-справочник-команд)
- [Сборка и релиз](#-сборка-и-релиз)
- [Лицензия](#-лицензия)

---

## 🚀 Возможности

- **Всё сразу для нужного языка**: рантайм, пакетный менеджер, LSP, линтер, форматтер, дебаггер и плагины для редакторов.
- **Superlogical Rex из коробки**: установка (`brew --cask rex-app`, Linux-скрипт + `rex server install` для systemd, WinGet для Windows), безопасное управление блоком в `init.lua`, запуск `rex skill setup`, `rex config check && reload` и установка плагинов (`rex-open`, `rex-extensions`).
- **Zed из коробки**: установка и слияние `auto_install_extensions` в `settings.json` с поддержкой комментариев JSONC, резервной копией `.bak` и атомарной записью.
- **AI-агенты и харнесы**: Claude Code, OpenAI Codex CLI, OpenCode, Google Antigravity CLI (`agy`), Pi, Goose, Crush, Aider, Cline, Herdr, Herdr Core, T3 Code, Orca, GitButler CLI (`but`), MCP Inspector.
- **Кроссплатформенность**: Linux (`apt`, `dnf`, `yum`, `pacman`, `apk`, `zypper`), macOS (`brew` + `--cask`), Windows (`winget`, `choco`, `scoop`), автодетект WSL/root/systemd.
- **Топологический планировщик волн**: зависимости устанавливаются строго раньше зависимых инструментов (`go` → `gopls`, `uv` → `ruff`, `node` → `pi`, `zsh/git/curl` → `oh-my-zsh`), а операции с одним пакетным менеджером (`pm:apt`, `go`, `npm`, `uv`, `cargo`) сериализуются без гонок и конфликтов блокировок.
- **Предпросмотр (`--dry-run`) и `doctor`**: проверяйте план команд перед выполнением и аудируйте систему с выводом в тексте или JSON.
- **Интерактивный мастер**: запуск без аргументов открывает TUI-мастер с чекбоксами (`↑`/`↓`, `Space`, `a`, `Enter` на Unix TTY и нумерованный ввод на Windows/non-TTY).
- **Автодополнение оболочек**: `bash`, `zsh`, `fish`, `powershell`.

---

## 🛠️ Установка

### Скрипт установки (Linux / macOS)

```sh
curl -fsSL https://raw.githubusercontent.com/theDeemoonn/DevOrchestrator/master/scripts/install.sh | sh
```

### Скрипт установки (Windows PowerShell)

```powershell
irm https://raw.githubusercontent.com/theDeemoonn/DevOrchestrator/master/scripts/install.ps1 | iex
```

### Через `go install`

```sh
go install github.com/theDeemoonn/DevOrchestrator/cmd/devorchestrator@latest
```

### Сборка из исходников

Требуется Go 1.23+ (внешние зависимости отсутствуют).

```sh
git clone https://github.com/theDeemoonn/DevOrchestrator.git
cd DevOrchestrator
make build        # результат: ./bin/devorchestrator
make install      # установит в ~/.local/bin/devorchestrator
```

---

## ⚡ Быстрый старт

Запуск интерактивного мастера:

```sh
devorchestrator
```

Полная установка Go + Python окружения с **Rex**, **Zed**, расширениями, AI-агентами и харнесами (предпросмотр):

```sh
devorchestrator install \
  --stack go,python \
  --editor zed \
  --terminal rex \
  --agents claude-code,codex,opencode \
  --harnesses rex,herdr,t3-code \
  --rex-plugins rex-open,rex-extensions \
  --with-plugins \
  --dry-run
```

Уберите `--dry-run`, чтобы выполнить установку (добавьте `-y`, чтобы пропустить запрос подтверждения).

Синхронизация только плагинов Zed для нужных стеков:

```sh
devorchestrator plugins sync --editor zed --stack go,rust
```

Проверка системы:

```sh
devorchestrator doctor --stack go,python
```

---

## 📦 Поддерживаемые стеки и плагины

| Стек (`--stack`) | Основные инструменты (`Core`) | Опциональные (`--optional`) | Расширения Zed (`auto_install_extensions`) |
| --- | --- | --- | --- |
| `go` | `go`, `gopls`, `golangci-lint`, `delve` | `air`, `templ`, `govulncheck`, `staticcheck` | `golangci-lint`, `gotmpl`, `gosum`, `templ`, `proto`, `sql`, `dockerfile`, `toml` |
| `frontend` | `node`, `pnpm`, `typescript`, `ts-ls`, `biome` | `bun`, `yarn`, `eslint`, `prettier` | `html`, `scss`, `emmet`, `biome`, `vue`, `svelte`, `astro`, `prisma`, `graphql` |
| `python` | `python`, `uv`, `ruff`, `basedpyright` | `pytest`, `pipx`, `debugpy` | `pyrefly`, `pytest-language-server`, `toml`, `sql`, `dockerfile`, `env` |
| `rust` | `rustup`, `rust-analyzer` | `cargo-nextest`, `cargo-watch`, `cargo-edit` | `toml`, `cargo-tom`, `cargo-appraiser`, `proto`, `sql`, `dockerfile` |
| `java` | `openjdk` (21 LTS), `maven`, `gradle` | `kotlin`, `ktlint` | `java`, `kotlin`, `xml`, `sql`, `toml`, `dockerfile` |
| `cpp` | `cmake`, `ninja`, `clangd`, `clang-format` | `lldb` | `neocmake`, `make`, `toml`, `dockerfile` |
| `devops` | `docker`, `kubectl`, `helm`, `terraform` | `k9s`, `gh`, `tailscale`, `lazygit` | `dockerfile`, `docker-compose`, `terraform`, `helm`, `k8s-crd-lsp`, `basher`, `toml`, `env`, `mcp-server-kubernetes` |
| `essential` | `git`, `gh`, `curl`, `jq`, `ripgrep`, `fd`, `fzf` | `bat`, `eza`, `zoxide`, `lazygit`, `git-delta`, `zsh`, `oh-my-zsh`, `starship`, `mise`, `docker`, `postman` | `git-firefly`, `catppuccin`, `catppuccin-icons`, `toml`, `env`, `lua`, `dockerfile` |
| `ai` | `claude-code`, `codex`, `opencode`, `rex` | `antigravity`, `pi`, `goose`, `crush`, `aider`, `cline`, `herdr`, `t3-code`, `gitbutler`, `mcp-inspector` | `mcp-server-github`, `mcp-server-context7`, `mcp-server-playwright`, `mcp-server-sequential-thinking`, `postgres-context-server` |

Также поддерживается установка расширений для **VS Code** (`--editor vscode`) и шаблона **AstroNvim** для Neovim (`--editor neovim`).

---

## 🖥️ Rex и Zed

### Superlogical Rex
- **macOS**: `brew install --cask rex-app`
- **Linux**: официальный установщик `https://pkgs.superlogical.com/rex/install.sh` + автоматический `rex server install` при наличии systemd
- **Windows**: `Superlogical.RexServer` через WinGet
- **Конфигурация**: обновляется только блок `-- BEGIN DevOrchestrator` ... `-- END DevOrchestrator` в `~/.config/rex/init.lua` (создаётся `init.lua.bak`). Ваши собственные бинды и код не затрагиваются.
- **Скиллы для агентов**: `rex skill setup` регистрирует скилл Rex для Claude Code, Codex, OpenCode и Pi.
- **Плагины**: `rex-open` и `rex-extensions` (`--rex-plugins rex-open,rex-extensions`).

### Zed
- **macOS**: `brew install --cask zed`
- **Linux**: `curl -f https://zed.dev/install.sh | sh`
- **Windows**: `winget install --exact --id ZedIndustries.Zed`
- **Плагины**: все выбранные расширения автоматически записываются в `auto_install_extensions` в `settings.json` с сохранением комментариев (JSONC), пользовательских ключей и явных `false` (если не указан `--force`). Перед изменением создаётся `settings.json.bak`.

---

## 🤖 AI-агенты и харнесы

### AI Coding Agents (`--agents`)

| ID | Название | Примечания |
| --- | --- | --- |
| `claude-code` | Claude Code | Официальный установщик Anthropic / brew cask |
| `codex` | OpenAI Codex CLI | Standalone-установщик / brew cask / npm на Windows |
| `opencode` | OpenCode | MIT, провайдер-агностичный агент |
| `antigravity` | Google Antigravity CLI | `agy` (официальный преемник Gemini CLI) |
| `pi` | Pi Coding Agent | Минималистичный харнес (интеграция статусов/resume с Rex) |
| `goose` | Goose | AAIF / Linux Foundation, расширенная поддержка MCP |
| `crush` | Crush | Go TUI-агент от Charmbracelet |
| `aider` | Aider | Git-native парный программист (устанавливается через `uv`) |
| `cline` | Cline CLI | Терминальный CLI-агент Cline |

Можно передать `--agents recommended` (`claude-code,codex,opencode`), `--agents all` или список через запятую.

### AI Agent Harnesses (`--harnesses`)

| ID | Название | Примечания |
| --- | --- | --- |
| `rex` | Superlogical Rex | Персистентный мультиплексор с OSC 7501 и Tailscale |
| `herdr` | Herdr | Мультиагентное рабочее пространство с OSC 7501 |
| `herdr-core` | Herdr Core | Headless-сервер для удалённых сессий Herdr |
| `t3-code` | T3 Code | MIT, параллельные git-worktree для нескольких агентов |
| `orca` | Orca | StablyAI (`--cask stablyai/orca/orca` на macOS) |
| `gitbutler` | GitButler CLI | Команда `but` для параллельных веток агентов |
| `mcp-inspector` | MCP Inspector | Отладчик серверов Model Context Protocol |

---

## 📄 Декларативные профили

Готовый пример лежит в [examples/devorchestrator.yaml](examples/devorchestrator.yaml).

```sh
# Создать стартовый профиль
devorchestrator profile init --stack go,python,ai -o devorchestrator.yaml

# Экспортировать текущее окружение
devorchestrator profile export -o my-machine.yaml

# Проверить синтаксис и все ID
devorchestrator profile validate -f devorchestrator.yaml

# Предпросмотр и применение
devorchestrator profile apply -f devorchestrator.yaml --dry-run
devorchestrator profile apply -f devorchestrator.yaml -y
```

---

## 🧭 Справочник команд

| Команда | Назначение |
| --- | --- |
| `devorchestrator` | Запуск интерактивного мастера |
| `devorchestrator install [flags]` | Установка стеков, терминалов, редакторов, AI-агентов, харнесов и плагинов |
| `devorchestrator update [flags]` | Обновление установленных инструментов |
| `devorchestrator uninstall [flags]` | Удаление выбранных инструментов |
| `devorchestrator plugins list` | Список плагинов Rex и расширений Zed/VS Code по стекам |
| `devorchestrator plugins sync [flags]` | Синхронизация расширений Zed/VS Code, конфига Rex и AstroNvim |
| `devorchestrator list [kind] [--json]` | Просмотр `all`, `stacks`, `tools`, `editors`, `terminals`, `agents`, `harnesses`, `plugins` |
| `devorchestrator doctor [--stack ...] [--json]` | Аудит системы, `PATH`, версий инструментов и конфигов Zed/Rex |
| `devorchestrator profile init\|export\|validate\|apply` | Работа с YAML/JSON-профилями |
| `devorchestrator completion <bash\|zsh\|fish\|powershell>` | Генерация автодополнения |
| `devorchestrator version [--json]` | Информация о версии и сборке |

Основные флаги `install`:
- `-s, --stack` — стеки через запятую
- `-e, --editor` — редакторы/IDE (`zed,vscode,neovim,...`)
- `-t, --terminal` — терминалы/шеллы (`rex,ghostty,zsh,oh-my-zsh,starship`)
- `-a, --agents` — список агентов, `recommended` или `all`
- `--harnesses` — список харнесов или `all`
- `--tools` — отдельные ID инструментов
- `--optional` — включить опциональные инструменты стеков
- `--all` — установить все инструменты выбранных стеков (или всего каталога)
- `--with-plugins` / `--no-plugins` — автосинхронизация плагинов (по умолчанию включена)
- `--rex-skills` — выполнить `rex skill setup`
- `--rex-plugins` — плагины Rex (`rex-open,rex-extensions`)
- `--zed-extensions` — дополнительные ID расширений Zed
- `-n, --dry-run` — показать план и команды без выполнения
- `--force` — переустановить уже установленные инструменты / перезаписать `false` в Zed
- `-y, --yes` — без интерактивного подтверждения
- `-j, --concurrency` — число параллельных задач в волне (по умолчанию `4`)

---

## 🏗️ Сборка и релиз

```sh
make fmt-check     # проверка gofmt
make vet           # go vet ./...
make test-race     # тесты с детектором гонок и покрытием
make cross-build   # сборка для linux/darwin/windows × amd64/arm64
```

Подробности для контрибьюторов и инструкции по выпуску релизов см. в [CONTRIBUTING.md](CONTRIBUTING.md) и [CHANGELOG.md](CHANGELOG.md).

## 📄 Лицензия

Проект распространяется под лицензией MIT. См. [LICENSE](LICENSE).