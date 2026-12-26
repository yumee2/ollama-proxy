# Background job worker

A client can submit a prompt, disconnect, and later retrieve the saved answer by job ID. The worker owns generation after submission. See the [background jobs milestone](JOBS_PLAN.md).

## In scope

- Run one worker under the API server's lifecycle.
- Claim queued MongoDB jobs, call Ollama with a deadline, and save the answer or failure details.

## Proposed design

Start `Worker.Run(ctx)` once in `cmd/api`. Give it a job store and an Ollama client. For each job, claim the oldest queued document and mark it running in one MongoDB operation. Pass its saved model and prompt to the client. If the queue is empty, wait briefly or stop when the server context is canceled.

On success, save the response and mark the job completed. On generation failure, save the diagnostic and mark the job failed. Give the database write its own deadline so an expired generation deadline still allows the worker to record the outcome. If the write fails, retry the write without calling Ollama again.

## Restart behavior

On startup, mark jobs left running by the previous server process as failed with an interruption message. Leave retries to the caller. This assumes one active server owns the queue.

## Proposed Ollama code location

With the worker as the only active caller, a private `generate(ctx, model, prompt)` method in `internal/worker/ollama.go` can handle the Ollama request and return the answer or an error. If a synchronous handler also needs generation, a shared `internal/ollama` client would let both callers use the same HTTP code.

## Open questions

- Does the first version need a synchronous generation endpoint as well as background jobs?
