# Background jobs milestone

Target: December 25, 2026 (Asia/Barnaul).

Submit a prompt, close the client, and retrieve the finished answer later by job
ID. The API server, MongoDB, and Ollama must stay running. Account login is out
of scope. MongoDB replaces the older SQLite proposal, as confirmed by the user
on December 25, 2026.

Project: https://app.notion.com/p/43e4fa668a2681cbbbe7ff64ae686d32

## Implementation order

1. Finish MongoDB job persistence. Store prompt, model, status, timestamps,
   response, and error. Return persistence errors to callers.
2. Add a job submission endpoint that validates input, saves a queued job, and
   returns HTTP 202 with its ID before generation finishes.
3. Run a server-owned worker independently of the submitting request context.
   Claim queued work and persist running, completed, or failed states. Use a
   bounded generation timeout and preserve failed-job diagnostics.
4. Add retrieval by ID for status, answer, and error. Handle malformed IDs and
   missing jobs explicitly.
5. Test submission, state changes, errors, and retrieval with a fake Ollama
   service. Smoke-test by closing the submitting client during generation and
   fetching the result from a new session. Run formatting, build, vet, and tests.

## Decisions to make during implementation

- Confirm endpoint names and whether the existing synchronous /generate remains.
- Define recovery for queued and interrupted running jobs after server restart;
  do not silently promise exactly-once execution.
- Start with one worker unless a concrete need justifies concurrency.
- Remote deployment and a second-device demonstration are later work. No remote
  access configuration or deployment is claimed complete by this plan.

## Completion evidence

Record an accepted job ID, observe generation continuing after client disconnect,
and retrieve the saved result from a fresh client. Verify an Ollama failure is
also saved and retrievable. Notion tasks remain To do until work starts.
