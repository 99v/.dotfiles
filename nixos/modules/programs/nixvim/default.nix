# NixVim entry point: core options, leader key, and colorscheme
{ pkgs, ... }:
{
  imports = [
    ./plugins.nix
    ./lsp.nix
    ./keymaps.nix
  ];

  programs.nixvim = {
    nixpkgs.source = pkgs.path;
    enable = true;
    defaultEditor = true;
    extraPackages = with pkgs; [ ripgrep fd ];
    globals.mapleader = " ";

    opts = {
      number = true;
      relativenumber = true;
      shiftwidth = 2;
      tabstop = 2;
      expandtab = true;
      smartindent = true;
      timeoutlen = 200;
      termguicolors = true;
      clipboard = "unnamedplus";
      scrolloff = 8;
      cursorline = true;
      wrap = false;
      cmdheight = 1;
      laststatus = 3;
      hlsearch = false;
      incsearch = true;
      undofile = true;
    };

    colorschemes.catppuccin = {
      enable = true;
      settings.flavour = "mocha";
    };
  };

  programs.nixvim.autoCmd = [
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
}
