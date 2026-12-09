# The htt demo video

A narrated tour of htt, just under two minutes: adding tasks,
contexts, the plain todo.txt files, the TUI (search, adding with the
live preview, subtasks, completing), the time log, the month report,
`htt gui`, and the guide for scripts and agents.

Everything on screen is the real htt, built from this checkout and
recorded running against made-up data. Nothing is drawn or mocked up:
the terminal clips are recorded with [VHS](https://github.com/charmbracelet/vhs),
and the GUI's pages are screenshots of `htt gui` serving the same data.
The video itself is made with [narrate](https://github.com/bricef/narrate)
from the script `htt-demo.md`.

## Files

| File | What it is |
| --- | --- |
| `htt-demo.md` | The narrate script: the narration, and which clip or picture each scene shows |
| `seed.py` | Writes the demo's HOME: config with time-log categories, a `work` and a `home` context, a done list, and six weeks of time log |
| `tapes/*.tape` | One VHS tape per terminal scene; `settings.tape` is the terminal (1920x950, htt's own colours), `shell.sh` the hidden setup each tape starts with |
| `record.sh` | Builds htt, seeds a fresh HOME, records every tape in order and screenshots `htt gui` |
| `theme.css` | The title and closing slides, in htt's colours and the IBM Plex fonts `htt gui` ships |
| `voices.yaml` | The narrator's voice on each engine: ElevenLabs' Lily, or Kokoro's `af_heart` for drafts |

`record.sh` and narrate write `.work/`, `clips/`, `stills/`, `.narrate/`
and the video's files (`htt-demo.mp4`, `.jpg`, `.srt`, `.vtt`); git
ignores them all, so a rebuild starts from the files above.

## Rebuilding it

1. **Record** the clips and stills (about three minutes, in real time).
   It needs `vhs`, `ttyd` and `ffmpeg` on the `PATH`, and `uv` to run
   Playwright's screenshot command:

   ```shell
   mise exec vhs@2.0.0 ttyd@1.7.7 -- docs/demo/record.sh
   ```

   `record.sh 05-tui-add` re-records one tape, from the plain seed; name
   `gui` for just the GUI's pages. VHS and Playwright drive headless
   Chromium, so on a machine that lacks its libraries, pass them in
   `LD_LIBRARY_PATH`.

2. **Build** the video with narrate, from `docs/demo`. The published
   cut is read by ElevenLabs' Lily, on its `eleven_v4` model:

   ```shell
   narrate build htt-demo.md --tts elevenlabs --tts-model eleven_v4
   ```

   That needs `ELEVENLABS_API_KEY`, in the environment or in a `.env`
   in the current folder or beside the script. Reading the script once
   is 1,343 characters, which cost 298 credits on 2026-12-09
   (`narrate check htt-demo.md --timing --tts elevenlabs --tts-model eleven_v4`
   prices it first). narrate keeps the speech, so rebuilding costs
   nothing until the words change.

   The script's `target: self-hosted` encodes it for the web: about
   7 MB, under the 10 MB GitHub accepts for a video uploaded on a free
   plan, and it starts playing before it has all loaded.

   For a free draft, `--tts kokoro` reads it with narrate's own voice,
   on your computer. Kokoro reads faster than Lily, so the clips, timed
   to Lily, run a little behind its words.

The recording follows the calendar: tasks are dated relative to the day
it's made, the report and the GUI show last week and last month, and
the clips show that day's dates. Re-record everything whenever htt's
output changes; the tapes share one HOME, so a later clip shows what an
earlier one added.

## Timing

narrate times each scene by its narration, and a clip shorter than its
words holds its last frame, so each tape's sleeps are set to land its
keystrokes on the words about them and to end just after them.
The tapes are timed to Lily's reading:
`narrate check htt-demo.md --timing --tts elevenlabs --tts-model eleven_v4 --json`
gives each paragraph's start and end (from the stored speech, free); change a tape's sleeps, or the words, when
they drift apart.
