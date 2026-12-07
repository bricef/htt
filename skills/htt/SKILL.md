---
name: htt
description: Review or change the user's tasks and time log kept with htt, the todo.txt CLI (the htt command; todo.txt files, one per context). Use when the user asks to review, triage, prioritise, complete, add, move, nest or tidy their todos or tasks, look at an htt context, or see what they did or logged.
---

# htt

The user keeps their todo lists and time log with htt. Before you read
or change them, run:

```
htt help agents
```

and follow the guide it prints. It comes from the htt installed, so it
matches the commands and flags this htt has; trust it over anything
you remember about htt.

In short: read freely; change tasks only through `htt` commands, each
with `--context NAME` and, for a numbered task, `--expect LINE`; never
switch the user's current context; and propose changes for the user to
approve before you make them.
