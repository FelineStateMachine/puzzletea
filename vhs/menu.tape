Output vhs/menu.gif

Set Theme "Treehouse"
Set FontSize 14
Set Width 1200
Set Height 800
Set Margin 60
Set MarginFill "#8B6B4A"
Set WindowBar RingsRight
Set BorderRadius 14


Env COLORTERM "truecolor"
Env CLICOLOR_FORCE "1"
Env CI ""

Hide
Type "go build -o puzzletea"
Enter
Sleep 2s
Ctrl+L
Show

Type './puzzletea --theme "Treehouse"'
Sleep 500ms
Enter
Sleep 2s

# Browse the home screen: every destination is one level deep
Down
Sleep 500ms
Down
Sleep 500ms
Down
Sleep 500ms
Down
Sleep 500ms
Up
Up
Up
Up
Sleep 500ms

# Open Saved games with its shortcut letter
Type "s"
Sleep 1s

# Switch status tabs, then filter the list
Right
Sleep 600ms
Right
Sleep 600ms
Type "/"
Sleep 300ms
Type "sudoku"
Sleep 1s
Escape
Sleep 500ms
Escape
Sleep 800ms

# Open New puzzle with its shortcut letter
Type "n"
Sleep 1s

# Browse the puzzle pool
Down
Sleep 400ms
Down
Sleep 400ms
Down
Sleep 400ms
Down
Sleep 400ms
Down
Sleep 400ms

# Check Nonogram
Space
Sleep 800ms

# Back to the home screen
Escape
Sleep 800ms

# Guides and Theme sit on the home screen too
Type "g"
Sleep 1s
Down
Sleep 400ms
Down
Sleep 400ms
Escape
Sleep 500ms

Sleep 2s
