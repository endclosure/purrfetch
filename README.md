# Join our community.
**https://discord.com/invite/zBC986rcTj**

# purrfetch

A fast system information tool that brings neofetch's look and fastfetch's
controls together: your distribution's ASCII logo on the left, your machine's
specs on the right, a colour palette, a `spin` animation, selectable modules,
JSON output, and a fastfetch-compatible `config.jsonc` (plus neofetch config
import).

`purrfetch` is a single self-contained binary. It reads information straight
from `/proc`, `/sys` and the environment instead of forking helper programs,
so it has no runtime dependencies and no per-field process spawning (only the
optional GTK and `who` lookups do).

```
   /\_____/\        you@host
  /  o   o  \       OS          Arch Linux
 ( ==  ^  == )      Host        Framework Laptop 13
  )         (       Kernel      6.11.5-arch1-1 x86_64
 (           )      Uptime      2 hours, 14 mins
( (  )   (  ) )     Packages    1184 (pacman)
(__(__)___(__)__)   Shell       zsh
   ||       ||      Resolution  2256x1504
   ||       ||      DE          GNOME
  _||_     _||_     Theme       Adwaita
 (____)   (____)    Icons       Adwaita
                    Terminal    kitty
                    CPU         AMD Ryzen 7 7840U (16) @ 5.11 GHz
                    Memory      9.8 GiB / 30.6 GiB
                    Disk        212.4 GiB / 951.0 GiB (22%)
                    Local IP    192.168.1.42
                    Locale      en_US.UTF-8
                    Battery     87% [Discharging]
```

(The cat is purrfetch's fallback logo; see [Logos](#logos). On a supported
distribution you get that distribution's art instead.)

## Install

Requires Go 1.21 or newer. There are no third-party dependencies.

From this directory:

```sh
make                    # builds ./purrfetch
sudo make install       # installs to /usr/local/bin/purrfetch
```

Pick another prefix, or install without root:

```sh
make install PREFIX="$HOME/.local"          # ~/.local/bin/purrfetch
make install DESTDIR=/tmp/pkg PREFIX=/usr   # for packaging
```

If `~/.local/bin` is not on your `PATH`, add it once and open a new shell:

```sh
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.bashrc
```

### Arch Linux (yay / makepkg)

A `PKGBUILD` is included, so yay can build and install it straight from this
directory:

```sh
yay -Bi .
```

or with plain makepkg:

```sh
makepkg -si
```

`yay -S purrfetch` only works after the package exists on the AUR, which it
does not yet. To publish it, create an AUR package from this PKGBUILD (with a
source tarball URL for the release), generate `.SRCINFO` with
`makepkg --printsrcinfo > .SRCINFO`, and push to
`ssh://aur@aur.archlinux.org/purrfetch.git`; after that anyone can run
`yay -S purrfetch`.

### Bedrock Linux

Bedrock reports `ID=bedrock` in `/etc/os-release`, so purrfetch picks the
Bedrock logo automatically. Bedrock has no package yet: build the binary and
install it into a global path, because `/usr/local` belongs to one stratum
while `/home` is shared by all of them:

```sh
make
make install PREFIX="$HOME/.local"     # ~/.local/bin/purrfetch, visible everywhere
purrfetch                              # Bedrock logo, detected from /etc/os-release
purrfetch -l bedrock                   # force it anyway, e.g. from a script
```

`make` builds with `CGO_ENABLED=0`, so no C compiler is needed. That matters on
Bedrock, where the `gcc` in one stratum may be incomplete: with cgo enabled Go
compiles `runtime/cgo` and fails with `cannot execute 'cc1': No such file or
directory`. If you build by hand, set `CGO_ENABLED=0` yourself.

Package counts come from the package manager of the stratum that runs
purrfetch (`dpkg`, `pacman`, `apk` or `rpm`); packages installed in other
strata are not counted.

### Windows

For the full tool, run purrfetch inside WSL2 (Ubuntu or any distro). It is the
Linux binary, so every module and logo works:

```sh
wsl --install -d Ubuntu
# inside the WSL shell, download the Linux build from Releases, then:
install -Dm755 purrfetch-linux-amd64 ~/.local/bin/purrfetch
purrfetch
```

A native Windows build is also published. The setup program installs the
command for your user, so `purrfetch` works in Command Prompt and PowerShell
without administrator rights:

1. Download `purrfetch-1.6.1-windows-amd64-setup.exe` (or `-arm64`) from
   Releases and run it.
2. It copies `purrfetch.exe` to `%LOCALAPPDATA%\Programs\purrfetch`, adds that
   folder to your user `PATH`, registers purrfetch in Settings > Apps, and
   creates `%AppData%\purrfetch\config.json` with the default keys.
3. Open a **new** Command Prompt or PowerShell window, then run:

```powershell
purrfetch
```

Terminal windows that were already open keep the old `PATH`; open a new one.
For unattended setup use `purrfetch-1.6.1-windows-amd64-setup.exe /S`, and
remove purrfetch from Settings > Apps (or run `uninstall.exe` in the install
folder). The binaries are not code-signed, so SmartScreen may ask you to
confirm the download.

The installer and portable binaries are built from source with:

```sh
make windows-setup          # or ./scripts/build-windows.sh
```

Native Windows gathers OS (edition and version), host, kernel, uptime, shell,
resolution, terminal, CPU, GPUs, memory, swap, fixed drives, local IP, locale
and battery. Desktop environment, window manager, themes, icons, font, package
counts and logged-in users are Linux-only. The config lives in
`%AppData%\purrfetch\`: `config.json` sets `logo`, `color`
and `structure`, and a fastfetch-style `config.jsonc` in the same folder is
loaded instead when present. Image logos fall back to text art because Windows
Terminal has no kitty graphics protocol.

Other distributions have no packages yet: build the binary and either use
`make install`, or package it with your distro's tooling (`nfpm`, `fpm`,
`checkinstall`). The binary has no runtime dependencies.

Without `make`:

```sh
CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o purrfetch .
install -Dm755 purrfetch "$HOME/.local/bin/purrfetch"
```

Then run it:

```sh
purrfetch
```

Remove it again with `make uninstall` (add the same `PREFIX` if you used one).

## Updating

`purrfetch -update` asks GitHub for the latest release, downloads the build for
your OS and architecture, and replaces the binary in place. It does not touch
your config.

```sh
purrfetch -update                 # update to the latest release
```

It reports when you are already current, and refuses to install anything older.
On Linux and macOS it replaces the file wherever it is installed, so a binary in
`/usr/local/bin` needs `sudo purrfetch -update`; on Windows the setup folder in
`%LOCALAPPDATA%\Programs\purrfetch` is per-user and needs no elevation. Nothing
is written until the download has been unpacked and checked, and the old binary
is kept if the swap fails.

## Usage

```sh
purrfetch                        # detected distro logo + info
purrfetch -l cat                 # force the purrfetch cat
purrfetch -l small               # compact cat
purrfetch -l none                # info only, good for piping
purrfetch -l ubuntu              # force a distro logo
purrfetch -l art.txt             # your own ASCII art, any file
purrfetch --no-color             # plain text (NO_COLOR is also honoured)
purrfetch --stdout               # neofetch-style: no logo
purrfetch --json                 # machine-readable output
purrfetch --list-logos           # built-in logos
purrfetch --config fastfetch     # import ~/.config/fastfetch/config.jsonc
purrfetch --config neofetch      # import ~/.config/neofetch/config.conf
purrfetch --config ./my.jsonc    # import any config file (format detected)
purrfetch -s min                 # just the essentials
purrfetch -s "os:kernel:cpu"     # choose modules and their order
purrfetch -s "all:-gpu"          # everything except the GPU
```

## Spin

`purrfetch spin` rotates the logo around its vertical axis in place, the way
fastfetch's `spin` logo type does, while the system information stays steady.

```sh
purrfetch spin                      # 2.5 seconds, detected distro logo
purrfetch spin -l cat               # spin the cat
purrfetch spin --fps 30 --time 5    # faster and longer
purrfetch spin --time 0             # spin until Ctrl+C
purrfetch spin -s min               # fewer modules beside it
```

It takes the same `-l/--logo`, `-s/--structure`, `--config` and `--no-color`
options as the main command and reads the same config, so an imported
`config.jsonc` layout, labels and separator come along, plus `--fps` (default
20) and `--time` (default 2.5, `0` means forever). Because every frame is
drawn as characters, spin always uses text art: if the config sets `logo` to
an image file (or to `none`), it spins the detected distro logo instead. The
animation needs a real terminal; when output is piped it prints one static
frame instead. The cursor is restored on exit, including
Ctrl+C.

## Modules

`--structure` (or `-s`) takes a `:`-separated list of module names. The order
you write is the order they are displayed:

```
os  host  kernel  uptime  packages  shell  resolution  de  wm  theme  icons
font  terminal  cpu  gpu  memory  swap  disk  localip  locale  battery  users
```

Keywords: `all` (everything, the default) and `min` (os, host, kernel, uptime,
shell, cpu, memory). Prefix a name with `-` to hide it, e.g. `all:-gpu`.
Short aliases `ip`, `mem`, `ram` and `distro` also work. Unknown names are
reported on stderr.

Modules that cannot be determined on your machine are skipped rather than
printed as `unknown`.

A fastfetch-style config also enables `lm` (login manager), `wmtheme`,
`command`, `media`, `datetime` and `colors` in the layout.

## Configuration

`~/.config/purrfetch/config.jsonc` is loaded automatically when it exists and
uses fastfetch's config schema: `logo`, `modules` (including `custom`,
`break`, `title` and per-module `key`, `keyColor`, `format`, `text` and
options), and `display.separator`. A config passed with `--config` wins over
it, and command-line flags win over both.

The simpler `~/.config/purrfetch/config.json` (or
`$XDG_CONFIG_HOME/purrfetch/config.json`) is still supported for setting
`logo`, `color` and `structure`; a `config.jsonc` layout takes precedence
over it. Create it with:

```sh
mkdir -p ~/.config/purrfetch
cat > ~/.config/purrfetch/config.json <<'EOF'
{
  "logo": "auto",
  "color": true,
  "structure": "os:host:kernel:uptime:packages:shell:de:wm:theme:icons:font:terminal:cpu:gpu:memory:disk:localip:locale:battery:users"
}
EOF
```

| Key | Type | Meaning |
| --- | --- | --- |
| `logo` | string or object | `"auto"`, `"cat"`, `"small"`, `"none"`, a bundled distro name, or a path to your own ASCII art file. The object form `{"source": ..., "color": {...}, "padding": {...}}` colours and pads that art |
| `color` | bool | `false` is the same as `--no-color` |
| `structure` | string | modules and their order, same syntax as `--structure` |

Command-line flags override the file; `NO_COLOR=1` overrides colour in both.
A malformed config is reported on stderr and ignored.

Examples: a quiet, minimal fetch:

```json
{
  "logo": "cat",
  "color": false,
  "structure": "os:kernel:uptime:shell:cpu:memory"
}
```

Custom art and a short layout:

```json
{
  "logo": "/home/you/.config/purrfetch/logo.txt",
  "structure": "os:host:kernel:cpu:gpu:memory:disk"
}
```

Custom art with its own colours and a gap before the information (the
fastfetch object form, which also works in a `config.jsonc`):

```json
{
  "logo": {
    "source": "C:/Users/you/AppData/Roaming/purrfetch/art.txt",
    "color": {
      "1": "magenta",
      "2": "blue",
      "3": "cyan",
      "9": "reset_"
    },
    "padding": {
      "right": 2
    }
  }
}
```

`color` maps the `$1` … `$9` placeholders fastfetch uses in logo art to
colours (names, `bright_` variants, `0`–`255`, or `#rrggbb`); `"9"` (or
`"reset"`) clears the colour. Art without placeholders gets one colour per
line instead: line 1 uses `"1"`, line 2 `"2"`, and so on, and lines with no
entry keep the default gradient. `padding` accepts `top`, `right`, `bottom`
and `left` in character cells. Both keys are honoured when a fastfetch config
is imported too.

## Importing fastfetch and neofetch configs

`--config` reads another fetch tool's config and maps it onto purrfetch:

```sh
purrfetch --config fastfetch      # ~/.config/fastfetch/config.jsonc
purrfetch --config neofetch       # ~/.config/neofetch/config.conf
purrfetch --config ./my.jsonc     # any path; the format is detected
```

What is honored:

- **fastfetch** (JSONC: comments and trailing commas are fine):
  - module selection and order from `"modules"`, as strings or objects;
  - per-module `"key"` labels (including glyphs such as `│ ├`) and
    `"keyColor"` colours;
  - `"custom"` modules (their `format` text, e.g. section headers);
  - `"break"` modules (blank line) and `"title"` with `{user-name}` /
    `{host-name}` placeholders;
  - `"display": {"separator": "..."}`.
  - Image logos (`png`, `jpeg`, `gif`) are drawn with the kitty graphics
    protocol where supported, otherwise as ANSI half-block art, using the
    configured `width` (34 in the example config); unsupported image formats
    fall back to the built-in logo with a warning.
- **neofetch** (shell config): `ascii_distro` / `ascii_logo`, plus the order
  and labels of the `info "..." <function>` lines inside `print_info`.

Value `format` strings use fastfetch's numbered placeholders: `{1}` … `{n}`
for disk (used, total, percentage, …, filesystem), media (combined, title,
artist, album) and datetime (fastfetch's numbered year/month/day/hour fields),
with named placeholders such as `{user-name}` in `title` and `{result}` in
`command`. Unresolved placeholders are left as-is. Options honoured include
`hostname`, `showIpv4`, `paddingLeft` and `symbol`.

Still ignored: colours defined inside values, logo types other than
auto/small/none/file, and module options not listed above. When a fastfetch layout is imported, the built-in
colour-palette row is omitted so the layout stays intact.

## Logos

`-l auto` is the default. purrfetch reads `/etc/os-release` and picks the
matching logo by `ID`, then by `ID_LIKE` (so a derivative such as Garuda shows
the Arch logo), then falls back to the cat.

Bundled distro art: almalinux, alpine, amazon, arch, artix, bedrock, cachyos,
centos, debian, deepin, elementary, endeavouros, fedora, gentoo, kali,
linuxmint, macos, manjaro, mx, nixos, opensuse, pop, raspbian, rocky, slackware,
ubuntu, void, windows, zorin. Aliases cover derivatives such as arcolinux and
archcraft (`arch`), lmde (`linuxmint`), kubuntu (`ubuntu`), devuan
(`debian`), funtoo (`gentoo`) and opensuse-tumbleweed (`opensuse`).

Each bundled distro logo is painted in that distribution's own colours: a flat
brand colour for marks such as Arch (blue) and Debian (red), and a vertical
blend for two-colour ones such as Ubuntu (orange to aubergine). The cat, the
small cat and custom art keep purrfetch's orange-to-pink gradient.

Any other distribution simply gets the cat; `-l <file>` uses your own art. In
a config, `"logo": {"source": "art.txt", "color": {"1": "magenta"},
"padding": {"right": 2}}` colours and pads that art (see
[Configuration](#configuration)).

Image files also work as logos. In kitty and ghostty the original image is
sent through the kitty graphics protocol, so it appears at full resolution
beside the text. Other terminals (including VS Code's integrated terminal,
which has no inline-image support) get half-block ANSI art with transparency
preserved, and `--no-color` renders that as a monochrome brightness ramp.
`logo.width` in the fastfetch config controls the image width; without one it
defaults to 32 columns. Set `PURRFETCH_LOGO_PROTOCOL=halfblock` to force the
text-art fallback.

## What it reports

On Linux: distribution, hardware model or hostname, kernel, uptime, package
count (dpkg/pacman/apk/rpm), shell, screen resolution, desktop environment,
window manager and its theme, GTK theme, icons and font, terminal, CPU and
clock speed, GPUs (via `lspci` when available), memory, swap, root filesystem
usage with device, local IP address (IPv4 or IPv6), locale, battery, logged-in
users, login manager, MPRIS media (via `playerctl`), custom commands, and
date/time with fastfetch-style formats.

On native Windows it reports OS (edition and version), hardware model, kernel
build, uptime, shell, screen resolution, terminal, CPU, GPUs, memory, swap,
fixed drives, local IP address, locale and battery, with the matching logo.
Desktop environment, window manager, themes, icons, font, package counts and
logged-in users need Linux; WSL2 gives you the full set.

On macOS it still builds and prints a reduced set of information (OS, kernel,
shell, terminal, architecture) with the matching logo.

## Credits

purrfetch is inspired by [neofetch](https://github.com/dylanaraps/neofetch)
and [fastfetch](https://github.com/fastfetch-cli/fastfetch), and borrows the
best ideas of each: neofetch's compact fetch layout and fastfetch's module
control, JSON output and spinning logo.

The distribution ASCII art comes from fastfetch and is used under its MIT
license; see [NOTICE](NOTICE). purrfetch can also import existing fastfetch
and neofetch configs, so an existing setup keeps working. purrfetch is not
affiliated with either project.
