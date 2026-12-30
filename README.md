# wanonymizer

wanonymizer will be a command-line tool for WordPress developers,
agencies, and support teams who need to share a copy of a site's
database. It will read a SQL dump of the site and write a new dump, in
which personal data and secrets, such as names, emails, password hashes,
and API keys, are replaced or removed. The new dump can be imported into
a blank site. A report will list what was replaced, what was emptied,
and what was kept, so that you can check the copy before you share it.

The tool will work offline. It will never write to a database or to its
input file.

**The tool cannot read a dump yet.** For now, it only prints its version:

```sh
go run ./cmd/wanonymizer --version
```

## Run the checks

You need Go and `make`, and on Linux also a C compiler such as `gcc`. An
older Go downloads the version that `go.mod` names by itself.

```sh
make tools      # install the check tools into bin/, once
make check      # format, vet, lint, tests, build, and the no-network check
make workflows  # check the GitHub Actions files
make snapshot   # test the release build, without publishing anything
```

## License

[MIT](LICENSE)
