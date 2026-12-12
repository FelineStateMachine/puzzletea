Output vhs/wordsearch.gif

Set Theme "Solarized Darcula"
Set FontSize 14
Set Width 1200
Set Height 800
Set Margin 40
Set MarginFill "#9C7A5B"
Set WindowBar ColorfulRight
Set BorderRadius 10

Source vhs/setup.tape

Type 'puzzletea --theme "Solarized Darcula" new word-search --difficulty 2400 --with-seed "vhs-wordsearch-hard-20x20"'
Sleep 500ms
Enter
Sleep 2s

# Find four words. enter marks the first letter, arrows stretch the
# selection, enter again checks it. TestWordSearchTapeFindsWords in
# vhs/tapes_test.go replays these presses.

# FIREPLACE, left to right
Down@120ms 3
Right
Sleep 400ms
Enter
Sleep 300ms
Right@110ms 8
Sleep 400ms
Enter
Sleep 900ms

# FIRMWARE, written backwards
Up
Left
Sleep 400ms
Enter
Sleep 300ms
Left@110ms 7
Sleep 400ms
Enter
Sleep 900ms

# STATIONS, reading upward: select it top to bottom
Left
Sleep 400ms
Enter
Sleep 300ms
Down@110ms 7
Sleep 400ms
Enter
Sleep 900ms

# INTERVALS, straight down
Right
Sleep 400ms
Enter
Sleep 300ms
Down@110ms 8
Sleep 400ms
Enter
Sleep 1.5s

# Finish on the full controls list
Ctrl+H
Sleep 3s
