package cli

import (
	"fmt"
	"strings"
)

func (a *App) cmdCompletion(args []string) int {
	if len(args) != 1 {
		fmt.Fprintln(a.Stderr, "Usage: devorchestrator completion <bash|zsh|fish|powershell>")
		return 2
	}
	shell := strings.ToLower(args[0])
	switch shell {
	case "bash":
		fmt.Fprint(a.Stdout, bashCompletion)
		return 0
	case "zsh":
		fmt.Fprint(a.Stdout, zshCompletion)
		return 0
	case "fish":
		fmt.Fprint(a.Stdout, fishCompletion)
		return 0
	case "powershell", "pwsh":
		fmt.Fprint(a.Stdout, powershellCompletion)
		return 0
	default:
		fmt.Fprintf(a.Stderr, "Unsupported shell %q (choose bash, zsh, fish, or powershell)\n", shell)
		return 2
	}
}

const bashCompletion = `_devorchestrator_completions() {
    local cur prev commands
    COMPREPLY=()
    cur="${COMP_WORDS[COMP_CWORD]}"
    prev="${COMP_WORDS[COMP_CWORD-1]}"
    commands="install update uninstall plugins list doctor profile completion version help"

    if [[ ${COMP_CWORD} -eq 1 ]]; then
        COMPREPLY=( $(compgen -W "${commands}" -- "${cur}") )
        return 0
    fi
    case "${COMP_WORDS[1]}" in
        list)
            COMPREPLY=( $(compgen -W "all stacks tools editors terminals agents harnesses plugins --json" -- "${cur}") )
            ;;
        plugins)
            COMPREPLY=( $(compgen -W "list sync" -- "${cur}") )
            ;;
        profile)
            COMPREPLY=( $(compgen -W "init validate apply export" -- "${cur}") )
            ;;
        completion)
            COMPREPLY=( $(compgen -W "bash zsh fish powershell" -- "${cur}") )
            ;;
        install|update|uninstall)
            COMPREPLY=( $(compgen -W "--stack --editor --terminal --agents --harnesses --tools --all --optional --with-plugins --no-plugins --rex-skills --rex-plugins --zed-extensions --dry-run --force --yes --concurrency" -- "${cur}") )
            ;;
    esac
}
complete -F _devorchestrator_completions devorchestrator
`

const zshCompletion = `#compdef devorchestrator
_devorchestrator() {
  local -a commands
  commands=(
    'install:Install stacks, Rex, Zed, AI agents, harnesses, and plugins'
    'update:Update installed tools'
    'uninstall:Uninstall selected tools'
    'plugins:List or sync editor and Rex plugins'
    'list:List catalog entries'
    'doctor:Audit installed tools, PATH, and configs'
    'profile:Manage devorchestrator.yaml profiles'
    'completion:Generate shell completion scripts'
    'version:Print version info'
  )
  if (( CURRENT == 2 )); then
    _describe 'command' commands
    return
  fi
  case "$words[2]" in
    list)
      _values 'kind' all stacks tools editors terminals agents harnesses plugins
      ;;
    plugins)
      _values 'subcommand' list sync
      ;;
    profile)
      _values 'subcommand' init validate apply export
      ;;
    completion)
      _values 'shell' bash zsh fish powershell
      ;;
  esac
}
compdef _devorchestrator devorchestrator
`

const fishCompletion = `complete -c devorchestrator -f
complete -c devorchestrator -n "__fish_use_subcommand" -a "install update uninstall plugins list doctor profile completion version help"
complete -c devorchestrator -n "__fish_seen_subcommand_from list" -a "all stacks tools editors terminals agents harnesses plugins"
complete -c devorchestrator -n "__fish_seen_subcommand_from plugins" -a "list sync"
complete -c devorchestrator -n "__fish_seen_subcommand_from profile" -a "init validate apply export"
complete -c devorchestrator -n "__fish_seen_subcommand_from completion" -a "bash zsh fish powershell"
`

const powershellCompletion = `Register-ArgumentCompleter -Native -CommandName devorchestrator -ScriptBlock {
    param($wordToComplete, $commandAst, $cursorPosition)
    $commands = @('install', 'update', 'uninstall', 'plugins', 'list', 'doctor', 'profile', 'completion', 'version', 'help')
    $commands | Where-Object { $_ -like "$wordToComplete*" } | ForEach-Object {
        [System.Management.Automation.CompletionResult]::new($_, $_, 'ParameterValue', $_)
    }
}
`
