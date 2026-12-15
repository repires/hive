# Fix: stop stranding draft-first PRs on timeline totalCount

GitHub's timelineItems connection reports totalCount over the whole timeline even when itemTypes is set; only nodes honours the filter. Every PR has at least one timeline item, so MarkDraftFirstReady read every draft-first PR as person-toggled and the ready sweep left all of them stranded forever. Read the filtered nodes instead.

The sweep also logs a Warn when it leaves a draft for a person and again if that draft is still stranded after a few settle windows, so a stuck draft is visible instead of silent.

Refs #343
