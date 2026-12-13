{ ... }:

{
  networking.hostName = "thin";

  imports = [
    ./hardware.nix
    ./boot.nix
    ./thinkpad.nix
    ../../modules
  ];

  mySystem = {
    virtualization.enable = true;
    netLab.enable = true;
  };

  system.stateVersion = "25.11";
  mySystem.ai = {
    enable = true;
    modelPath = "/home/user/.local/share/llama-models/qwen2.5-coder-7b-instruct-q4_k_m.gguf";
  };
}
