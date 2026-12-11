{ config, lib, pkgs, ... }:

let
  cfg = config.mySystem.ai;
  baseUrl = "http://localhost:${toString cfg.port}";
in
{
  options.mySystem.ai = {
    enable = lib.mkEnableOption "Local LLM stack (llama-server, Zsh helpers, CodeCompanion)";
    modelPath = lib.mkOption {
      type = lib.types.str;
      default = "/home/user/.local/share/llama-models/qwen2.5-coder-3b-instruct-q4_k_m.gguf";
      description = "Path to GGUF model file";
    };
    port = lib.mkOption {
      type = lib.types.port;
      default = 8080;
    };
  };

  config = lib.mkIf cfg.enable {
    environment.systemPackages = with pkgs; [
      llama-cpp
      jq
    ];

    systemd.user.services.llama-server = {
      description = "Local llama.cpp server";
      wantedBy = [ "default.target" ];
      serviceConfig = {
        ExecStart = "${pkgs.llama-cpp}/bin/llama-server -m ${cfg.modelPath} --host 127.0.0.1 --port ${toString cfg.port} -t 4 -c 4096 --jinja";
        Restart = "on-failure";
        RestartSec = 5;
      };
    };

    programs.zsh.interactiveShellInit = ''
      # Local AI helpers (llama-server :${toString cfg.port})
      _ai_query() {
        local sys_prompt="$1"
        local user_content="$2"
        [ -w /proc/acpi/ibm/led ] && echo "0 blink" > /proc/acpi/ibm/led
        trap 'pkill -USR1 -f thinkpad-led-daemon 2>/dev/null; trap - INT; return 130' INT
        jq -n --arg sys "$sys_prompt" --arg usr "$user_content" '{messages: [{role: "system", content: $sys}, {role: "user", content: $usr}], temperature: 0.2, max_tokens: 1024, repeat_penalty: 1.15, frequency_penalty: 0.3, stream: true}' |
          curl -sN "${baseUrl}/v1/chat/completions" -H "Content-Type: application/json" -d @- |
          sed -u -n 's/^data: //p' |
          jq -Rrj --unbuffered 'select(. != "[DONE]") | fromjson? | .choices[0].delta.content // empty' 2>/dev/null
        echo ""
        trap - INT
        pkill -USR1 -f thinkpad-led-daemon 2>/dev/null
      }

      ais() {
        local pipe_data=""
        [ ! -t 0 ] && pipe_data=$(cat)
        local prompt="$*"
        [ -z "$pipe_data" ] && [ -z "$prompt" ] && return 1
        local full="$prompt"
        [ -n "$pipe_data" ] && full="$(printf "%s\n\n%s" "$prompt" "$pipe_data")"
        _ai_query "Be concise and direct. Summarize the provided text, logs, or command output using clear technical English." "$full" 0.2
      }

      ai() {
        local pipe_data=""
        [ ! -t 0 ] && pipe_data=$(cat)
        local prompt="$*"
        [ -z "$pipe_data" ] && [ -z "$prompt" ] && return 1
        local full="$prompt"
        [ -n "$pipe_data" ] && full="$(printf "%s\n\n%s" "$prompt" "$pipe_data")"
        _ai_query "You are a senior Linux, NixOS, and network engineer. Be concise and direct: give the exact answer, commands, or config first without verbose step-by-step lectures." "$full" 0.4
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
        [ -w /proc/acpi/ibm/led ] && echo "0 blink" > /proc/acpi/ibm/led
        local cmd=$(jq -n --arg content "$prompt" '{messages: [{role: "system", content: "Return ONLY a single valid Linux Zsh command. No markdown code blocks, no backticks, no explanations."}, {role: "user", content: $content}], temperature: 0.1}' |
          curl -s "${baseUrl}/v1/chat/completions" -H "Content-Type: application/json" -d @- |
          jq -r '.choices[0].message.content // empty | gsub("`"; "")' |
          sed -E 's/^[[:space:]]+//; s/[[:space:]]+$//' |
          head -n 1)
        pkill -USR1 -f thinkpad-led-daemon 2>/dev/null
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
                        model = { default = "qwen2.5-coder-3b" },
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
          command = "silent !sh -c '[ -w /proc/acpi/ibm/led ] && echo \"0 blink\" > /proc/acpi/ibm/led'";
        }
        {
          event = "User";
          pattern = "CodeCompanionRequestFinished";
          command = "silent !pkill -USR1 -f thinkpad-led-daemon 2>/dev/null || true";
        }
      ];
    };
  };
}
