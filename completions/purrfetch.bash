_purrfetch() {
	local cur prev
	COMPREPLY=()
	cur="${COMP_WORDS[COMP_CWORD]}"
	prev="${COMP_WORDS[COMP_CWORD - 1]}"

	local logos="auto cat small none almalinux alpine amazon arch artix bedrock cachyos centos debian deepin elementary endeavouros fedora gentoo kali linuxmint macos manjaro mx nixos opensuse pop raspbian rocky slackware ubuntu void windows zorin"
	local animations="colorwave gif decode typewriter"
	local modules="os host board bios kernel uptime processes loadavg packages shell resolution de wm theme icons font terminal cpu cputemp gpu sound memory swap disk localip locale battery users all min"

	if [ "$COMP_CWORD" -eq 1 ]; then
		COMPREPLY=($(compgen -W "spin" -- "$cur"))
		return 0
	fi

	case "$prev" in
	-l | --logo)
		COMPREPLY=($(compgen -W "$logos" -- "$cur"))
		compopt -o default 2>/dev/null
		return 0
		;;
	-s | --structure)
		COMPREPLY=($(compgen -W "$modules" -- "$cur"))
		return 0
		;;
	--animation)
		COMPREPLY=($(compgen -W "$animations" -- "$cur"))
		return 0
		;;
	--animation-file)
		compopt -o default 2>/dev/null
		return 0
		;;
	--config)
		COMPREPLY=($(compgen -W "fastfetch neofetch" -- "$cur"))
		compopt -o default 2>/dev/null
		return 0
		;;
	--key-color)
		COMPREPLY=($(compgen -W "black red green yellow blue magenta cyan white bright_black bright_red bright_green bright_yellow bright_blue bright_magenta bright_cyan bright_white" -- "$cur"))
		return 0
		;;
	--separator | --logo-width | --fps | --time)
		return 0
		;;
	esac

	if [ "${COMP_WORDS[1]}" = "spin" ]; then
		COMPREPLY=($(compgen -W "-l --logo -s --structure --config --no-color --fps --time -h --help" -- "$cur"))
		return 0
	fi

	COMPREPLY=($(compgen -W "-l --logo -s --structure --config --separator --key-color --logo-width --animation --animation-file --palette --no-color --stdout --json --list-logos -v --version -update -h --help" -- "$cur"))
	return 0
}

complete -F _purrfetch purrfetch purr
