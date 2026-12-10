{ pkgs, ... }:

{
  environment.systemPackages = with pkgs; [
    zed-editor
    nixd
    nixfmt
    shfmt
    yamlfmt
    rustc
    cargo
    llama-cpp
    go
    gcc
    gnumake
    pkg-config
    linuxHeaders
    lazygit
    (python312.withPackages (ps: [ ps.pillow ]))
  ];
  systemd.user.services.llama-server = {
    description = "Local llama.cpp server (Qwen2.5-Coder-3B)";
    wantedBy = [ "default.target" ];
    serviceConfig = {
      ExecStart = "${pkgs.llama-cpp}/bin/llama-server -m /home/user/.local/share/llama-models/qwen2.5-coder-3b-instruct-q4_k_m.gguf --host 127.0.0.1 --port 8080 -t 4 -c 16384 --jinja";
      Restart = "on-failure";
      RestartSec = 5;
    };
  };
}
