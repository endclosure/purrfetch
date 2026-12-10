set -l logos auto cat small none almalinux alpine amazon arch artix bedrock cachyos centos debian deepin elementary endeavouros fedora gentoo kali linuxmint macos manjaro mx nixos opensuse pop raspbian rocky slackware ubuntu void windows zorin
set -l animations colorwave gif decode typewriter
set -l modules os host board bios kernel uptime processes loadavg packages shell resolution de wm theme icons font terminal cpu cputemp gpu sound memory swap disk localip locale battery users all min

for cmd in purrfetch purr
    complete -c $cmd -f

    complete -c $cmd -n '__fish_use_subcommand' -a spin -d 'rotate the logo in place'

    complete -c $cmd -n '__fish_seen_subcommand_from spin' -s l -l logo -x -a "$logos" -d 'logo to spin'
    complete -c $cmd -n '__fish_seen_subcommand_from spin' -s s -l structure -x -a "$modules" -d 'modules to show'
    complete -c $cmd -n '__fish_seen_subcommand_from spin' -l config -x -a 'fastfetch neofetch' -d 'import a config'
    complete -c $cmd -n '__fish_seen_subcommand_from spin' -l no-color -d 'disable colors'
    complete -c $cmd -n '__fish_seen_subcommand_from spin' -l fps -x -d 'frames per second'
    complete -c $cmd -n '__fish_seen_subcommand_from spin' -l time -x -d 'seconds to spin'

    complete -c $cmd -n 'not __fish_seen_subcommand_from spin' -s l -l logo -x -a "$logos" -d 'logo to show'
    complete -c $cmd -n 'not __fish_seen_subcommand_from spin' -s s -l structure -x -a "$modules" -d 'modules to show'
    complete -c $cmd -n 'not __fish_seen_subcommand_from spin' -l config -x -a 'fastfetch neofetch' -d 'import a config'
    complete -c $cmd -n 'not __fish_seen_subcommand_from spin' -l separator -x -d 'text between keys and values'
    complete -c $cmd -n 'not __fish_seen_subcommand_from spin' -l key-color -x -d 'colour for keys'
    complete -c $cmd -n 'not __fish_seen_subcommand_from spin' -l logo-width -x -d 'image logo width in columns'
    complete -c $cmd -n 'not __fish_seen_subcommand_from spin' -l animation -x -a "$animations" -d 'intro animation'
    complete -c $cmd -n 'not __fish_seen_subcommand_from spin' -l animation-file -x -d 'gif for the gif animation'
    complete -c $cmd -n 'not __fish_seen_subcommand_from spin' -l palette -d 'show the colour palette rows'
    complete -c $cmd -n 'not __fish_seen_subcommand_from spin' -l no-color -d 'disable colors'
    complete -c $cmd -n 'not __fish_seen_subcommand_from spin' -l stdout -d 'print information without a logo'
    complete -c $cmd -n 'not __fish_seen_subcommand_from spin' -l json -d 'print JSON'
    complete -c $cmd -n 'not __fish_seen_subcommand_from spin' -l list-logos -d 'list the built-in logos and exit'
    complete -c $cmd -n 'not __fish_seen_subcommand_from spin' -s v -l version -d 'print the version and exit'
    complete -c $cmd -n 'not __fish_seen_subcommand_from spin' -o update -d 'install the latest release'
end
