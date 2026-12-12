# Whirlwind tour: eight games back to back, a few moves in each.
# Launches each game straight from the CLI, so it does not depend on menus.
Output vhs/tour.gif

Set Theme "Monokai Pro"
Set FontSize 19
Set Width 1400
Set Height 1000
Set Margin 40
Set MarginFill "#A85C40"
Set WindowBar Colorful
Set BorderRadius 14
Set TypingSpeed 20ms

Source vhs/setup.tape

Type "# Fifteen puzzles, one terminal. A quick tour:"
Sleep 1s
Enter
Sleep 300ms

# Hashiwokakero: link islands with bridges
Type 'puzzletea new hashi --difficulty 900 --with-seed tour'
Enter
Sleep 1.5s
Right Right
Sleep 200ms
Enter
Sleep 400ms
Right
Sleep 200ms
Enter
Sleep 400ms
Down Down
Sleep 200ms
Enter
Sleep 1.2s
Ctrl+C
Sleep 200ms
Ctrl+L

# Nurikabe: shade the sea, keep the islands
Type 'puzzletea new nurikabe --difficulty 800 --with-seed tour'
Enter
Sleep 1.5s
Right
Type "x"
Sleep 300ms
Down
Type "z"
Sleep 300ms
Right
Type "z"
Sleep 300ms
Down
Type "x"
Sleep 1.2s
Ctrl+C
Sleep 200ms
Ctrl+L

# Netwalk: rotate tiles until every computer is online
Type 'puzzletea new netwalk --difficulty 900 --with-seed tour'
Enter
Sleep 1.5s
Type " "
Sleep 300ms
Right
Type " "
Sleep 300ms
Type " "
Sleep 300ms
Down
Type " "
Sleep 1.2s
Ctrl+C
Sleep 200ms
Ctrl+L

# Shikaku: carve the grid into rectangles
Type 'puzzletea new shikaku --difficulty 800 --with-seed tour'
Enter
Sleep 1.5s
Right Down
Sleep 200ms
Enter
Sleep 300ms
Right Right Down
Sleep 300ms
Enter
Sleep 1.2s
Ctrl+C
Sleep 200ms
Ctrl+L

# Ripple Effect: digits in cages, kept apart by their own value
Type 'puzzletea new ripple-effect --difficulty 1200 --with-seed tour'
Enter
Sleep 1.5s
Type "1"
Sleep 300ms
Right
Type "2"
Sleep 300ms
Down
Type "3"
Sleep 1.2s
Ctrl+C
Sleep 200ms
Ctrl+L

# Takuzu+: balanced rows with = and x relations
Type 'puzzletea new takuzu+ --difficulty 1400 --with-seed tour'
Enter
Sleep 1.5s
Type "z"
Sleep 300ms
Right
Type "x"
Sleep 300ms
Down
Type "z"
Sleep 1.2s
Ctrl+C
Sleep 200ms
Ctrl+L

# Word Search: drag out hidden words
Type 'puzzletea new word-search --difficulty 1500 --with-seed tour'
Enter
Sleep 1.5s
Down Right
Sleep 200ms
Enter
Sleep 300ms
Right Right Right
Sleep 300ms
Enter
Sleep 1.2s
Ctrl+C
Sleep 200ms
Ctrl+L

# Sudoku RGB: Sudoku with three symbols per house
Type 'puzzletea new "sudoku rgb" --difficulty 1200 --with-seed tour'
Enter
Sleep 1.5s
Right Down
Type "1"
Sleep 300ms
Right
Type "2"
Sleep 300ms
Down
Type "3"
Sleep 1.5s
Ctrl+C
Sleep 200ms
Ctrl+L

Type "# ...plus Fillomino, Hitori, Lights Out, Nonogram, Spell Puzzle, Sudoku and Takuzu."
Sleep 3s
