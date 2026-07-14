-- Minimal config for E2E testing:
-- nvim --headless --clean -u testdata/minimal_init.lua testdata/sample/api/bad.proto
local repo = vim.fs.normalize(vim.fs.dirname(vim.fs.dirname(debug.getinfo(1, 'S').source:sub(2))))
vim.opt.rtp:prepend(repo)

require('easyp').setup()

if vim.env.EASYP_E2E == '1' then
  local function dump_and_quit(ok)
    local diags = vim.diagnostic.get(0)
    print(('easyp-e2e: attached=%s diagnostics=%d'):format(tostring(ok), #diags))
    for _, d in ipairs(diags) do
      print(('  %d:%d [%s] %s (%s)'):format(d.lnum + 1, d.col + 1, d.source or '?', d.message, d.code or '?'))
    end
    vim.cmd.cquit({ count = (ok and #diags > 0) and 0 or 1 })
  end

  vim.defer_fn(function()
    local clients = vim.lsp.get_clients({ name = 'easyp' })
    if #clients == 0 then
      dump_and_quit(false)
      return
    end
    -- poll until diagnostics arrive or timeout
    local waited = vim.wait(10000, function()
      return #vim.diagnostic.get(0) > 0
    end, 100)
    dump_and_quit(waited)
  end, 1500)
end
