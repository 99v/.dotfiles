# Language Server Protocol (LSP) servers configuration
{ ... }:
{
  programs.nixvim.plugins.lsp = {
        enable = true;
        servers = {
          nil_ls.enable = true;
          yamlls.enable = true;
          terraformls.enable = true;
          bashls.enable = true;
          dockerls.enable = true;
          gopls.enable = true;
        };
  };
}
