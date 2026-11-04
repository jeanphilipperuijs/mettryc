# Releasing

Releases are built from version tags by the GitHub Actions workflow in
`.github/workflows/release.yml`.

1. Make sure `main` is tested and its working tree is clean.
2. Update `CHANGELOG.md` and move the completed notes into a versioned section.
3. Create and push a semantic version tag, for example `v1.0.0`:

   ```sh
   git tag -a v1.0.0 -m "Release v1.0.0"
   git push origin v1.0.0
   ```

4. The workflow builds Linux, macOS, and Windows binaries, creates archives and
   SHA-256 checksums, and publishes a GitHub Release with generated notes.
5. Verify the release assets and checksums on GitHub.

The workflow needs the repository's standard `GITHUB_TOKEN` with permission to
write contents. GitHub Actions must be enabled for the repository.

## First public release and Git history

Keep the existing private repository and its history intact during preparation.
To publish without that history, create a separate public repository and push
the release from a new root commit there. Do not force-push rewritten history to
the existing private remote. Before publishing, choose and add a license that
matches the project's ownership and intended distribution; no license is
assumed by this repository.
