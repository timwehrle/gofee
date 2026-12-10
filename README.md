# Gofee

A Go CLI for generating passwords and PINs. It uses the system's cryptographic random source and runs offline by default.

```sh
go build .
./gofee --help
./gofee --length 24
./gofee --type pin --length 6
./gofee --quantum --quiet
```

`--quantum` mixes the latest successful [CURBy quantum result](https://random.colorado.edu/) with fresh local randomness. The pulse is public and may be historical. Gofee relies on the HTTPS endpoint for provenance and exits with an error if the fetch fails or the result is invalid.

The password goes to stdout. The entropy upper bound and, in quantum mode, the pulse details go to stderr. Use `--quiet` to suppress them.

Run tests with `make test`. With GoReleaser v2.19.0 installed, run `make build` to create snapshot archives in `dist/`.
