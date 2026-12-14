# Discordo &middot; [![discord](https://img.shields.io/discord/1297292231299956788?color=5865F2&logo=discord&logoColor=white)](https://discord.com/invite/VzF9UFn2aB) [![license](https://img.shields.io/github/license/ayn2op/discordo?logo=github)](https://github.com/ayn2op/discordo/blob/master/LICENSE)

Discordo is a lightweight Discord terminal client. This fork adds Noctalia colors,
square borders, and a dedicated Kitty launcher.

![Discordo in Kitty](docs/screenshot.png)

The interface inherits the terminal foreground and background and uses ANSI
accents, so it follows Noctalia's generated Kitty theme. Custom styles in
`config.toml` override these defaults. Mouse support is enabled by default.

## Installation

### Arch Linux and CachyOS (Noctalia fork)

On x86_64, add the [Disroot package repository](docs/arch-packages.md) once.
If `dtach` is missing, install it with `paru -S dtach` (AUR), or build it from
the AUR with `makepkg`. Then install Discordo:

```sh
sudo pacman -Syu souzaricardo.apps.git.disroot.org/discordo-noctalia
```

Future versions are included in normal `sudo pacman -Syu` upgrades.

Open **Discordo** from your launcher to use a persistent Kitty session. Close
the window to return to the tray, or click the tray icon to toggle the window.
The green badge marks unread conversations (unmuted DMs and server notifications).
Choose **Quit** from the tray menu to disconnect. To start hidden at login,
put `discordo desktop --background` in your XDG autostart entry.
Running `discordo` directly in a terminal is still a foreground session.

The left rail opens servers and Direct Messages. The middle pane shows the
selected server's channels or your DM conversations, and the chat takes the
remaining width. Server icons fall back to initials when unavailable.
Click a tile or use `Ctrl+G`, arrows, and `Enter` to switch server or DM view.
`Alt+C` focuses Channels, `Ctrl+K` finds a channel or DM, and `Alt+M` toggles
the optional members pane. `Alt+G` hides or shows the sidebar.
Read channels stay gray; unread ones turn white and bold with a green dot, and
a red dot and a red pill count mentions. The open room sits in a blue pill. On
the rail, the open server's icon sits in a gray square (blue under the keyboard
cursor), and a corner dot marks unread servers or a red number counts mentions. Discord's
hidden-channel placeholders are omitted by default. Use **Show hidden** at the
bottom of the Channels pane, or press `H` in that pane, to toggle them.
Opening a voice room keeps focus in Channels; `Alt+J` joins or leaves from
either Channels or the room's text chat. Focus the composer with `Ctrl+I`
to send text when the server permits it.

### Upstream prebuilt binaries

You can download and install a [prebuilt binary here](https://nightly.link/ayn2op/discordo/workflows/ci/main) for Windows, macOS, or Linux.

### Upstream package managers

- Arch Linux: `yay -S discordo-git`
- Gentoo (available on the guru repos as a live ebuild): `emerge net-im/discordo`
- FreeBSD: `pkg install discordo` or via the ports system `make -C /usr/ports/net-im/discordo install clean`
- Nix: Add `pkgs.discordo` to `environment.systemPackages` or `home.packages`
- Android (Termux): `pkg install discordo`

- Windows (Scoop):

```sh
scoop bucket add vvxrtues https://github.com/vvirtues/bucket
scoop install discordo
```

### Building from source

Requires [Go](https://go.dev/dl). Voice support requires a C compiler, and `libpulse` or `libasound` on Linux.

```sh
git clone https://git.disroot.org/souzaricardo/discordo.git
cd discordo
go build .
```

#### Tags

- `no_voice` to build without voice support.
- `no_spoof_tls_fingerprint` to build without TLS fingerprint spoofing.
- `no_syntax_highlighting` to build without syntax highlighting in code blocks.

## Usage

### Password (UI)

1. Run the `discordo` executable with no arguments.

2. Open the "Password" tab, enter your email address or E.164-formatted phone number and password, then click the "Login" button.

3. If Discord asks for an authenticator code, enter the current six-digit code and choose "Verify".

### QR (UI)

1. Run the `discordo` executable with no arguments.

2. Open the "QR" tab and scan the code with the Discord mobile app.

3. Confirm the sign-in on your phone. If Discord requires a CAPTCHA, try password
   sign-in or use the official Discord app or website.

Successful sign-ins are saved through the system keyring when available.

## Configuration

The configuration file allows you to configure and customize the behavior, keybindings, and theme of the application.

- Unix: `$XDG_CONFIG_HOME/discordo/config.toml` or `$HOME/.config/discordo/config.toml`
- Darwin: `$HOME/Library/Application Support/discordo/config.toml`
- Windows: `%AppData%/discordo/config.toml`

Use `-config-path` to change the path.

Discordo uses the default configuration if a configuration file is not found in the aforementioned path; however, the default configuration file is not written to the path. [The configuration reference can be found here](./docs/config.md).

## Logs

The log file is replaced on each run.

- Unix: `$XDG_CACHE_HOME/discordo/logs.txt` or `$HOME/.cache/discordo/logs.txt`
- Darwin: `$HOME/Library/Caches/discordo/logs.txt`
- Windows: `%LocalAppData%/discordo/logs.txt`

Use `-log-path` to change the path, and `-log-level` (`debug`, `info`, `warn`, or `error`) to set the verbosity of what is logged.

## License

Copyright (C) 2025-present ayn2op

This project is licensed under the GNU General Public License v3.0 (GPL-3.0).
See the [LICENSE](./LICENSE) file for the full license text.

# Disclaimer

> [!IMPORTANT]
> Automated user accounts or "self-bots" are against Discord's Terms of Service. I am not responsible for any loss caused by using "self-bots" or Discordo.

## Credits

Thanks to these open source projects:

- [Discordo](https://github.com/ayn2op/discordo) (GPL-3.0): the terminal client this fork builds on.
- [Noctalia](https://github.com/noctalia-dev/noctalia) (MIT): desktop palette and Kitty theme.
- [dtach](https://github.com/crigler/dtach) (GPL-2.0-or-later): keeps the Discord session alive between Kitty windows.
