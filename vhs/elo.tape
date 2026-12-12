# Elo ladder: one seed, three difficulty targets, two games.
# Drives only the `puzzletea new` CLI, so menu changes never break it.
Output vhs/elo.gif

Set Theme "catppuccin-mocha"
Set FontSize 16
Set Width 1600
Set Height 1300
Set Margin 40
Set MarginFill "#5B4B8A"
Set WindowBar Colorful
Set BorderRadius 14
Set TypingSpeed 22ms

Source vhs/setup.tape

Type "# Same seed, rising Elo: Sudoku gives fewer clues as it gets harder"
Sleep 1.2s
Enter
Type 'puzzletea new sudoku --difficulty 300 --with-seed ladder'
Sleep 400ms
Enter
Sleep 3s
Ctrl+C
Sleep 300ms
Ctrl+L

Type 'puzzletea new sudoku --difficulty 1500 --with-seed ladder'
Sleep 400ms
Enter
Sleep 3s
Ctrl+C
Sleep 300ms
Ctrl+L

Type 'puzzletea new sudoku --difficulty 2900 --with-seed ladder'
Sleep 400ms
Enter
Sleep 3.5s
Ctrl+C
Sleep 300ms
Ctrl+L

Type "# Nonogram grows the board instead, from 5x5 up to 20x20"
Sleep 1.2s
Enter
Type 'puzzletea new nonogram --difficulty 200 --with-seed ladder'
Sleep 400ms
Enter
Sleep 2.5s
Ctrl+C
Sleep 300ms
Ctrl+L

Type 'puzzletea new nonogram --difficulty 1600 --with-seed ladder'
Sleep 400ms
Enter
Sleep 2.5s
Ctrl+C
Sleep 300ms
Ctrl+L

Type 'puzzletea new nonogram --difficulty 2900 --with-seed ladder'
Sleep 400ms
Enter
Sleep 3.5s
Ctrl+C
Sleep 300ms
Ctrl+L

Type "# Every export records the target and the Elo the grader measured"
Sleep 1s
Enter
Type 'for elo in 300 1500 2900; do puzzletea new sudoku --difficulty $elo --with-seed ladder -o s$elo.jsonl; done'
Enter
Sleep 1.5s
Type `jq -r '.puzzle | "\(.game)  target \(.target_difficulty_elo)  measured \(.actual_difficulty_elo)"' s300.jsonl s1500.jsonl s2900.jsonl`
Sleep 400ms
Enter
Sleep 4s
