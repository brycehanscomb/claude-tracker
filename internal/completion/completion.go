// internal/completion/completion.go
package completion

const BashCompletion = `#!/bin/bash

_claude_tracker_completions() {
    local cur prev commands
    COMPREPLY=()
    cur="${COMP_WORDS[COMP_CWORD]}"
    prev="${COMP_WORDS[COMP_CWORD-1]}"

    commands="daemon status list version help register end stop tool-start tool-end permission-request notification user-prompt pre-compact subagent-stop completion"

    case "${prev}" in
        daemon)
            COMPREPLY=($(compgen -W "--socket --cleanup-delay --help" -- "${cur}"))
            return 0
            ;;
        status|list)
            COMPREPLY=($(compgen -W "--socket --json --help" -- "${cur}"))
            return 0
            ;;
        completion)
            COMPREPLY=($(compgen -W "bash zsh fish" -- "${cur}"))
            return 0
            ;;
        claude-tracker)
            COMPREPLY=($(compgen -W "${commands}" -- "${cur}"))
            return 0
            ;;
    esac

    if [[ ${cur} == -* ]]; then
        COMPREPLY=($(compgen -W "--help --socket --json" -- "${cur}"))
        return 0
    fi

    COMPREPLY=($(compgen -W "${commands}" -- "${cur}"))
}

complete -F _claude_tracker_completions claude-tracker
`

const ZshCompletion = `#compdef claude-tracker

_claude_tracker() {
    local -a commands
    commands=(
        'daemon:Start the tracker daemon'
        'status:Check daemon status'
        'list:List all sessions'
        'version:Show version information'
        'help:Show help'
        'completion:Generate shell completion script'
        'register:Register a new session (hook)'
        'end:Mark session as ended (hook)'
        'stop:Claude finished responding (hook)'
        'tool-start:Tool execution started (hook)'
        'tool-end:Tool execution ended (hook)'
        'permission-request:Permission dialog shown (hook)'
        'notification:Handle notification (hook)'
        'user-prompt:User submitted prompt (hook)'
        'pre-compact:Context compaction (hook)'
        'subagent-stop:Subagent finished (hook)'
    )

    _arguments -C \
        '1: :->command' \
        '*:: :->args'

    case $state in
        command)
            _describe -t commands 'commands' commands
            ;;
        args)
            case $words[1] in
                daemon)
                    _arguments \
                        '--socket[Unix socket path]:path:_files' \
                        '--cleanup-delay[Time to keep ended sessions]:duration' \
                        '--help[Show help]'
                    ;;
                status|list)
                    _arguments \
                        '--socket[Unix socket path]:path:_files' \
                        '--json[Output as JSON]' \
                        '--help[Show help]'
                    ;;
                completion)
                    _arguments '1:shell:(bash zsh fish)'
                    ;;
            esac
            ;;
    esac
}

_claude_tracker "$@"
`

const FishCompletion = `# Fish completion for claude-tracker

set -l commands daemon status list version help completion register end stop tool-start tool-end permission-request notification user-prompt pre-compact subagent-stop

complete -c claude-tracker -f

complete -c claude-tracker -n "not __fish_seen_subcommand_from $commands" -a daemon -d 'Start the tracker daemon'
complete -c claude-tracker -n "not __fish_seen_subcommand_from $commands" -a status -d 'Check daemon status'
complete -c claude-tracker -n "not __fish_seen_subcommand_from $commands" -a list -d 'List all sessions'
complete -c claude-tracker -n "not __fish_seen_subcommand_from $commands" -a version -d 'Show version'
complete -c claude-tracker -n "not __fish_seen_subcommand_from $commands" -a help -d 'Show help'
complete -c claude-tracker -n "not __fish_seen_subcommand_from $commands" -a completion -d 'Generate completion script'

complete -c claude-tracker -n "__fish_seen_subcommand_from daemon" -l socket -d 'Unix socket path'
complete -c claude-tracker -n "__fish_seen_subcommand_from daemon" -l cleanup-delay -d 'Cleanup delay'
complete -c claude-tracker -n "__fish_seen_subcommand_from status list" -l socket -d 'Unix socket path'
complete -c claude-tracker -n "__fish_seen_subcommand_from status list" -l json -d 'JSON output'

complete -c claude-tracker -n "__fish_seen_subcommand_from completion" -a "bash zsh fish"
`
