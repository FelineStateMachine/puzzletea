# Shared hidden setup for every PuzzleTea tape. Source it after the Set block:
#
#   Source vhs/setup.tape
#
# It builds the binary, puts it on PATH so recordings type plain
# `puzzletea ...`, and points HOME at an empty scratch directory so each
# recording starts as a first-time player, never touches real saves, and
# writes any exported files outside the repository.

Env COLORTERM "truecolor"
Env CLICOLOR_FORCE "1"
Env CI ""

Hide
Type "go build -o puzzletea . && export PATH=$PWD:$PATH"
Enter
Wait@120s
Type "export HOME=$(mktemp -d /tmp/puzzletea-vhs.XXXXXX) PS1='$ ' && cd $HOME"
Enter
Wait@10s /^\$/
Ctrl+L
Sleep 300ms
Show
