Output vhs/hashiwokakero.gif

Set Theme "catppuccin-mocha"
Set FontSize 14
Set Width 1200
Set Height 800
Set Margin 60
Set MarginFill "#7A6855"
Set WindowBar Colorful
Set BorderRadius 10

Source vhs/setup.tape

Type 'puzzletea --theme "catppuccin-mocha" new hashi --difficulty 1100 --with-seed "vhs-hashi-medium-9x9"'
Sleep 500ms
Enter
Sleep 2s

# Solve the whole board. The cursor hops between islands; enter picks one,
# arrows lay a bridge that way (press again for a double), enter lets go.
# TestHashiTapeSolvesPuzzle in vhs/tapes_test.go replays these presses.

# Top-left 4: a double bridge across to the 6
Enter
Sleep 400ms
Right
Sleep 300ms
Right
Sleep 500ms
Enter
Sleep 400ms

# The 6: double up to the 2, double down to the 3
Right
Sleep 400ms
Enter
Sleep 300ms
Up
Sleep 300ms
Up
Sleep 300ms
Down
Sleep 300ms
Down
Sleep 500ms
Enter
Sleep 400ms

# The 3 sends one bridge left to the other 3
Down
Sleep 400ms
Enter
Sleep 300ms
Left
Sleep 500ms
Enter
Sleep 400ms

# That 3 finishes with a double up to the 2
Left
Sleep 400ms
Enter
Sleep 300ms
Up
Sleep 300ms
Up
Sleep 500ms
Enter
Sleep 400ms

# Back along the bridges to the 4: one left, one down
Right
Sleep 300ms
Up
Sleep 300ms
Left
Sleep 400ms
Enter
Sleep 300ms
Left
Sleep 300ms
Down
Sleep 500ms
Enter
Sleep 400ms

# Down the left edge: 2, 3, 3
Left
Sleep 400ms
Enter
Sleep 300ms
Down
Sleep 400ms
Enter
Sleep 300ms
Down
Sleep 400ms
Enter
Sleep 300ms
Down
Sleep 300ms
Down
Sleep 400ms
Enter
Sleep 300ms
Down
Sleep 400ms
Enter
Sleep 300ms
Right
Sleep 400ms
Enter
Sleep 300ms

# Last island: a double bridge up closes the network
Right
Sleep 400ms
Enter
Sleep 300ms
Up
Sleep 300ms
Up
Sleep 3s
