# First run: the home screen, a guide, a new Nonogram at a chosen Elo,
# then back home to see Resume, Quick play and Saved games fill in.
# Uses the home screen's shortcut letters rather than counted arrow presses,
# so reordering home items does not break it. Nonogram comes pre-ticked from
# a saved Create preset, so adding or renaming games does not break it either.
Output vhs/menu.gif

Set Theme "Treehouse"
Set FontSize 18
Set Width 1600
Set Height 1000
Set Margin 40
Set MarginFill "#8B6B4A"
Set WindowBar RingsRight
Set BorderRadius 14
Set TypingSpeed 40ms

Source vhs/setup.tape

# Remember Nonogram as the last Create pick, the way a returning player would.
Hide
Type `mkdir -p .puzzletea && echo '{"create":{"selected_leaf_ids":["nonogram/nonogram"]}}' > .puzzletea/config.json && clear`
Enter
Wait@10s /^\$/
Show

Type 'puzzletea --theme "Treehouse"'
Sleep 400ms
Enter
Sleep 2.5s

# Every destination sits on one screen
Down
Sleep 450ms
Down
Sleep 450ms
Down
Sleep 450ms
Down
Sleep 450ms
Down
Sleep 450ms
Down
Sleep 700ms

# g: Guides, then read the first one
Type "g"
Sleep 1.2s
Enter
Sleep 1.5s
Down
Sleep 300ms
Down
Sleep 300ms
Down
Sleep 900ms
Escape
Sleep 500ms
Escape
Sleep 800ms

# n: New puzzle. Nonogram is already ticked; set the Elo, generate with g
Type "n"
Sleep 1.5s
Tab
Sleep 400ms
Backspace 4
Sleep 200ms
Type "800"
Sleep 700ms
Shift+Tab
Sleep 400ms
Type "g"
Sleep 2s

# A few moves: z fills, x marks
Type "z"
Sleep 300ms
Right
Type "z"
Sleep 300ms
Right
Type "x"
Sleep 300ms
Down
Type "z"
Sleep 1.2s

# Back home: Resume, Quick play and Saved games now have something to say
Escape
Sleep 2.5s

# s: Saved games
Type "s"
Sleep 2s
Escape
Sleep 800ms

# h: Theme picker with live preview
Type "h"
Sleep 1.2s
Down
Sleep 500ms
Down
Sleep 500ms
Down
Sleep 500ms
Down
Sleep 900ms
Escape
Sleep 1s

# r: Resume drops straight back into the Nonogram
Type "r"
Sleep 2.5s
