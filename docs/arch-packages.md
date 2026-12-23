# Arch package

Discordo's package is in Ricardo's signed pacman repository on GitHub. Its
[README](https://github.com/CommanderSouza/arch-packages#set-up) shows how to add it
to pacman; then follow the [installation steps](../README.md#arch-linux-and-cachyos-noctalia-fork).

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

Push the release commit to Disroot and GitHub first. For any changed package,
bump `pkgver` for a new app version or `pkgrel` for a packaging-only revision
before building. Then publish the exact `.pkg.tar.zst` from that build with the
repository's script, which signs it, attaches it to a GitHub release of this
repository and adds it to the pacman repository:

```sh
fish ~/Projects/arch-packages/publish.fish ~/Projects/discordo
```

Keep published versions immutable. Builds and uploads are manual and happen
per release.
