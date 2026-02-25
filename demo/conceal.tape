# aic conceal — save to vault then delete from project
# Run: vhs demo/conceal.tape

Output demo/conceal.gif

Set Shell "bash"
Set FontSize 15
Set Width 900
Set Height 550
Set Theme "Catppuccin Mocha"
Set TypingSpeed 40ms
Set Padding 20

# ── Setup (hidden) ────────────────────────────────────
Hide

Type `export AIC_NO_UPDATE_CHECK=1`
Enter
Sleep 300ms

Type `export AIC_DIR=/tmp/aic-demo-home && rm -rf $AIC_DIR`
Enter
Sleep 300ms

Type `cd /tmp && rm -rf aic-demo-conceal && mkdir aic-demo-conceal && cd aic-demo-conceal`
Enter
Sleep 300ms

Type `git init -q && git commit --allow-empty -q -m "initial"`
Enter
Sleep 500ms

Type `echo "# Project rules" > CLAUDE.md`
Enter
Sleep 200ms
Type `mkdir -p .cursor/rules && echo "Be concise" > .cursor/rules/style.md`
Enter
Sleep 200ms
Type `echo "# App" > README.md && echo "package main" > main.go`
Enter
Sleep 200ms

Type `aic init --vault local`
Enter
Sleep 1s

Type "clear"
Enter
Sleep 300ms

Show

# ── Demo ──────────────────────────────────────────────

Sleep 500ms

Type "tree -a -L 1 -I .git --dirsfirst"
Enter
Sleep 2s

Type "aic conceal"
Enter
Sleep 2s

Type "tree -a -L 1 -I .git --dirsfirst"
Enter
Sleep 3s

Sleep 1s
