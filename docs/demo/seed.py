#!/usr/bin/env python3
"""Seed a scratch HOME with the demo's tasks, config and time log.

    python3 seed.py HOME [--today YYYY-MM-DD] [--now HH:MM]

Writes HOME/.config/htt/config.yaml and HOME/.htt/data: a `work` and a
`home` context, a done list, and a time log for every weekday from the
start of last month to yesterday, plus this morning's entries up to
--now. The log is made up but deterministic: the same dates give the
same files. Tasks carry dates relative to --today, so the recording
reads as current whenever it's made. Standard library only.
"""

import argparse
import random
from datetime import date, datetime, timedelta
from pathlib import Path

CONFIG = """\
check_for_updates: false
timelog:
  categories:            # first match wins
    - name: break
      tags: ["@break", "@lunch"]
      work: false
    - name: meetings
      tags: ["+meetings"]
    - name: api
      tags: ["+api"]
    - name: website
      tags: ["+website"]
    - name: admin
      tags: ["@email", "+admin"]
"""


def d(today: date, days: int) -> str:
    return (today + timedelta(days=days)).isoformat()


def next_weekday(today: date, weekday: int) -> str:
    """The next such weekday after today (Monday is 0), as htt reads `friday`."""
    ahead = (weekday - today.weekday()) % 7 or 7
    return (today + timedelta(days=ahead)).isoformat()


def work_tasks(t: date) -> list[str]:
    return [
        f"(A) {d(t, -6)} ship the login rate limit +api due:{next_weekday(t, 2)} id:1",
        f"{d(t, -6)} write the load test +api p:1",
        f"{d(t, -5)} add a panel to the metrics dashboard +api p:1",
        f"(B) {d(t, -7)} prepare the Q1 roadmap +planning due:{d(t, 8)} id:2",
        f"{d(t, -7)} collect the team's goals @email p:2",
        f"{d(t, -5)} draft the hiring plan p:2",
        f"(C) {d(t, -12)} fix the flaky search test +api",
        f"{d(t, -3)} update the on-call runbook +docs",
        f"{d(t, -2)} answer the vendor survey @email",
    ]


def home_tasks(t: date) -> list[str]:
    return [
        f"(A) {d(t, -3)} renew passport +admin due:{d(t, 11)}",
        f"(B) {d(t, -4)} plan the Christmas trip +trip id:1",
        f"{d(t, -4)} book the hotel +trip p:1",
        f"{d(t, -1)} fix the bike's back light",
        f"{d(t, -8)} call the plumber about the radiator",
    ]


def done_tasks(t: date) -> list[str]:
    """Completed over the last few weeks, as `htt todo do` writes them."""
    items = [
        (-30, -34, "set up the staging database +api", "work"),
        (-27, -29, "send the October invoice +admin", "work"),
        (-24, -30, "redesign the pricing page +website", "work"),
        (-20, -23, "migrate the API to the new auth service +api", "work"),
        (-16, -18, "book the dentist", "home"),
        (-13, -17, "write the incident review +api", "work"),
        (-9, -11, "launch the new landing page +website", "work"),
        (-3, -6, "order the new desk chair", "home"),
    ]
    return [f"x {d(t, c)} {d(t, a)} {text} context:{ctx}" for c, a, text, ctx in items]


# What a working block can be about, by category tag.
WORK = {
    "+api": [
        "ship the login rate limit +api", "review pull requests +api",
        "fix the flaky search test +api", "migrate the API to the new auth service +api",
        "write the incident review +api", "pair with Priya on caching +api",
    ],
    "+website": [
        "redesign the pricing page +website", "launch the new landing page +website",
        "fix the signup form on mobile +website",
    ],
    "@email": ["inbox @email", "reply to the vendor @email"],
    "+admin": ["expenses +admin", "send the invoice +admin"],
}
MEETINGS = ["1:1 with Alex +meetings", "planning +meetings", "design review +meetings"]


def stamp(day: date, minutes: int) -> str:
    return datetime(day.year, day.month, day.day, minutes // 60, minutes % 60).strftime("%Y-%m-%dT%H:%M:00Z")


def day_entries(day: date, rng: random.Random, end: bool = True) -> list[tuple[int, str]]:
    """One working day as (minute of day, entry) pairs."""
    start = rng.choice(range(8 * 60 + 30, 9 * 60 + 31, 5))
    stop = rng.choice(range(17 * 60, 18 * 60 + 31, 5)) - (60 if day.weekday() == 4 else 0)
    lunch = rng.choice(range(12 * 60, 13 * 60 + 1, 5))
    entries = [(start, "@start"), (start + 10, "standup +meetings")]
    t = start + 25
    focus = rng.choices(["+api", "+website"], weights=[3, 1])[0]
    lunched = False
    while t < stop - 20:
        if not lunched and t >= lunch:
            entries.append((t, "@lunch"))
            t += rng.choice([30, 40, 45, 60])
            lunched = True
            continue
        roll = rng.random()
        if roll < 0.12:
            text = rng.choice(MEETINGS)
        elif roll < 0.2:
            text = rng.choice(WORK["@email"] + WORK["+admin"])
        elif roll < 0.27 and t > 14 * 60:
            text = "coffee @break"
            entries.append((t, text))
            t += 15
            continue
        else:
            text = rng.choice(WORK[focus] if rng.random() < 0.75 else WORK["+api"] + WORK["+website"])
        if entries[-1][1] != text:
            entries.append((t, text))
        t += rng.choice([30, 45, 60, 75, 90])
    if end:
        entries.append((stop, "@end"))
    return entries


def write_log(path: Path, day: date, entries: list[tuple[int, str]]) -> None:
    path.write_text("".join(f"{text} ts:{stamp(day, m)}\n" for m, text in entries))


def main() -> None:
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument("home", type=Path)
    p.add_argument("--today", type=date.fromisoformat, default=date.today())
    p.add_argument("--now", default=None, help="the time this morning's log runs to (default: now)")
    args = p.parse_args()
    today: date = args.today
    now = args.now or datetime.now().strftime("%H:%M")
    now_minutes = int(now[:2]) * 60 + int(now[3:])

    config = args.home / ".config" / "htt"
    data = args.home / ".htt" / "data"
    logs = data / "timelogs"
    for folder in (config, logs):
        folder.mkdir(parents=True, exist_ok=True)
    (config / "config.yaml").write_text(CONFIG)
    (data / "work.txt").write_text("\n".join(work_tasks(today)) + "\n")
    (data / "home.txt").write_text("\n".join(home_tasks(today)) + "\n")
    (data / "done.txt").write_text("\n".join(done_tasks(today)) + "\n")
    (data / "current-context").write_text("work")

    first = (today.replace(day=1) - timedelta(days=1)).replace(day=1)
    rng = random.Random(first.isoformat())
    # One day last month runs without @end, as real logs do, so the
    # report and the GUI have one to flag.
    forgot = first + timedelta(days=17)
    day = first
    while day < today:
        if day.weekday() < 5:
            write_log(logs / f"{day.isoformat()}.log", day, day_entries(day, rng, end=day != forgot))
        day += timedelta(days=1)

    # This morning, up to a little before now, so `htt workon` comes next.
    morning = [(now_minutes - 150, "@start"), (now_minutes - 140, "standup +meetings"),
               (now_minutes - 125, "inbox @email"), (now_minutes - 95, "review pull requests +api")]
    write_log(logs / f"{today.isoformat()}.log", today, [(max(m, 0), text) for m, text in morning])


if __name__ == "__main__":
    main()
