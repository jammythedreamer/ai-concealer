# aic init — AI files disappear from git status
# Run: vhs demo/init.tape

Output demo/init.gif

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

# Isolate aic data from real ~/.aic
Type `export AIC_DIR=/tmp/aic-demo-home && rm -rf $AIC_DIR`
Enter
Sleep 300ms

Type `cd /tmp && rm -rf aic-demo-init && mkdir aic-demo-init && cd aic-demo-init`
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
Type `mkdir -p .claude && echo "settings" > .claude/settings.json`
Enter
Sleep 200ms
Type `echo "# App" > README.md && echo "package main" > main.go`
Enter
Sleep 200ms

Type "clear"
Enter
Sleep 300ms

Show

# ── Demo ──────────────────────────────────────────────

Sleep 500ms

Type "git status"
Enter
Sleep 2500ms

Type "aic init --vault local"
Enter
Sleep 2s

Type "git status"
Enter
Sleep 3s

Sleep 1s
