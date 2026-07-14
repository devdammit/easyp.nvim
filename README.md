# easyp.nvim + easyp-lsp

LSP-обёртка над линтером [easyp](https://easyp.tech) для proto-файлов:

- **`easyp-lsp`** — standalone LSP-сервер на Go (stdio). На `didOpen`/`didSave` запускает `easyp lint` от корня проекта и публикует диагностики по всем файлам проекта.
- **Neovim-плагин** — регистрирует сервер для `filetype=proto` и включает его **только если вверх по дереву от файла найден `easyp.yaml`**.

## Требования

- Neovim >= 0.11
- Go (для сборки сервера)
- `easyp` в `$PATH`

## Установка (lazy.nvim)

```lua
{
  dir = "~/workspace/devdammit/easyp_vim", -- или "devdammit/easyp_vim" с GitHub
  ft = "proto",
  build = "go build -o bin/easyp-lsp ./cmd/easyp-lsp",
}
```

Плагин настраивается сам (см. `plugin/easyp.lua`). Для кастомизации:

```lua
require("easyp").setup({
  cmd = { "/path/to/easyp-lsp" }, -- default: <plugin>/bin/easyp-lsp
  easyp_bin = "easyp",            -- имя/путь CLI easyp
  severity = "warning",           -- error | warning | info | hint
})
```

## Как это работает

1. При открытии `.proto`-буфера Neovim ищет `easyp.yaml` вверх по дереву (`vim.fs.root`). Нет файла — сервер не стартует.
2. Сервер на каждое открытие/сохранение запускает `easyp lint` (формат JSON через `EASYP_FORMAT=json`, c fallback-парсером текстового формата) в корне проекта.
3. Диагностики раскладываются по всем файлам проекта: код правила (`FIELD_LOWER_SNAKE_CASE` и т.п.) попадает в `code`, source — `easyp`. Исчезнувшие замечания очищаются.

Exit-коды easyp: `0` — чисто, `1` — есть замечания (норма), `2` — ошибка импорта (показывается через `window/showMessage`).

## Разработка

```sh
make build   # bin/easyp-lsp
make test    # unit-тесты парсера
```

Тестовый проект: `testdata/sample` (заведомо невалидный `api/bad.proto`).
