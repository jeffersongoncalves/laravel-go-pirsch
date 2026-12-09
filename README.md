![Laravel Go Pirsch](banners/laravel-go-pirsch.png)

# Laravel Go Pirsch

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-pirsch?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-pirsch/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-pirsch/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-pirsch/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-pirsch?style=flat-square)](LICENSE.md)

[Pirsch Analytics script](https://pirsch.io) for [Laravel for Go](https://go.laravel.com), with its settings stored in the database: change them without a deploy.

Go port of [jeffersongoncalves/laravel-pirsch](https://github.com/jeffersongoncalves/laravel-pirsch). The settings live in the same `settings` rows (group `pirsch`), through [laravel-go-settings](https://github.com/jeffersongoncalves/laravel-go-settings), so a PHP app and a Go app can share them.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-pirsch
```

Register the settings package (it creates the `settings` table):

```go
import (
	settings "github.com/jeffersongoncalves/laravel-go-settings"
	pirsch "github.com/jeffersongoncalves/laravel-go-pirsch"
)

laravel.Options{
	Packages: []laravel.Package{settings.New()},
}
```

## Usage

```go
err := settings.Save(r, pirsch.Settings{IdentificationCode: new("AbC123")})

// in your layout's <head>; "" without a valid code
head, err := pirsch.Render(r)
```

`Render` returns a `template.HTML` and adds the request's CSP nonce (`vite.CSPNonce`, set by [laravel-go-security-headers](https://github.com/jeffersongoncalves/laravel-go-security-headers)). `pirsch.Script(settings, nonce)` renders from given settings (`nonce` `""` for none).

## Settings

`Settings`, json names = row names:

| Setting | Default | Meaning |
|---|---|---|
| `identification_code` | `nil` | Pirsch identification code (letters and digits). Anything else renders nothing. |

Missing rows read as the defaults above (the PHP settings migration's values).

## Errors

The PHP package renders nothing when the settings can't be read; `Render` returns the `error` instead.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
