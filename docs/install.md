# Install

This page tells how to install wanonymizer, how to verify a download, and
how to run the unsigned binary on macOS.

Each release is published on these channels.

- Homebrew (macOS):

  ```sh
  brew install --cask stefanoginella/tap/wanonymizer
  ```

  The fully qualified name trusts only this cask, because Homebrew
  requires explicit trust for non-official taps. To use the short name
  `wanonymizer`, first run:

  ```sh
  brew tap stefanoginella/tap
  brew trust --cask stefanoginella/tap/wanonymizer
  ```

- Debian and Ubuntu: download the `.deb` for your CPU (amd64 or arm64)
  from the [releases page](https://github.com/stefanoginella/wanonymizer/releases),
  then run `sudo apt install ./wanonymizer_<version>_linux_<cpu>.deb`.

- Fedora, RHEL, and other RPM systems: download the `.rpm` for your CPU
  (amd64 or arm64), then run
  `sudo dnf install ./wanonymizer_<version>_linux_<cpu>.rpm`.

- Archives: a `.tar.gz` for macOS and Linux and a `.zip` for Windows,
  each for amd64 and arm64, on the releases page. An archive has no top
  folder: it unpacks `LICENSE`, `LICENSE-betterleaks`, `README.md`,
  `THIRD_PARTY_NOTICES`, and the binary into the folder you unpack it
  in, where `tar` replaces
  files of the same name.
  So unpack it into an empty folder:

  ```sh
  mkdir wanonymizer
  tar -xzf wanonymizer_<version>_<os>_<cpu>.tar.gz -C wanonymizer
  ```

  ```powershell
  Expand-Archive wanonymizer_<version>_windows_<cpu>.zip -DestinationPath wanonymizer
  ```

  Then put `wanonymizer` (or `wanonymizer.exe`) on your `PATH`.

- From source, with Go 1.27.5 or later:

  ```sh
  go install github.com/stefanoginella/wanonymizer/cmd/wanonymizer@latest
  ```

A tag with a prerelease suffix, such as `v1.2.0-rc.1`, is published as
a GitHub prerelease, with its files, checksums, and attestations; the
Homebrew cask, like `go install ...@latest`, stays on the last stable
release.

## Verify a download

Each release lists the SHA-256 of every archive and package in
`checksums.txt`. Download it next to your file, then run:

```sh
sha256sum --ignore-missing --check checksums.txt         # Linux
shasum -a 256 --ignore-missing --check checksums.txt     # macOS
```

On Windows, in PowerShell, print the file's SHA-256 and its line of
`checksums.txt`; the two hashes must be equal:

```powershell
(Get-FileHash -Algorithm SHA256 <file>).Hash.ToLower()
Select-String -SimpleMatch <file> checksums.txt
```

Each file of `checksums.txt` also has a GitHub build provenance
attestation. With the [GitHub CLI](https://cli.github.com/), this
command checks that the attestation of your file was signed by the
`release.yml` workflow of this repository:

```sh
gh attestation verify <file> --repo stefanoginella/wanonymizer \
  --signer-workflow stefanoginella/wanonymizer/.github/workflows/release.yml
```

## macOS: unsigned binaries

The macOS binaries are not signed or notarized. The Homebrew cask
removes the quarantine attribute itself. For a direct download, remove
it before the first run, or macOS blocks the binary:

```sh
xattr -dr com.apple.quarantine <path to the binary>
```

`<path to the binary>` is the unpacked `wanonymizer` binary, as in the
cask. Run it on the binary only: on a folder, it would also remove the
attribute from every other download in that folder.
