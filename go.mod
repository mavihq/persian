module github.com/amiranmanesh/persian

// Go 1.22 is the oldest supported toolchain: it is the release that made loop
// variables per-iteration, which the tests rely on. The package itself has no
// dependencies and uses nothing newer.
go 1.22
