# Gofee

Generate passwords and PINs offline using Go's `crypto/rand`.

## Install

```sh
brew tap timwehrle/gofee https://github.com/timwehrle/gofee
brew install timwehrle/gofee/gofee
```

From a clone, run `go build .` and use `./gofee`.

## Usage

```sh
gofee --length 24
gofee --type pin --length 6
gofee --quantum
gofee --help
```

`--quantum` mixes the latest successful public [CURBy pulse](https://random.colorado.edu/) with fresh local randomness. The pulse may be historical. If the fetch fails or the response is invalid, Gofee exits with an error.

The password goes to stdout. `--quiet` suppresses diagnostics on stderr. On macOS, `gofee --quiet | pbcopy` keeps the password out of terminal scrollback. Clipboard history and sync may retain it.

Run tests with `make test`.
