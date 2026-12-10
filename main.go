package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

const version = "1.10.2"

type config struct {
	logo          string
	structure     string
	importConfig  string
	separator     string
	keyColor      string
	logoWidth     int
	logoStyle     logoStyle
	animation     string
	animationFile string
	noColor       bool
	palette       bool
	stdout        bool
	asJSON        bool
	listLogos     bool
	showVer       bool
	update        bool
}

func main() {
	ensureAlias()

	if len(os.Args) > 1 && strings.EqualFold(os.Args[1], "spin") {
		runSpin(os.Args[2:])
		return
	}

	defaults := loadSettings()

	var cfg config
	fs := flag.NewFlagSet("purrfetch", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&cfg.logo, "logo", defaults.Logo, "logo to show: auto, cat, small, a distro name, none, or a file path")
	fs.StringVar(&cfg.logo, "l", defaults.Logo, "shorthand for --logo")
	fs.StringVar(&cfg.structure, "structure", defaults.Structure, "modules to show, in order, e.g. \"os:kernel:cpu\" or \"all:-gpu\"")
	fs.StringVar(&cfg.structure, "s", defaults.Structure, "shorthand for --structure")
	fs.StringVar(&cfg.importConfig, "config", "", "import a config: fastfetch, neofetch, or a path to a config file")
	fs.StringVar(&cfg.separator, "separator", defaults.Separator, "text between keys and values")
	fs.StringVar(&cfg.keyColor, "key-color", defaults.KeyColor, "colour for keys: a name, 0-255, or #rrggbb")
	fs.IntVar(&cfg.logoWidth, "logo-width", defaults.LogoWidth, "image logo width in columns")
	fs.StringVar(&cfg.animation, "animation", defaults.Animation.kind, "intro animation: colorwave, gif, decode or typewriter")
	fs.StringVar(&cfg.animationFile, "animation-file", defaults.Animation.path, "path to the .gif used by --animation gif")
	fs.BoolVar(&cfg.palette, "palette", defaults.Palette, "show the colour palette rows")
	fs.BoolVar(&cfg.noColor, "no-color", !defaults.Color, "disable colors")
	fs.BoolVar(&cfg.stdout, "stdout", false, "print information without a logo")
	fs.BoolVar(&cfg.asJSON, "json", false, "print the gathered information as JSON")
	fs.BoolVar(&cfg.listLogos, "list-logos", false, "list the built-in logos and exit")
	fs.BoolVar(&cfg.showVer, "version", false, "print the version and exit")
	fs.BoolVar(&cfg.showVer, "v", false, "shorthand for --version")
	fs.BoolVar(&cfg.showVer, "V", false, "shorthand for --version")
	fs.BoolVar(&cfg.update, "update", false, "download and install the latest release")
	if err := fs.Parse(os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			usage(fs)
			return
		}
		fmt.Fprintf(os.Stderr, "purrfetch: %s\n", flagError(err))
		os.Exit(2)
	}

	explicit := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) { explicit[f.Name] = true })

	imported, explicitImport := loadImport(cfg.importConfig)
	if imported.LogoIgnored && explicitImport {
		fmt.Fprintln(os.Stderr, "purrfetch: unsupported logo image; using an ASCII logo instead")
	}
	if imported.Logo != "" && !explicit["logo"] && !explicit["l"] {
		cfg.logo = imported.Logo
	}
	if imported.LogoWidth > 0 && !explicit["logo"] && !explicit["l"] && !explicit["logo-width"] {
		cfg.logoWidth = imported.LogoWidth
	}
	if imported.Structure != "" && !explicit["structure"] && !explicit["s"] {
		cfg.structure = imported.Structure
	}
	cfg.logoStyle = defaults.LogoStyle
	if !imported.LogoStyle.empty() {
		cfg.logoStyle = imported.LogoStyle
	}

	if _, ok := os.LookupEnv("NO_COLOR"); ok {
		cfg.noColor = true
	}
	if !consoleANSI {
		cfg.noColor = true
	}
	if cfg.stdout {
		cfg.logo = "none"
	}

	switch {
	case cfg.update:
		runUpdate()
		return
	case cfg.showVer:
		fmt.Printf("purrfetch %s\n", version)
		return
	case cfg.listLogos:
		for _, name := range logoNames() {
			fmt.Println(name)
		}
		return
	}

	separator := cfg.separator
	if separator == "" {
		separator = imported.Separator
	}
	if separator == "" {
		separator = "  "
	}

	in, layoutUsed := buildInfo(imported, cfg.structure, explicit["structure"] || explicit["s"])
	in.KeyColor = cfg.keyColor
	palette := cfg.palette && !layoutUsed

	if cfg.asJSON {
		out, err := json.MarshalIndent(in, "", "  ")
		if err != nil {
			fatal(err)
		}
		fmt.Println(string(out))
		return
	}

	useColor := !cfg.noColor

	animation := defaults.Animation
	if imported.Animation.kind != "" {
		animation = imported.Animation
	}
	if explicit["animation"] {
		kind, ok := parseAnimationKind(cfg.animation)
		if !ok {
			fmt.Fprintf(os.Stderr, "purrfetch: unknown animation %q (use colorwave, gif, decode or typewriter)\n", cfg.animation)
			animation = animationSpec{}
		} else {
			animation.kind = kind
		}
	}
	if explicit["animation-file"] {
		animation.path = expandHome(strings.TrimSpace(cfg.animationFile))
		if animation.kind == "" {
			animation.kind = animationGIF
		}
	}
	if animation.kind == animationGIF && animation.path == "" {
		fmt.Fprintln(os.Stderr, "purrfetch: the gif animation needs a file; set it with --animation-file or \"path\" in the config")
		animation = animationSpec{}
	}

	playAnimation := animation.kind != "" && !cfg.stdout && isTerminal(os.Stdout) && (animation.kind != animationColorWave || useColor)
	imageLogo := cfg.logo != "" && isImagePath(cfg.logo) && supportedImage(cfg.logo)

	if animation.kind == animationGIF && playAnimation && imageProtocolFor() == protocolKitty {
		if err := renderKittyAnimated(in, animation.path, cfg.logoWidth, useColor, separator, palette, animation); err == nil {
			return
		} else {
			fmt.Fprintf(os.Stderr, "purrfetch: %v\n", err)
		}
	}

	if imageLogo && playAnimation && animation.kind == animationColorWave {
		if art, err := loadLogo("auto", cfg.logoWidth, useColor); err == nil {
			art = styleLogo(art, cfg.logoStyle, useColor)
			if _, err := runAnimation(animation, in, art, logoColors("auto"), useColor, separator, palette, cfg.logoWidth); err == nil {
				return
			}
		}
	}

	if imageLogo && isTerminal(os.Stdout) {
		if playAnimation && (animation.kind == animationDecode || animation.kind == animationTypewriter) {
			animateImageLogo(animation, in, cfg, useColor, separator, palette)
			return
		}
		if playAnimation && animation.kind == animationGIF {
			if _, err := runAnimation(animation, in, nil, nil, useColor, separator, palette, cfg.logoWidth); err == nil {
				return
			} else {
				fmt.Fprintf(os.Stderr, "purrfetch: %v\n", err)
			}
		}
		playAnimation = false
		if protocol := imageProtocolFor(); protocol != protocolHalfblock {
			if err := renderImage(in, cfg.logo, cfg.logoWidth, useColor, separator, palette, protocol); err != nil {
				fatal(err)
			}
			return
		}
	}

	logo, err := loadLogo(cfg.logo, cfg.logoWidth, useColor)
	if err != nil {
		fatal(err)
	}
	logo = styleLogo(logo, cfg.logoStyle, useColor)

	if playAnimation {
		if _, err := runAnimation(animation, in, logo, logoColors(cfg.logo), useColor, separator, palette, cfg.logoWidth); err == nil {
			return
		} else {
			fmt.Fprintf(os.Stderr, "purrfetch: %v\n", err)
		}
	}

	render(in, logo, logoColors(cfg.logo), useColor, separator, palette)
}

func animateImageLogo(animation animationSpec, in info, cfg config, useColor bool, separator string, palette bool) {
	protocol := imageProtocolFor()
	if protocol == protocolHalfblock {
		art, err := loadLogo(cfg.logo, cfg.logoWidth, useColor)
		if err != nil {
			fmt.Fprintf(os.Stderr, "purrfetch: %v\n", err)
			return
		}

		width := 0
		for _, line := range art {
			if n := visibleWidth(line); n > width {
				width = n
			}
		}
		animateInfo(animation, in, useColor, separator, palette, &logoFrameWriter{logo: art, width: width})
		printFooter(in, useColor)
		return
	}

	if err := renderImageOnly(cfg.logo, cfg.logoWidth, protocol); err != nil {
		fatal(err)
	}

	width := cfg.logoWidth
	if width <= 0 {
		width = 32
	}
	animateInfo(animation, in, useColor, separator, palette, &textFrameWriter{col: width + 3})
	printFooter(in, useColor)
}

func loadImport(spec string) (importedConfig, bool) {
	explicit := spec != ""
	if !explicit {
		spec = defaultUserConfig()
	}
	if spec == "" {
		return importedConfig{}, false
	}

	imported, err := importConfig(spec)
	if err != nil {
		fatal(err)
	}
	return imported, explicit
}

func buildInfo(imported importedConfig, structure string, explicitStructure bool) (info, bool) {
	layoutUsed := len(imported.Layout) > 0 && !explicitStructure
	opts := collectOptions{}
	if layoutUsed {
		opts = collectOptionsFromLayout(imported.Layout)
	}

	in := gather(opts)
	if layoutUsed {
		applyLayout(&in, imported.Layout)
		in.Compact = true
		return in, true
	}

	in.Fields = applyStructure(in.Fields, structure)
	if len(imported.Labels) > 0 || len(imported.Colors) > 0 {
		in.Fields = applyLabels(in.Fields, imported.Labels, imported.Colors)
	}
	return in, false
}

func flagError(err error) string {
	msg := err.Error()
	if name, ok := strings.CutPrefix(msg, "flag provided but not defined: "); ok {
		return fmt.Sprintf("unknown option %q; run purrfetch -h for the options", name)
	}
	if name, ok := strings.CutPrefix(msg, "flag needs an argument: "); ok {
		return fmt.Sprintf("option %s needs a value", name)
	}
	return msg
}

func usage(fs *flag.FlagSet) {
	fmt.Fprintf(os.Stderr, `purrfetch %s - a fast system information tool

Usage:
  purrfetch [options]
  purr [options]           same command, shorter name
  purrfetch spin [options]
  purr spin [options]

Commands:
  spin   rotate the logo in place, like fastfetch's spin logo type
  -update  download and install the latest release from GitHub

Options:
`, version)
	fs.SetOutput(os.Stderr)
	fs.PrintDefaults()
	fs.SetOutput(io.Discard)
	fmt.Fprintf(os.Stderr, `
Modules for --structure:
  os host board bios kernel uptime processes loadavg packages shell resolution
  de wm theme icons font terminal cpu cputemp gpu sound memory swap disk
  localip locale battery users
  "all" and "min" are keywords; prefix a name with "-" to hide it.

Config:
  ~/.config/purrfetch/config.json (Linux, macOS) or
  %%AppData%%\purrfetch\config.json (Windows) may set "logo", "color",
  "structure", "separator", "keyColor", "logoWidth", "palette" and
  "animation". "logo" is a name or art file, or an object such as
  {"source": "art.txt", "color": {"1": "magenta"}, "padding": {"right": 2}}.
  "animation" is "colorwave", "decode", "typewriter", or
  {"type": "gif", "path": "~/cat.gif", "fps": 12, "time": 4}.

Examples:
  purrfetch                      detected distro logo + your system info
  purrfetch spin                 spin the detected distro logo
  purrfetch --config fastfetch   import ~/.config/fastfetch/config.jsonc
  purrfetch --config neofetch    import ~/.config/neofetch/config.conf
  purrfetch --config ./ff.jsonc  import any fastfetch or neofetch config
  purrfetch -l cat               force the cat
  purrfetch -s min               just the essentials
  purrfetch -s "all:-gpu"        everything except the GPU
  purrfetch --animation decode   scramble the fetch into place
  purrfetch --animation gif --animation-file cat.gif
  purrfetch --stdout             no logo, neofetch-style
  purrfetch --json               machine-readable output
  purrfetch -update              install the latest release
`)
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "purrfetch: %v\n", err)
	os.Exit(1)
}
