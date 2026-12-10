# Neovim plugins, UI components, and completion settings
{ ... }:
{
  programs.nixvim.plugins = {
      luasnip.enable = true;
      friendly-snippets.enable = true;
      lsp-format.enable = true;

      lualine = {
        enable = true;
        settings = {
          sections.lualine_c = [
            ""
            {
              __unkeyed-1 = "filename";
              symbols = {
                modified = "●";
                readonly = "  ";
                unnamed = "[No Name]";
                newfile = "[New]";
              };
            }
            "%="
          ];
          options = {
            globalstatus = true;
            section_separators = {
              left = "";
              right = "";
            };
            component_separators = {
              left = "";
              right = "";
            };
          };
        };
      };

      web-devicons.enable = true;

      noice = {
        enable = true;
        settings = {
          cmdline.view = "cmdline";
          presets.command_palette = false;
          lsp.override = {
            "vim.lsp.util.convert_input_to_markdown_lines" = true;
            "vim.lsp.util.stylize_markdown" = true;
          };
          presets = {
            bottom_search = true;
            long_message_to_split = true;
          };
          views.cmdline_popup = {
            position = {
              row = "110%";
              col = "50%";
            };
          };
        };
      };

      notify.enable = true;
      nui.enable = true;

      telescope.enable = true;
      treesitter.enable = true;

      neo-tree = {
        enable = true;
        settings.enable_git_status = true;
        settings.close_if_last_window = true;
      };

      oil = {
        enable = true;
        settings = {
          skip_confirm_for_simple_edits = true;
          view_options.show_hidden = true;
        };
      };

      flash = {
        enable = true;
        settings = {
          labels = "asdfghjklweruiovm";
          search.enabled = true;
        };
      };

      which-key = {
        enable = true;
        settings.spec = [
          { __unkeyed-1 = "<leader>c"; group = "Code"; }
          { __unkeyed-1 = "<leader>f"; group = "Find"; }
          { __unkeyed-1 = "<leader>g"; group = "Git"; }
          { __unkeyed-1 = "<leader>x"; group = "Diagnostics"; }
          { __unkeyed-1 = "<leader>b"; group = "Buffer"; }
        { __unkeyed-1 = "<leader>a"; group = "AI"; }
        ];
      };
      ts-comments.enable = true;

      nvim-autopairs.enable = true;
      indent-blankline.enable = true;
      trouble.enable = true;

      cmp = {
        enable = true;
        autoEnableSources = true;
        settings = {
          sources = [
            { name = "nvim_lsp"; }
            { name = "path"; }
            { name = "luasnip"; }
            { name = "buffer"; }
          ];
          mapping = {
            "<C-Space>" = "cmp.mapping.complete()";
            "<CR>" = "cmp.mapping.confirm({ select = true })";
            "<Tab>" = "cmp.mapping(cmp.mapping.select_next_item(), {'i', 's'})";
            "<S-Tab>" = "cmp.mapping(cmp.mapping.select_prev_item(), {'i', 's'})";
          };
        };
      };

      gitsigns = {
        enable = true;
        settings = {
          current_line_blame = true;
          signs = {
            add = {
              text = "▎";
            };
            change = {
              text = "▎";
            };
          };
        };
      };

    codecompanion = {
      enable = true;
      settings = {
        adapters = {
          http = {
            llama = {
              __raw = ''
                function()
                  return require("codecompanion.adapters").extend("openai_compatible", {
                    env = {
                      url = "http://127.0.0.1:8080",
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
  };
}
