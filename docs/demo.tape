# Records docs/demo.gif, a production outage from alarm to recovery at 6x speed.
# From the repository root: go build . && vhs docs/demo.tape
# The first event is random. When it is not the outage this stops within seconds; run it again.
Output docs/demo.gif

Set Shell bash
Set FontFamily "Menlo, STIX Two Math, monospace"
Set FontSize 14
Set LineHeight 1.15
Set Width 1200
Set Height 720
Set Padding 8
Set Framerate 10
Set Theme { "background": "#0d0e14", "foreground": "#d8dae5", "cursor": "#0d0e14" }
Env COLORTERM "truecolor"

Hide
Type "clear; ./idle-terminal -level 4 -lang en -speed 6 -fps 10"
Enter
Sleep 6s
Show
Sleep 1500ms
Type "e"
Wait+Screen@3s /SEV-1/
Sleep 15s
Hide
Type "q"
