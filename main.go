package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
)

const version = "1.6.2"

type config struct {
	logo         string
	structure    string
	importConfig string
	logoWidth    int
	noColor      bool
	stdout       bool
	asJSON       bool
	listLogos    bool
	showVer      bool
}

func main() {
	if len(os.Args) > 1 && strings.EqualFold(os.Args[1], "spin") {
		runSpin(os.Args[2:])
		return
	}

	defaults := loadSettings()

	var cfg config
	flag.StringVar(&cfg.logo, "logo", defaults.Logo, "logo to show: auto, cat, small, a distro name, none, or a file path")
	flag.StringVar(&cfg.logo, "l", defaults.Logo, "shorthand for --logo")
	flag.StringVar(&cfg.structure, "structure", defaults.Structure, "modules to show, in order, e.g. \"os:kernel:cpu\" or \"all:-gpu\"")
	flag.StringVar(&cfg.structure, "s", defaults.Structure, "shorthand for --structure")
	flag.StringVar(&cfg.importConfig, "config", "", "import a config: fastfetch, neofetch, or a path to a config file")
	flag.BoolVar(&cfg.noColor, "no-color", !defaults.Color, "disable colors")
	flag.BoolVar(&cfg.stdout, "stdout", false, "print information without a logo")
	flag.BoolVar(&cfg.asJSON, "json", false, "print the gathered information as JSON")
	flag.BoolVar(&cfg.listLogos, "list-logos", false, "list the built-in logos and exit")
	flag.BoolVar(&cfg.showVer, "version", false, "print the version and exit")
	flag.Usage = usage
	flag.Parse()

	explicit := make(map[string]bool)
	flag.Visit(func(f *flag.Flag) { explicit[f.Name] = true })

	explicitImport := cfg.importConfig != ""
	importSpec := cfg.importConfig
	if importSpec == "" {
		importSpec = defaultUserConfig()
	}

	var imported importedConfig
	if importSpec != "" {
		imp, err := importConfig(importSpec)
		if err != nil {
			fatal(err)
		}
		imported = imp

		if imported.LogoIgnored && explicitImport {
			fmt.Fprintln(os.Stderr, "purrfetch: unsupported logo image; using an ASCII logo instead")
		}
		if imported.Logo != "" && !explicit["logo"] && !explicit["l"] {
			cfg.logo = imported.Logo
		}
		if imported.LogoWidth > 0 && !explicit["logo"] && !explicit["l"] {
			cfg.logoWidth = imported.LogoWidth
		}
		if imported.Structure != "" && !explicit["structure"] && !explicit["s"] {
			cfg.structure = imported.Structure
		}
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
	case cfg.showVer:
		fmt.Printf("purrfetch %s\n", version)
		return
	case cfg.listLogos:
		for _, name := range logoNames() {
			fmt.Println(name)
		}
		return
	}

	separator := "  "
	if imported.Separator != "" {
		separator = imported.Separator
	}
	palette := true

	layoutUsed := len(imported.Layout) > 0 && !explicit["structure"] && !explicit["s"]
	opts := collectOptions{}
	if layoutUsed {
		opts = collectOptionsFromLayout(imported.Layout)
	}

	in := gather(opts)
	if layoutUsed {
		applyLayout(&in, imported.Layout)
		in.Compact = true
		palette = false
	} else {
		in.Fields = applyStructure(in.Fields, cfg.structure)
		if len(imported.Labels) > 0 || len(imported.Colors) > 0 {
			in.Fields = applyLabels(in.Fields, imported.Labels, imported.Colors)
		}
	}

	if cfg.asJSON {
		out, err := json.MarshalIndent(in, "", "  ")
		if err != nil {
			fatal(err)
		}
		fmt.Println(string(out))
		return
	}

	if cfg.logo != "" && isImagePath(cfg.logo) && supportedImage(cfg.logo) && kittyCapable() && isTerminal(os.Stdout) {
		if err := renderKitty(in, cfg.logo, cfg.logoWidth, !cfg.noColor, separator, palette); err != nil {
			fatal(err)
		}
		return
	}

	logo, err := loadLogo(cfg.logo, cfg.logoWidth, !cfg.noColor)
	if err != nil {
		fatal(err)
	}
	render(in, logo, !cfg.noColor, separator, palette)
}

func usage() {
	fmt.Fprintf(os.Stderr, `purrfetch %s - a fast system information tool

Usage:
  purrfetch [options]
  purrfetch spin [options]

Commands:
  spin   rotate the logo in place, like fastfetch's spin logo type

Options:
`, version)
	flag.PrintDefaults()
	fmt.Fprintf(os.Stderr, `
Modules for --structure:
  os host kernel uptime packages shell resolution de wm theme icons font
  terminal cpu gpu memory swap disk localip locale battery users
  "all" and "min" are keywords; prefix a name with "-" to hide it.

Config:
  ~/.config/purrfetch/config.json (Linux, macOS) or
  %%AppData%%\purrfetch\config.json (Windows) may set "logo", "color"
  and "structure".

Examples:
  purrfetch                      detected distro logo + your system info
  purrfetch spin                 spin the detected distro logo
  purrfetch --config fastfetch   import ~/.config/fastfetch/config.jsonc
  purrfetch --config neofetch    import ~/.config/neofetch/config.conf
  purrfetch --config ./ff.jsonc  import any fastfetch or neofetch config
  purrfetch -l cat               force the cat
  purrfetch -s min               just the essentials
  purrfetch -s "all:-gpu"        everything except the GPU
  purrfetch --stdout             no logo, neofetch-style
  purrfetch --json               machine-readable output
`)
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "purrfetch: %v\n", err)
	os.Exit(1)
}
