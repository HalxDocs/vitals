# Installation

## From Go source

The module declares Go 1.26.8. Install the command with:

```sh
go install github.com/Inengs/vitals/cmd/vitals@latest
```

Go places installed executables in `$(go env GOBIN)` when set, otherwise `$(go env GOPATH)/bin`. Add that directory to your `PATH` if needed.

## Prebuilt releases

Visit [GitHub Releases](https://github.com/Inengs/vitals/releases) and download an archive for your platform if a release is available. GoReleaser is configured for Linux, macOS (Darwin), and Windows on amd64 and arm64. Windows archives use ZIP; other configured targets use tar.gz. The release configuration also produces `checksums.txt`.

Extract the `vitals` executable (or `vitals.exe` on Windows) into a directory on `PATH`. The repository does not currently provide an install script or package-manager tap.

## Verify and update

```sh
vitals help
vitals list
```

Update a Go-installed copy by rerunning the `go install` command. For prebuilt installations, download and replace the executable from a newer published release. The CLI does not currently expose a `--version` flag.
