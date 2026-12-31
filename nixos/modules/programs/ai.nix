{ config, lib, pkgs, ... }:

let
  cfg = config.mySystem.ai;
  homeDir = config.users.users.${config.mySystem.user}.home;
  baseUrl = "http://localhost:${toString cfg.port}";
  envFile = "${homeDir}/.config/llama-models.env";
in
{
  options.mySystem.ai = {
    enable = lib.mkEnableOption "Local LLM stack (llama-server, Zsh helpers, CodeCompanion)";
    modelPath = lib.mkOption {
      type = lib.types.str;
      default = "${homeDir}/.local/share/llama-models/qwen2.5-coder-3b-instruct-q4_k_m.gguf";
      description = "Path to GGUF model file";
    };
    port = lib.mkOption {
      type = lib.types.port;
      default = 8080;
    };
    threads = lib.mkOption {
      type = lib.types.int;
      default = 4;
      description = "Number of CPU threads for llama-server";
    };
    contextSize = lib.mkOption {
      type = lib.types.int;
      default = 8192;
      description = "Context window size in tokens";
    };
    gpuAccel = lib.mkOption {
      type = lib.types.bool;
      default = false;
      description = "Enable Vulkan GPU offload (-ngl 99) for llama.cpp";
    };
  };

  config = lib.mkIf cfg.enable {
    nixpkgs.overlays = lib.mkIf cfg.gpuAccel [
      (final: prev: {
        llama-cpp = prev.llama-cpp.override { vulkanSupport = true; };
      })
    ];
    environment.systemPackages = with pkgs; [
      (pkgs.runCommand "pack-cli" { } ''
        mkdir -p $out/bin $out/share/man/man1
        cat << 'EOF' > $out/bin/pack
#!/usr/bin/env bash
exec /home/user/ai/pack.sh "$@"
EOF
        chmod +x $out/bin/pack

        cat << 'EOF' > $out/share/man/man1/pack.1
.TH PACK 1 "December 2026" "context-forge" "User Commands"
.SH NAME
pack \- deterministic LLM context bundler, token guard & KPI tracker
.SH SYNOPSIS
.B pack
.RI [ DIR ]
.RI [ SKILLS... ]
.RI [ OPTIONS ]
.SH DESCRIPTION
.B pack
collects project metadata, git history,
.IR AGENTS.md ,
skills, and selected source files into
.I CONTEXT_BUNDLE.md
with automatic token budget protection, secret scanning
.RB ( gitleaks ),
and cloud upload.
.SH COMMON WORKFLOWS
.TP
.B pack . -u
Bundle current directory (using local
.I .aipack
if present) and upload to dpaste.com / paste.rs, copying the raw .txt URL to clipboard.
.TP
.B pack . -F -u -f FILE1 -f FILE2 -t "Task"
Force full file inclusion (bypassing the 12k token Manifest guard) for a targeted context slice.
.TP
.B pack -i
Launch interactive curses TUI to pick files, directories, skills, and task description.
.TP
.B pack --stats
Show bundle KPI metrics (token savings, mode distribution, hot files) and optimization hints.
.TP
.B pack -S
Upload KPI summary and last 60 runs from
.I ~/ai/bundle-metrics.jsonl
for LLM audit.
.TP
.B sys-snap && pack . -F -u -f ~/.dotfiles/docs/runtime-thin-dump.md -t "Network debug"
Capture live runtime state (interfaces, routes, services, thermals) and attach it for network/P2P troubleshooting.
.TP
.B pack . -F -u -x "ip -br a" -x "ip r"
Execute one or more shell commands in place and embed their output directly into the bundle.
.TP
.B pack . -F -u -f ~/ai/ECOSYSTEM.md -f target.nix -t "Cross-repo architecture"
Include the global ecosystem topology map
.RI ( ~/ai/ECOSYSTEM.md )
for multi-project architectural decisions.
.SH OPTIONS
.TP
.BI "-d, --dir " DIR
Target project directory (can also be passed as the first positional argument).
.TP
.BI "-f, --file " PATH
Include specific file or directory (repeatable).
.TP
.BI "-x, --exec " CMD
Run shell command in target directory and attach stdout/stderr to the bundle (repeatable).
.TP
.BI "-t, --task " TEXT
Set the active task description at the bottom of the bundle.
.TP
.B -u, --upload
Upload resulting bundle to dpaste.com (fallback: paste.rs) and copy URL via wl-copy.
.TP
.B -F, --force
Bypass the token threshold and include full file contents instead of switching to Manifest mode.
.TP
.BI "--max-tokens " N
Token budget threshold before auto-switching to Compact Manifest + Prompt mode (default: 12000).
.TP
.B -c, --clip
Copy raw bundle markdown directly to system clipboard.
.TP
.B -n, --no-snap
Skip directory listing, git log, and sibling projects snapshot.
.TP
.B -i, --interactive
Open interactive TUI selector.
.TP
.B --stats
Print local KPI statistics from
.IR ~/ai/bundle-metrics.jsonl .
.TP
.B -S, --stats-upload
Upload KPI report and raw telemetry for LLM review.
.SH FILES
.TP
.I .aipack
Per-project defaults:
.BR SKILLS=(...) ,
.BR EXTRA_FILES=(...) ,
.BR IGNORE_PATTERNS=(...) .
.TP
.I ~/ai/bundle-metrics.jsonl
Append-only telemetry log for KPI tracking.
.SH SEE ALSO
.BR ctx-slice (1),
.BR aif (1)
EOF
      '')
      llama-cpp
      jq
      aichat
    ];

    systemd.user.services.llama-server = {
      description = "Local llama.cpp server";
      serviceConfig = {
        Environment = [ "LLAMA_MODEL=${cfg.modelPath}" ];
        EnvironmentFile = [ "-${envFile}" ];
        ExecStart = "${pkgs.llama-cpp}/bin/llama-server -m \${LLAMA_MODEL} --host 127.0.0.1 --port ${toString cfg.port} -c ${toString cfg.contextSize} -t ${toString cfg.threads} ${lib.optionalString cfg.gpuAccel "-ngl 99"} -np 1 -fa on -ctk q8_0 -ctv q8_0";
        Restart = "on-failure";
        RestartSec = 5;
      };
    };

    programs.zsh.interactiveShellInit = ''
      # Local AI helpers (llama-server :${toString cfg.port})
      _ai_ensure_running() {
        if ! systemctl --user is-active -q llama-server; then
          systemctl --user start llama-server && pkill -RTMIN+12 -x .waybar-wrapped 2>/dev/null || true
          for _ in {1..150}; do
            curl -sf "${baseUrl}/health" >/dev/null 2>&1 && return 0
            sleep 0.1
          done
        fi
      }

      _ai_query() {
        local sys_prompt="$1"
        local user_content="$2"
        local temp="''${3:-0.2}"
        local max_chars=$(( ${toString cfg.contextSize} * 11 / 4 ))
        if [ "''${#user_content}" -gt "$max_chars" ]; then
          printf "\033[33m[warn: input truncated from %d to %d chars to fit ${toString cfg.contextSize} context]\033[0m\n" "''${#user_content}" "$max_chars" >&2
          user_content="''${user_content:0:$max_chars}"
        fi
        touch /tmp/llama_generating
        _ai_ensure_running
        pkill -RTMIN+12 -x .waybar-wrapped 2>/dev/null || true
        trap 'rm -f /tmp/llama_generating; pkill -RTMIN+12 -x .waybar-wrapped 2>/dev/null || true; trap - INT; return 130' INT
        jq -n --arg sys "$sys_prompt" --arg usr "$user_content" --argjson t "$temp" \
          '{messages: [{role: "system", content: $sys}, {role: "user", content: $usr}], temperature: $t, max_tokens: 1024, repeat_penalty: 1.15, frequency_penalty: 0.3, stream: true}' |
          curl -sN "${baseUrl}/v1/chat/completions" -H "Content-Type: application/json" -d @- |
          sed -u -n 's/^data: //p' |
          jq -Rrj --unbuffered 'select(. != "[DONE]") | fromjson? | .choices[0].delta.content // empty' 2>/dev/null
        echo ""
        trap - INT
        rm -f /tmp/llama_generating
        pkill -RTMIN+12 -x .waybar-wrapped 2>/dev/null || true
      }

      ai() {
        local pipe_data=""
        [ ! -t 0 ] && pipe_data=$(cat)

        local role="default"
        local temp="0.3"
        local prompts_dir="$HOME/.dotfiles/docs/prompts"
        local context_file="$HOME/.dotfiles/docs/context.md"

        case "$1" in
          -n|--nix)  role="nix";  temp="0.2"; shift ;;
          -s|--sum)  role="sum";  temp="0.2"; shift ;;
          -g|--git)  role="git";  temp="0.1"; shift ;;
          -c|--code) role="code"; temp="0.2"; shift ;;
          -p|--pick)
            shift
            if [ -d "$prompts_dir" ]; then
              local picked
              picked=$(ls -1 "$prompts_dir" | sed 's/\.md$//' | fzf --height=30% --reverse --prompt="AI Role > " --preview "bat --color=always $prompts_dir/{}.md 2>/dev/null || cat $prompts_dir/{}.md")
              [ -z "$picked" ] && return 1
              role="$picked"
            fi
            ;;
          -h|--help)
            echo "Usage: ai [-n|--nix] [-s|--sum] [-g|--git] [-c|--code] [-p|--pick] [prompt]"
            return 0
            ;;
        esac

        local prompt="$*"
        if [ -z "$pipe_data" ] && [ -z "$prompt" ]; then
          if [ -t 0 ] && [ -d "$prompts_dir" ]; then
            local picked
            picked=$(ls -1 "$prompts_dir" | sed 's/\.md$//' | fzf --height=30% --reverse --prompt="AI Role > " --preview "bat --color=always $prompts_dir/{}.md 2>/dev/null || cat $prompts_dir/{}.md")
            [ -z "$picked" ] && return 1
            role="$picked"
            vared -p "[$role] > " -c prompt
            [ -z "$prompt" ] && return 1
          else
            return 1
          fi
        fi

        local sys_prompt=""
        if [ -f "$prompts_dir/$role.md" ]; then
          sys_prompt=$(cat "$prompts_dir/$role.md")
        else
          sys_prompt="You are a helpful, concise technical assistant."
        fi

        if [ "$role" = "nix" ] && [ -f "$context_file" ]; then
          sys_prompt="$(printf "%s

--- SYSTEM CONTEXT ---
%s" "$sys_prompt" "$(cat "$context_file")")"
        fi

        local full="$prompt"
        [ -n "$pipe_data" ] && full="$(printf "%s

%s" "$prompt" "$pipe_data")"

        _ai_query "$sys_prompt" "$full" "$temp"
      }

      alias ais='ai -s'
      alias ain='ai -n'
      alias aig='ai -g'
      alias aic='ai -c'
      alias aip='ai -p'
      chat() {
        _ai_ensure_running
        command aichat "$@"
      }
      alias ai-on='systemctl --user start llama-server && pkill -RTMIN+12 -x .waybar-wrapped 2>/dev/null || true'
      alias ai-off='systemctl --user stop llama-server && pkill -RTMIN+12 -x .waybar-wrapped 2>/dev/null || true'

      ctx-slice() {
        local root="$HOME/.dotfiles"
        local out="# CONTEXT SLICE\n\n## AGENTS.md\n$(cat "$root/AGENTS.md")\n"
        local f path
        for f in "$@"; do
          path="$f"
          [ ! -f "$path" ] && path="$root/$f"
          if [ -f "$path" ]; then
            out="$out\n## FILE: $f\n$(cat "$path")\n"
          else
            echo "warn: file not found: $f" >&2
          fi
        done
        printf "%b" "$out" | wl-copy
        echo "Copied AGENTS.md + $# file(s) to clipboard."
      }

      aif() {
        local log_file="/tmp/nix-build-fail.log"
        if nh os build -H "$(hostname)" 2>"$log_file"; then
          echo "Build succeeded — nothing to fix."
          return 0
        fi
        local trace=$(tail -n 45 "$log_file")
        local diff=$(git -C "$HOME/.dotfiles" diff -U2 | head -n 80)
        printf "Build error trace:\n%s\n\nRecent git diff:\n%s" "$trace" "$diff" |
          ai -n "Diagnose this NixOS/Lix build error and provide a minimal fix."
      }

      ai-model() {
        local models_dir="$HOME/.local/share/llama-models"
        local env_file="${envFile}"
        local picked=""

        if [ -n "$1" ]; then
          if [ -f "$1" ]; then
            picked=$(realpath "$1")
          elif [ -f "$models_dir/$1" ]; then
            picked="$models_dir/$1"
          else
            picked=$(find "$models_dir" -maxdepth 1 -name "*$1*.gguf" 2>/dev/null | head -n 1)
          fi
        else
          local cur="none"
          [ -f "$env_file" ] && cur=$(basename "$(cut -d= -f2- "$env_file")")
          picked=$(find "$models_dir" -maxdepth 1 -name "*.gguf" -printf "%f\n" 2>/dev/null | sort |
            fzf --height=35% --reverse --prompt="Model (current: $cur) > " \
              --preview-window="down:3:wrap" \
              --preview 'case "{}" in
                *gemma-3-4b*)        echo "Gemma 3 4B (~2.5G) — живой слог, письма, объяснения, общие темы" ;;
                *Phi-4-mini*)        echo "Phi-4 Mini (~2.5G) — строгие краткие ответы без воды, логика" ;;
                *coder-3b*)          echo "Qwen2.5 Coder 3B (~1.9G) — мгновенный отклик, лёгкие CLI-задачи" ;;
                *coder-7b*)          echo "Qwen2.5 Coder 7B (~4.7G) — NixOS, Bash, Go, Python, код-ревью (ain/aic)" ;;
                *Qwen3-4B*)          echo "Qwen3 4B (~2.6G) — быстрая универсальная модель, экономит RAM" ;;
                *Qwen3-8B*)          echo "Qwen3 8B (~5.0G) — глубокая логика и сложные темы (есть /think)" ;;
                *)                   ls -lh "$HOME/.local/share/llama-models/{}" | awk "{print \$5, \$9}" ;;
              esac')
          [ -n "$picked" ] && picked="$models_dir/$picked"
        fi

        [ -z "$picked" ] || [ ! -f "$picked" ] && echo "Model not found" >&2 && return 1
        printf "LLAMA_MODEL=%s\n" "$picked" > "$env_file"
        echo "Active model -> $(basename "$picked")"
        if systemctl --user is-active -q llama-server; then
          systemctl --user restart llama-server
          pkill -RTMIN+12 -x .waybar-wrapped 2>/dev/null || true
        fi
      }

      _ai_cmd_widget() {
        [ -z "$BUFFER" ] && return
        local prompt="$BUFFER"
        local phrases=(
          "thinking hard..."
          "cooking up a command..."
          "parsing flags..."
          "brewing bash magic..."
          "consulting the man pages..."
          "wiring pipes..."
          "crunching tokens..."
        )
        BUFFER="# ''${phrases[$((RANDOM % ''${#phrases[@]} + 1))]}"
        zle -R
        _ai_ensure_running
        local cmd=$(jq -n --arg content "$prompt" '{messages: [{role: "system", content: "Return ONLY a single valid Linux Zsh command. No markdown code blocks, no backticks, no explanations."}, {role: "user", content: $content}], temperature: 0.1}' |
          curl -s "${baseUrl}/v1/chat/completions" -H "Content-Type: application/json" -d @- |
          jq -r '.choices[0].message.content // empty | gsub("`"; "")' |
          sed -E 's/^[[:space:]]+//; s/[[:space:]]+$//' |
          head -n 1)
        rm -f /tmp/llama_generating
        pkill -RTMIN+12 -x .waybar-wrapped 2>/dev/null || true
        if [ -n "$cmd" ]; then
          BUFFER="$cmd"
          CURSOR=''${#BUFFER}
        else
          BUFFER="$prompt"
        fi
        zle redisplay
      }
      zle -N _ai_cmd_widget
      bindkey '^A' _ai_cmd_widget
      _ai_bind() { bindkey '^A' _ai_cmd_widget; }
      precmd_functions+=(_ai_bind)
    '';

    programs.nixvim = {
      plugins.codecompanion = {
        enable = true;
        settings = {
          adapters = {
            http = {
              llama = {
                __raw = ''
                  function()
                    return require("codecompanion.adapters").extend("openai_compatible", {
                      env = {
                        url = "${baseUrl}",
                        api_key = "sk-local",
                        chat_url = "/v1/chat/completions",
                      },
                      schema = {
                        model = { default = "local-model" },
                      },
                    })
                  end
                '';
              };
            };
          };
          interactions = {
            chat = { adapter = "llama"; };
            inline = { adapter = "llama"; };
          };
        };
      };

      keymaps = [
        {
          mode = [ "n" "v" ];
          key = "<leader>aa";
          action = "<cmd>CodeCompanionChat Toggle<CR>";
          options.desc = "AI: Toggle Chat";
        }
        {
          mode = "v";
          key = "<leader>as";
          action = ":CodeCompanion Summarize the selected text or code concisely<CR>";
          options.desc = "AI: Summarize selection";
        }
        {
          mode = "v";
          key = "<leader>ae";
          action = ":CodeCompanion Explain what this code or config does<CR>";
          options.desc = "AI: Explain selection";
        }
      ];

      autoCmd = [
        {
          event = "User";
          pattern = "CodeCompanionRequestStarted";
          command = "silent !sh -c 'touch /tmp/llama_generating; (systemctl --user is-active -q llama-server || (systemctl --user start llama-server && for i in $(seq 1 150); do curl -sf ${baseUrl}/health >/dev/null 2>&1 && break; sleep 0.1; done)); pkill -RTMIN+12 -x .waybar-wrapped 2>/dev/null || true'";
        }
        {
          event = "User";
          pattern = "CodeCompanionRequestFinished";
          command = "silent !sh -c 'rm -f /tmp/llama_generating; pkill -RTMIN+12 -x .waybar-wrapped 2>/dev/null || true'";
        }
      ];
    };
  };
}
