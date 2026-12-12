# First win: solve a 5x5 Lights Out from a clean profile, then open Stats
# to see the victory, XP and level it earned.
#
# The four presses solve the Elo 900 board for seed "first-win".
# TestStatsTapeSolvesLightsOut in vhs/tapes_test.go replays them, and if the
# generator ever changes the board it fails with the presses that solve the
# new one (cursor starts at the center).
Output vhs/stats.gif

Set Theme "GitHub Dark"
Set FontSize 22
Set Width 1500
Set Height 1000
Set Margin 40
Set MarginFill "#8B6B4A"
Set WindowBar RingsRight
Set BorderRadius 14
Set TypingSpeed 25ms

Source vhs/setup.tape

Type 'puzzletea new "lights out" --difficulty 900 --with-seed first-win'
Sleep 400ms
Enter
Sleep 2s

# Press (0,0)
Up
Sleep 150ms
Up
Sleep 150ms
Left
Sleep 150ms
Left
Sleep 300ms
Enter
Sleep 700ms

# Press (4,0)
Right
Sleep 120ms
Right
Sleep 120ms
Right
Sleep 120ms
Right
Sleep 300ms
Enter
Sleep 700ms

# Press (1,2)
Down
Sleep 120ms
Down
Sleep 120ms
Left
Sleep 120ms
Left
Sleep 120ms
Left
Sleep 300ms
Enter
Sleep 700ms

# Press (1,4): the board goes dark
Down
Sleep 120ms
Down
Sleep 300ms
Enter
Sleep 3s

# Back home, then t for Stats
Escape
Sleep 1.5s
Type "t"
Sleep 4s
Escape
Sleep 1.5s
