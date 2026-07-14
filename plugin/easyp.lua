if vim.g.loaded_easyp then
  return
end
vim.g.loaded_easyp = 1

if vim.fn.has('nvim-0.11') ~= 1 then
  vim.notify('easyp.nvim requires Neovim >= 0.11', vim.log.levels.WARN)
  return
end

require('easyp').setup()
