return {
  {
    "folke/snacks.nvim",
    opts = {
      picker = {
        sources = {
          files = {
            hidden = true, -- show dotfiles in fuzzy file search
          },
          explorer = {
            hidden = true, -- show dotfiles in the project tree
          },
        },
      },
    },
  },
}
