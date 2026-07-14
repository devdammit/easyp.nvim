local M = {}

local function plugin_root()
  local src = debug.getinfo(1, 'S').source:sub(2)
  return vim.fs.normalize(vim.fs.dirname(src) .. '/../..')
end

M.defaults = {
  -- Command to start the server. Defaults to the binary built inside the
  -- plugin directory (`go build -o bin/easyp-lsp ./cmd/easyp-lsp`).
  cmd = nil,
  -- Name of the easyp CLI binary the server shells out to.
  easyp_bin = 'easyp',
  -- Diagnostic severity for lint issues: error | warning | info | hint.
  severity = 'warning',
}

local did_setup = false

function M.setup(opts)
  -- plugin/easyp.lua auto-setup must not override an explicit user setup()
  if did_setup and not opts then
    return
  end
  did_setup = true

  opts = vim.tbl_deep_extend('force', M.defaults, opts or {})
  local cmd = opts.cmd or { plugin_root() .. '/bin/easyp-lsp' }

  vim.lsp.config('easyp', {
    cmd = cmd,
    filetypes = { 'proto' },
    -- Only activate inside projects that have easyp.yaml somewhere up the
    -- tree; on_dir is skipped otherwise, so the server never starts.
    root_dir = function(bufnr, on_dir)
      local root = vim.fs.root(bufnr, { 'easyp.yaml' })
      if root then
        on_dir(root)
      end
    end,
    init_options = {
      easypBin = opts.easyp_bin,
      severity = opts.severity,
    },
  })
  vim.lsp.enable('easyp')
end

return M
