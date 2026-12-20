# CI and release verification

## Continuous integration

Pushes to `main` and pull requests targeting `main` run formatting validation, unit tests, `go vet`, race-enabled tests, Staticcheck, and govulncheck. Staticcheck is installed at `v0.8.2`; govulncheck at `v1.1.4`. These checks fail the workflow when they report an error or vulnerability.

## Release validation

Pushing a `v*` tag starts the release workflow. Its validation job runs tests and vet, builds a GoReleaser snapshot for the configured Linux, macOS, and Windows amd64/arm64 targets, checks all six archives contain the expected executable, and verifies generated SHA-256 checksums. Publication depends on successful validation.

The publication job creates the GitHub release and assets with GoReleaser, signs each archive and `checksums.txt` with keyless Cosign using GitHub Actions OIDC, and creates GitHub build provenance attestations for the archives and checksum file. Signature bundles are uploaded as `<artifact>.sigstore.json`. These claims apply only after a tag has completed the workflow successfully; this documentation does not itself assert that any current release has them.

## Verify a downloaded archive

Download an archive, its matching `.sigstore.json` bundle, and `checksums.txt` from the same GitHub release. Verify the checksum from the directory containing the archive and checksum file:

```sh
sha256sum -c checksums.txt
```

For a Windows environment, use `certutil -hashfile <archive> SHA256` and compare the digest with the matching line in `checksums.txt`.

Verify the Cosign signature bundle. Replace the archive name with the downloaded file. For tags named `v1.2.3`, the expected certificate identity refers to this repository's release workflow at that tag:

```sh
cosign verify-blob \
  --bundle vitals_1.2.3_linux_amd64.tar.gz.sigstore.json \
  --certificate-identity-regexp '^https://github.com/Inengs/vitals/.github/workflows/release.yml@refs/tags/v.*$' \
  --certificate-oidc-issuer 'https://token.actions.githubusercontent.com' \
  vitals_1.2.3_linux_amd64.tar.gz
```

Verify GitHub provenance with GitHub CLI:

```sh
gh attestation verify vitals_1.2.3_linux_amd64.tar.gz --repo Inengs/vitals
```

Repeat for each file whose signature or attestation you want to verify. The attestation ties an artifact digest to the repository/workflow identity and build context; it does not prove the source is vulnerability-free or that the binary is safe for every use. Keep the downloaded artifact, signature bundle, checksum, and release tag together.

## Triggering a secured release

After merging the workflow changes, push a version tag such as `v0.1.1`. The tag must point to the intended commit. The validate job must pass before the release job can publish. Then inspect the workflow run and confirm the release contains archives, `checksums.txt`, signature bundles, and GitHub attestations before announcing it.
