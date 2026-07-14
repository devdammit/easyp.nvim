local M = {}

local function plugin_root()
  local src = debug.getinfo(1, 'S').source:sub(2)
  return vim.fs.normalize(vim.fs.dirname(src) .. '/../..')
end

M.defaults = {
  -- Command to start the server. Defaults to the binary built inside the
  -- plugin directory (`go build -o bin/easyp-lsp ./cmd/easyp-lsp`).
  cmd = nil,
  -- easyp CLI invocation: a string ("easyp") or a list for wrappers,
  -- e.g. { "go", "tool", "easyp" } to use a version pinned in go.mod.
  easyp_bin = 'easyp',
  -- Proto import root relative to the project root (passed to easyp as -r).
  -- nil = auto-detect from generate.inputs[].directory.root in easyp.yaml.
  lint_root = nil,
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
      easypCmd = type(opts.easyp_bin) == 'table' and opts.easyp_bin or { opts.easyp_bin },
      lintRoot = opts.lint_root,
      severity = opts.severity,
    },
  })
  vim.lsp.enable('easyp')
end

return M
