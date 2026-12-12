# Print pack: export Elo-targeted Nonogram and Sudoku sets, bind them into a
# PDF zine, and preview one exported puzzle in the terminal.
# Only uses CLI commands, so menu changes never break it.
Output vhs/print.gif

Set Theme "Solarized Darcula"
Set FontSize 20
Set Width 1500
Set Height 1000
Set Margin 40
Set MarginFill "#6B5B5E"
Set WindowBar Rings
Set BorderRadius 14
Set TypingSpeed 22ms

Source vhs/setup.tape

Type "# Export 4 Nonograms and 4 Sudokus, each set at its own Elo"
Sleep 800ms
Enter
Type 'puzzletea new nonogram --export 4 --difficulty 1200 --with-seed zine -o nonogram.jsonl'
Sleep 300ms
Enter
Sleep 1.5s
Type 'puzzletea new sudoku --export 4 --difficulty 1800 --with-seed zine -o sudoku.jsonl'
Sleep 300ms
Enter
Sleep 1.5s
Type `jq -r '.puzzle | "\(.game)  #\(.index)  \(.name)  Elo \(.actual_difficulty_elo)"' nonogram.jsonl sudoku.jsonl`
Sleep 300ms
Enter
Sleep 3s

Type "# Bind both sets into a print-ready booklet, ordered easiest first"
Sleep 800ms
Enter
Type 'puzzletea export-pdf nonogram.jsonl sudoku.jsonl --title "Volume One" --sheet-layout duplex-booklet -o zine.pdf'
Sleep 300ms
Enter
Sleep 2.5s
Type 'du -h zine.pdf'
Enter
Sleep 2s
Ctrl+L

Type "# Preview an exported puzzle without leaving the terminal"
Sleep 800ms
Enter
Type 'head -n 1 sudoku.jsonl > first.jsonl && puzzletea test first.jsonl'
Sleep 300ms
Enter
Sleep 5s
