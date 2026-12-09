---
size: 1080p
voice: Narrator
canvas: "#192b31"
theme: theme.css
transition: crossfade 0.3
fade-out: 1
loudness: web
poster-time: start
target: self-hosted
subtitles:
  mode: overlay
  size: 46
  break: 100
  color: "#cfe0c3"
  background: "#0f1d21d9"
---

<!-- The terminal clips are 1920x950, recorded by record.sh; each sits
     at the top of the frame, leaving the strip below for subtitles. -->

![cover](stills/tui.png)

```md
# htt

**todo lists and a time log, in plain text**
```

This is htt: a todo list and a time tracker, for the terminal.

(pause: 0.5)

---

(video:
  file: clips/01-add.mp4
  size: contain
  position: 50% 0%)

Add a task in plain words. A due date can be just "friday".

List them, and the most urgent come first, with subtasks under their parents.

---

(video:
  file: clips/02-contexts.mp4
  size: contain
  position: 50% 0%)

Contexts are separate lists, like work and home.

Add to one from another. Or switch to it, and carry on there.

---

(video:
  file: clips/03-files.mp4
  size: contain
  position: 50% 0%)

Every list is a plain todo.txt file. Read it, grep it, edit it by hand, or keep it in git.

---

(video:
  file: clips/04-tui-tour.mp4
  size: contain
  position: 50% 0%)

For a full-screen view, there's htt interactive.

Subtasks fold away, and each context has its own tab.

---

(video:
  file: clips/05-tui-add.mp4
  size: contain
  position: 50% 0%)

Search narrows the list as you type.

A new task shows exactly what will be saved.

Friday becomes a date, and Tab completes a tag you've used before.

---

(video:
  file: clips/06-tui-subtask.mp4
  size: contain
  position: 50% 0%)

Subtasks are added in place.

Press x to complete a task, and it moves to the done list, with today's date.

---

(video:
  file: clips/07-timelog.mp4
  size: contain
  position: 50% 0%)

htt keeps a time log, too. Tell it what you're working on, and the clock starts.

Tags pick the category, so the time sorts itself.

---

(video:
  file: clips/08-report.mp4
  size: contain
  position: 50% 0%)

At the end of the month, htt report adds it up.

The hours you worked, your average week, and where the time went.

---

<!-- htt gui's pages, captured full length by record.sh: the week
     pushes in on the day-by-day timelines, the month scrolls down to
     the category trends. -->

(image:
  file: stills/gui-week.png
  from: 50% 22.7% 1
  to: 50% 34.4% 1.2)

htt gui draws the same log in your browser. Each day is a timeline, coloured by category.

---

(image:
  file: stills/gui-month.png
  from: 50% 19% 1
  to: 50% 68% 1)

The month view compares your weeks and shows the trends.

It's served from the binary, on your own machine.

---

(video:
  file: clips/09-agents.mp4
  size: contain
  position: 50% 0%)

And scripts and AI agents get a guide of their own: htt help agents.

---

![cover](stills/tui.png)

```md
# htt

`go install github.com/bricef/htt/cmd/htt@latest`

or download a binary: **github.com/bricef/htt**
```

htt is open source, under the MIT licence. Download a binary from GitHub, or go install it.

(pause: 1.5)
