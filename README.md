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
gofee --quantum
```

- `memorable` defaults to eight short, hyphen-separated words. `--length` sets the word count (8–64).
- `--quantum` mixes a public [CURBy pulse](https://random.colorado.edu/) with local randomness. Fetch failures stop generation.
- `--quiet` suppresses diagnostics. The password still goes to stdout. On macOS, `gofee --quiet | pbcopy` copies it without displaying it. Clipboard history may retain it.

Run `gofee --help` for all flags.

Word list by Joseph Bonneau and EFF. [Source](https://www.eff.org/files/2016/09/08/eff_short_wordlist_1.txt) · [CC BY 3.0 US](https://creativecommons.org/licenses/by/3.0/us/)
