# wanonymizer

wanonymizer will be a command-line tool for WordPress developers,
agencies, and support teams who need to share a copy of a site's
database. It will read a SQL dump of the site and write a new dump, in
which personal data and secrets, such as names, emails, password hashes,
and API keys, are replaced or removed. The new dump can be imported into
a blank site.

The tool will not find everything. Some personal data can stay in the
new dump, for example in an option that no rule covers. A report will
list what was replaced, what was emptied, and what was kept, so that you
can check the copy before you share it.

The tool will work offline. It will never write to a database or to its
input file.

**The tool cannot read a dump yet.** For now, it only prints its version:

```sh
go run ./cmd/wanonymizer --version
```

## Run the checks

You need a Git checkout of this repository (a source ZIP file is not
enough), Go 1.21 or newer, `make`, and `curl`, and on Linux also a C
compiler such as `gcc`. If your Go is older than the version that
`go.mod` names, it downloads that version by itself.

Run `make tools` first, and again after a version in
`scripts/install-tools.sh` changes.

```sh
make tools      # install the check tools into bin/
make check      # format, vet, lint, go.mod, tests, build, no-network check
make workflows  # check the GitHub Actions files
make snapshot   # test the release build, without publishing anything
```

Three more commands work with a WordPress test site that has made-up
personal data. They need Docker with Compose 2.23.1 or newer:

```sh
make sites        # look for personal data that stays, and for broken copies
make sites-test   # test the program that "make sites" uses
make sites-build  # build the test site again and replace its exports
```

On a new computer, run `make sites` before `make sites-test`: it downloads
the Docker images. [testsites/README.md](testsites/README.md) describes
the test site, the output of `make sites`, and the steps for a new version
of WordPress.

## License

[MIT](LICENSE)
