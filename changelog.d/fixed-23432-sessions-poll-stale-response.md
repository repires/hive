## Fixed #23432 - sessions-poll-stale-response

- Fixed race condition in `loadSessions()` where overlapping session list polls could apply stale responses, causing newer session state to be overwritten by older responses.
- Added generation counter guard: `_sessionsRequestCount` now stamps each request, and early returns prevent superseded requests from affecting session state.
- Updated dashboard sessions handling to ensure fresh data always wins over stale responses.