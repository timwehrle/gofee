# Gofee

Offline password, PIN, and passphrase generator.

## Install

```sh
brew tap timwehrle/gofee https://github.com/timwehrle/gofee
brew install timwehrle/gofee/gofee
```

From source, run `go build .`.

## Usage

```sh
gofee --length 24
gofee --type pin --length 6
gofee --type memorable
```

`--type memorable` generates eight words by default. Use `--length` to choose 8–64 words.

Use `--quiet` to print only the generated secret. On macOS, copy it with `gofee --quiet | pbcopy`.

Run `gofee --help` for all flags.

Word list by Joseph Bonneau and EFF. [Source](https://www.eff.org/files/2016/09/08/eff_short_wordlist_1.txt) · [CC BY 3.0 US](https://creativecommons.org/licenses/by/3.0/us/)
