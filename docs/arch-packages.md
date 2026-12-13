# Disroot Arch package repository

## Set up pacman

Download the public signing key over HTTPS. Before trusting it, check that
`gpg` shows the fingerprint `8BED 439D 56EB 4C42 D0B1 7C9E 5C20 DE02 E092 2FC7`.

```sh
curl -fsSL https://git.disroot.org/api/packages/souzaricardo/arch/repository.key \
  -o disroot-souzaricardo-arch.key
gpg --show-keys --with-fingerprint disroot-souzaricardo-arch.key
```

If the fingerprint matches, import and locally sign the key:

```sh
sudo pacman-key --add disroot-souzaricardo-arch.key
sudo pacman-key --lsign-key 8BED439D56EB4C42D0B17C9E5C20DE02E0922FC7
```

Append this block to `/etc/pacman.conf` (for example, with `sudoedit`). Disroot
signs the packages and repository database. Keep `x86_64` even on CachyOS
systems that also use CPU-specific architectures for their official repos.

```ini
[souzaricardo.apps.git.disroot.org]
SigLevel = Required
Server = https://git.disroot.org/api/packages/souzaricardo/arch/apps/x86_64
```

Follow the [installation steps](../README.md#arch-linux-and-cachyos-noctalia-fork)
for Discordo.

## Build and publish (maintainers)

Build as a regular user from a clean checkout of the release commit. Install
`base-devel`, `desktop-file-utils`, and the runtime dependencies listed in
`packaging/arch/PKGBUILD`, including the AUR package `dtach`. Use the Go version
pinned in `mise.toml`. Run from the checkout root:

```sh
mkdir -p dist
PKGDEST="$PWD/dist" GOAMD64=v1 mise exec -- makepkg -D packaging/arch -Cfdc
```

Here `-d` skips `makepkg`'s dependency check because Go comes from mise. The
build runs the upstream Go tests, checks the packaged version, and validates
the desktop entry.

Push the release commit to Disroot first. For any changed package, bump
`pkgver` for a new app version or `pkgrel` for a packaging-only revision
before building. Upload the exact `.pkg.tar.zst` from that build. Use a
Disroot access token with `write:package` permission at curl's password prompt:

```sh
curl --fail-with-body --user souzaricardo \
  --header 'Content-Type: application/octet-stream' \
  --upload-file 'dist/discordo-noctalia-<pkgver>-<pkgrel>-x86_64.pkg.tar.zst' \
  https://git.disroot.org/api/packages/souzaricardo/arch/apps
```

HTTP 201 confirms a new upload. If a request times out, check the
[package listing](https://git.disroot.org/souzaricardo/-/packages?type=arch)
before retrying. Keep published versions immutable. Builds and uploads are
manual and happen per release.
