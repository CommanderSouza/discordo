# Discordo &middot; [![discord](https://img.shields.io/discord/1297292231299956788?color=5865F2&logo=discord&logoColor=white)](https://discord.com/invite/VzF9UFn2aB) [![license](https://img.shields.io/github/license/ayn2op/discordo?logo=github)](https://github.com/ayn2op/discordo/blob/master/LICENSE)

Discordo is a lightweight Discord terminal client. This fork redraws it in the
style of the other Noctalia terminal apps: panes without boxes, a server rail,
message cards, and the colors of your desktop, followed live. It also adds a
Kitty launcher that keeps Discordo in the tray.

![Discordo with the Noctalia palette](docs/screenshot.png)

## Look

- **Colors:** Discordo reads the palette Noctalia writes for Luciole
  (`$XDG_CONFIG_HOME/luciole/colors.toml`) and redraws itself whenever Noctalia
  rewrites it, so a new wallpaper or color scheme reaches the chat without a
  restart. Turn on the **Luciole** template in Noctalia's app theming if the file
  is missing. Set `DISCORDO_PALETTE` to follow another file in the same format.
  While it runs Discordo also sets the terminal's default background, text and
  cursor colors to the palette's (and restores them on exit), so no cell shows a
  different grey than the surfaces next to it, as in WhatsTUI; a new window of
  the desktop session gets them again. The palette is drawn in 24-bit color:
  `COLORTERM=truecolor` is set for the desktop session, and for Kitty, Ghostty,
  foot, Alacritty, WezTerm, Contour and Rio when it is unset, because tcell would
  otherwise round every color to the nearest of 256 and turn the dark surfaces
  plain grey. Set `COLORTERM` yourself for another 24-bit terminal.
  Without a palette Discordo uses the terminal's ANSI colors. Styles set under
  `[theme]` in `config.toml` always win over the palette.
- **Panes:** the server rail, the channels of the open server (with your name
  and status at the bottom; one blank row sits above each category), the chat, and the optional members pane sit side by
  side with a line between them. The rule under a pane's header takes the
  accent color while that pane has the keyboard. Set `ui.border.enabled = true`
  to draw every pane in a box as before.
- **Messages:** consecutive messages of one person are grouped under their name,
  in their role color, with a tile holding their initial until the avatar loads.
  Days are marked **Today**, **Yesterday** or by date, and a red **NEW** line
  marks where the messages you had not read start. Replies show what they answer
  on one line above them, reactions are chips (yours in the accent color),
  attachments show their size and open with a click in Kitty, embeds are cards
  with their color down the left, and messages that mention you are highlighted.
- **Composer:** a field of its own color that names the channel and shows what
  it is doing (replying, editing, attached files) above the text.

## Installation

### Arch Linux and CachyOS (Noctalia fork)

On x86_64, add the [pacman repository](https://github.com/CommanderSouza/arch-packages#set-up) once.
If `dtach` is missing, install it with `paru -S dtach` (AUR), or build it from
the AUR with `makepkg`. Then install Discordo:

```sh
sudo pacman -Syu souzaricardo/discordo-noctalia
```

Future versions are included in normal `sudo pacman -Syu` upgrades.

Open **Discordo** from your launcher to use a persistent Kitty session. Close
the window to return to the tray, or click the tray icon to toggle the window.
The green badge marks unread conversations (unmuted DMs and server notifications).
Choose **Quit** from the tray menu to disconnect. To start hidden at login,
put `discordo desktop --background` in your XDG autostart entry.
Running `discordo` directly in a terminal is still a foreground session.

### Navigation

The left rail opens servers and Direct Messages. The middle pane shows the
selected server's channels or your DM conversations, and the chat takes the
remaining width. Server icons fall back to initials when unavailable. Read
channels stay gray; unread ones turn bold with a dot, and a red dot and a red
pill count mentions. The open room sits in an accent pill. On the rail, the open
server's icon sits in a square, and a corner dot marks unread servers or a red
number counts mentions. Discord's hidden-channel placeholders are omitted by
default: click **○ hidden** at the bottom of the Channels pane, or press `H`
there, to show them. Opening a voice room keeps focus in Channels; `Alt+J`
joins or leaves from either Channels or the room's text chat.

## Hotkeys

These are the defaults; every one can be changed under `[keybinds]` in
`config.toml` ([reference](docs/config.md)). `Alt+.` shows or hides the help bar
and `Ctrl+.` shows every hotkey of the focused pane.

| Key | Action |
| --- | --- |
| `Ctrl+G` | Focus the server rail |
| `Alt+C` | Focus Channels |
| `Ctrl+T` | Focus the messages |
| `Ctrl+I` | Focus the composer |
| `Ctrl+Y` | Focus Members |
| `Ctrl+H` / `Ctrl+L` | Focus the previous or next pane |
| `Ctrl+K` | Find a channel or DM |
| `Alt+G` | Show or hide the sidebar |
| `Alt+M` | Show or hide Members |
| `Alt+J` | Join or leave the voice room |
| `Alt+V` / `Alt+D` / `Alt+L` | Mute, deafen, leave voice |
| `Ctrl+Z` | Suspend |
| `Ctrl+D` | Log out |
| `Ctrl+C` | Quit |

In Channels:

| Key | Action |
| --- | --- |
| `j` / `k`, `↓` / `↑` | Move |
| `Enter` | Open |
| `J` / `K` | Next or previous unread channel |
| `H` | Show or hide hidden channels |
| `v` | Join or leave the voice channel |
| `>` / `<` / `0` | Raise, lower, mute a voice member |
| `-` / `_` / `p` | Collapse the parent, collapse all, go to the parent |
| `i` | Copy the ID |

In the messages:

| Key | Action |
| --- | --- |
| `j` / `k`, `↓` / `↑` | Select the next or previous message |
| `g` / `G` | Select the first or last message |
| `J` / `K` | Scroll |
| `r` / `R` | Reply with or without a mention |
| `s` | Select the message replied to |
| `e` / `d` | Edit or delete your message |
| `a` | React |
| `o` / `O` | Open an attachment or link, or open it in the browser |
| `D` | Download an attachment |
| `p`, `h` / `l` | Play a voice message, seek |
| `y` / `u` / `i` | Copy the text, a link or the ID |
| `Esc` | Clear the selection |

In the composer:

| Key | Action |
| --- | --- |
| `Enter` / `Shift+Enter` | Send, new line |
| `↑` | Edit your last message |
| `Tab` | Complete a mention or emoji |
| `Shift+Tab` | Mention or not the person replied to |
| `Ctrl+E` | Write in `$EDITOR` |
| `Ctrl+\` | Attach files |
| `Ctrl+V` | Paste text or an image |
| `Ctrl+U` | Undo |
| `Esc` | Cancel the reply or edit |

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

## Screenshot

`docs/screenshot.png` is drawn by a test from made-up servers and messages, with
no Discord account involved:

```sh
DISCORDO_SCREENSHOT=$PWD/docs/screenshot.png go test ./internal/ui/chat -run TestScreenshot
```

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
- [Noctalia](https://github.com/noctalia-dev/noctalia-shell) (MIT): desktop palette, its Luciole palette template and Kitty theme.
- [WhatsTUI for Noctalia](https://git.disroot.org/souzaricardo/whatstui) and
  [Rossignol](https://git.disroot.org/souzaricardo/rossignol): the look of the redesign and how the palette is followed.
- [Papirus icon theme](https://github.com/PapirusDevelopmentTeam/papirus-icon-theme) (GPL-3.0): the Discord logo on the rail.
- [dtach](https://github.com/crigler/dtach) (GPL-2.0-or-later): keeps the Discord session alive between Kitty windows.
