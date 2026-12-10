# Join our community.
**https://discord.com/invite/zBC986rcTj**

# purrfetch

A fast system information tool that brings neofetch's look and fastfetch's
controls together: your distribution's ASCII logo on the left, your machine's
specs on the right, a colour palette, a `spin` animation, selectable modules,
JSON output, and a fastfetch-compatible `config.jsonc` (plus neofetch config
import).

`purrfetch` is a single self-contained binary. On Linux it reads information
straight from `/proc`, `/sys` and the environment instead of forking helper
programs, so it has no runtime dependencies and no per-field process spawning
(only the optional GTK, `who` and `nvidia-smi` lookups do). On macOS it uses
`sysctl` plus one `system_profiler` call for displays, and on Windows the
registry and Win32 APIs.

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
sudo make install-man           # purrfetch(1) and purrfetch-spin(1)
sudo make install-completions   # bash, zsh and fish completions
```

`make install` also creates a `purr` symlink next to the binary, so `purr` and
`purrfetch` are the same command. The Arch package does the same, and the
Windows installer adds `purr.exe` beside `purrfetch.exe`.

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
install -Dm755 purrfetch-1.10.0-linux-amd64/purrfetch ~/.local/bin/purrfetch
ln -sf purrfetch ~/.local/bin/purr
purrfetch
```

A native Windows build is also published. The setup program installs the
command for your user, so `purrfetch` and its `purr` alias work in Command
Prompt and PowerShell without administrator rights:

1. Download `purrfetch-1.10.2-windows-amd64-setup.exe` (or `-arm64`) from
   Releases and run it.
2. It copies `purrfetch.exe` to `%LOCALAPPDATA%\Programs\purrfetch`, adds that
   folder to your user `PATH`, writes `purr.exe` beside it, registers purrfetch
   in Settings > Apps, and creates `%AppData%\purrfetch\config.json` with the
   default keys.
3. Open a **new** Command Prompt or PowerShell window, then run:

```powershell
purrfetch
```

Terminal windows that were already open keep the old `PATH`; open a new one.
For unattended setup use `purrfetch-1.10.2-windows-amd64-setup.exe /S`, and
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
ln -sf purrfetch "$HOME/.local/bin/purr"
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
is kept if the swap fails. If `purr` is missing beside the binary, purrfetch
creates the symlink on start and after `-update`, so an existing install gains
the short name without reinstalling.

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
purrfetch -v                     # version (also --version)
purrfetch --config fastfetch     # import ~/.config/fastfetch/config.jsonc
purrfetch --config neofetch      # import ~/.config/neofetch/config.conf
purrfetch --config ./my.jsonc    # import any config file (format detected)
purrfetch -s min                 # just the essentials
purrfetch -s "os:kernel:cpu"     # choose modules and their order
purrfetch -s "all:-gpu"          # everything except the GPU
purrfetch --separator " │ "      # custom gap between keys and values
purrfetch --key-color cyan       # one colour for every key
purrfetch --logo-width 40        # wider image logos
purrfetch --palette=false        # hide the colour palette rows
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

## Animations

A short intro animation can play before the finished fetch settles on screen.
Set `animation` in `config.json`, or pass `--animation`:

```sh
purrfetch --animation colorwave     # hue-cycle the logo gradient
purrfetch --animation decode        # scramble the fetch into place
purrfetch --animation typewriter    # type the fetch out
purrfetch --animation gif --animation-file ~/Pictures/cat.gif
```

| Value | What it does |
| --- | --- |
| `colorwave` | The logo's colour gradient cycles through the spectrum |
| `gif` | Plays an animated GIF as half-block terminal art beside the information |
| `decode` | Random glyphs resolve into the real text, top to bottom |
| `typewriter` | Prints the fetch one character at a time |

The short form is a string; the object form adds settings:

```json
{
  "animation": {
    "type": "gif",
    "path": "~/Pictures/cat.gif",
    "fps": 12,
    "time": 4
  }
}
```

The key is read from `config.json` and from the fastfetch-style `config.jsonc`,
where it can sit at the top level or inside the `logo` object. Numeric settings
accept strings too, so `"fps": "120"` works.

`path` is required for `gif`, `fps` is capped at 120, and `time` is the number
of seconds to play; `0` keeps the colour wave or a GIF looping until Ctrl+C.
Each animation ends on the normal static fetch.

Text logos, bundled distro art and custom ASCII art animate together with the
information. An image logo is never redrawn at a lower quality: `decode` and
`typewriter` animate the information beside it.

The `gif` animation plays the GIF itself in the logo slot. In kitty and ghostty
it is sent through the graphics protocol as a real animated image at full
resolution, and purrfetch returns immediately, so the GIF keeps moving while
you keep typing. Other terminals get half-block frames. `colorwave` is a
text-logo effect: with a GIF or image logo it shows the detected
distribution's ASCII art instead. Animations need a terminal: piped or
redirected output prints the plain fetch, and `Ctrl+C` restores the cursor.
`--no-color` disables the colour wave; a GIF still plays as a monochrome
brightness ramp.

## Modules

`--structure` (or `-s`) takes a `:`-separated list of module names. The order
you write is the order they are displayed:

```
os  host  board  bios  kernel  uptime  processes  loadavg  packages  shell
resolution  de  wm  theme  icons  font  terminal  cpu  cputemp  gpu  sound
memory  swap  disk  localip  locale  battery  users
```

Keywords: `all` (everything, the default) and `min` (os, host, kernel, uptime,
shell, cpu, memory). Prefix a name with `-` to hide it, e.g. `all:-gpu`.
Short aliases `ip`, `mem`, `ram`, `distro`, `mainboard`, `motherboard`,
`load`, `loadaverage`, `temp`, `temperature`, `sensors` and `audio` also work.
Unknown names are reported on stderr.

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
`logo`, `color`, `structure`, `separator`, `keyColor`, `logoWidth`, `palette`
and `animation`; a `config.jsonc` layout takes precedence over it.
 Create it with:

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
| `separator` | string | text between keys and values, two spaces by default |
| `keyColor` | string | colour for the keys: a name, `0`–`255`, or `#rrggbb` |
| `logoWidth` | number | image logo width in columns, 32 by default |
| `palette` | bool | `false` hides the colour palette rows |
| `animation` | string or object | `"colorwave"`, `"decode"`, `"typewriter"`, or a `gif` object with `path`, `fps` and `time` (see [Animations](#animations)) |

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

Image files also work as logos, through one of three protocols:

- **kitty** — in kitty and ghostty the original image is sent through the
  kitty graphics protocol, so it appears at full resolution beside the text.
- **iTerm2** — iTerm2, WezTerm, mintty and Tabby get the iTerm2 inline-image
  escape sequence, also at full resolution.
- **halfblock** — everything else (including VS Code's integrated terminal,
  which has no inline-image support) gets half-block ANSI art with
  transparency preserved; `--no-color` renders that as a monochrome
  brightness ramp.

`--logo-width`, `logoWidth` in `config.json`, or `logo.width` in a fastfetch
config set the image width in columns; without one it defaults to 32. Set
`PURRFETCH_LOGO_PROTOCOL` to `kitty`, `iterm` or `halfblock` to force a
protocol.

## What it reports

On Linux: distribution, hardware model or hostname, motherboard, BIOS version
and date, kernel, uptime, process count, load average, package count
(dpkg/pacman/apk/rpm/flatpak), shell, screen resolution, desktop environment,
window manager and its theme, GTK theme, icons and font, terminal, CPU model
and clock speed, CPU temperature (`hwmon` or thermal zones), GPUs, sound card,
memory, swap, filesystem usage with device, local IP address (IPv4 or IPv6),
locale, battery, logged-in users, login manager, MPRIS media (via
`playerctl`), custom commands, and date/time with fastfetch-style formats.

GPU detection prefers `nvidia-smi` (name, VRAM and a `[Discrete]` marker),
then `/sys/class/drm` for driver and vendor information matched against
`lspci` names, so machines without `lspci` still report something and
i915/xe adapters are marked `[Integrated]`.

On native Windows it reports OS (edition and version), hardware model,
motherboard, BIOS version and date, kernel build, uptime, process count,
installed program count from the registry, shell, screen resolution, app
theme, terminal, CPU, GPUs (with VRAM), memory, swap, fixed drives, local IP
address, locale and battery, with the matching logo. Desktop environment,
window manager, icons, font, logged-in users and the sound card need Linux;
WSL2 gives you the full set.

On macOS it reports OS version, hardware model, kernel, uptime, Homebrew
package count, shell, interface theme, terminal, the chip name (for example
`Apple M5`, or the Intel CPU model), display resolution, GPUs, memory, swap,
root filesystem usage, local IP address, locale and battery, with the
Apple-style logo. The chip, model, resolution and GPU information come from a
single `system_profiler` call, and the CPU falls back to `sysctl
machdep.cpu.brand_string` and then `hw.model`, so Apple silicon is named
rather than reported as `arm64`.

## Shell completions

Bash, zsh and fish completions live in `completions/`. Install them with
`make install-completions`, or copy them by hand:

```sh
cp completions/purrfetch.bash ~/.local/share/bash-completion/completions/purrfetch
cp completions/_purrfetch     ~/.local/share/zsh/site-functions/_purrfetch
cp completions/purrfetch.fish ~/.config/fish/completions/purrfetch.fish
```

They complete the flags, the bundled logo names, the module names, and the
`spin` subcommand with its own options.

## Man pages

`man/purrfetch.1` and `man/purrfetch-spin.1` document the commands. Install
them with `make install-man`, then run `man purrfetch`. To read them without
installing:

```sh
man ./man/purrfetch.1
```

## Benchmarks

`make bench` runs the Go micro-benchmarks and then compares wall-clock runs
with `hyperfine` when it is installed:

```sh
make bench
# or directly
go test -run '^$' -bench . -benchmem .
```

The micro-benchmarks cover the hot paths that run on every invocation:

| Benchmark | ns/op | B/op | allocs/op |
| --- | ---: | ---: | ---: |
| `ExpandFormatPlain` | 128.0 | 32 | 1 |
| `ExpandFormatColor` | 1277 | 152 | 6 |
| `InfoLines` | 5475 | 2225 | 61 |
| `ApplyStructure` | 2970 | 1040 | 40 |
| `LogoColorAt` | 7.76 | 0 | 0 |
| `StripANSI` | 693.0 | 48 | 3 |

Measured with Go 1.27.4 on Windows 11, Intel Core i5-11400F. Wall-clock runs
from Git Bash averaged 112 ms for `purrfetch --stdout` and 58 ms for
`purrfetch --version`, so most of the time is process creation and module
collection rather than rendering; run `scripts/bench.sh` on your machine for
comparable numbers against fastfetch and neofetch.

## Credits

purrfetch is inspired by [neofetch](https://github.com/dylanaraps/neofetch)
and [fastfetch](https://github.com/fastfetch-cli/fastfetch), and borrows the
best ideas of each: neofetch's compact fetch layout and fastfetch's module
control, JSON output and spinning logo.

The distribution ASCII art comes from fastfetch and is used under its MIT
license; see [NOTICE](NOTICE). purrfetch can also import existing fastfetch
and neofetch configs, so an existing setup keeps working. purrfetch is not
affiliated with either project.
