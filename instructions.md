# Take-Home Assessment

## The task

Build a Visual Assistant API. Users upload images and ask questions about them. The AI is mocked - you decide what it returns. Pick any language, framework, and database.

> Our team's areas of expertise are **Python, Go, and TypeScript**. You're welcome to use something else, but picking one of these gives the reviewer the best chance of engaging deeply with your code in the follow-up.

The endpoints we expect are listed in `openapi.yaml`. Request/response shapes and error handling are up to you.

## Requirements

| Requirement | Notes |
|---|---|
| `docker-compose.yml` at repo root | `docker compose up --build` starts it; `docker compose down` tears it down |
| All endpoints in `openapi.yaml` | Including `/health` |
| `/health` returns `200 OK` when ready | We use this to confirm the service is up |
| Streaming chat endpoint | `POST /chat-stream/{image_id}` must stream back (SSE or similar) |
| Conversation history | Per-image chat history used as context by both `/chat` and `/chat-stream`, readable via `GET /chat/{image_id}`, and persists across `docker compose down && up` |

The service must bind to port `8080` by default.

## What we look at

- Production grade architecture
- Code quality and structure
- Engineering decisions - you'll walk us through them in a follow-up call

## What we don't care about

- The language or framework you chose
- A real AI model (just mock it)

## Automated gate

Before a human reviews your submission, it goes through an automated check. If this fails, **your submission is rejected without review**. Run it yourself before submitting.

From the root of your repo:

```bash
docker compose up --build -d
curl -f http://localhost:8080/health
docker compose down
```

All three commands must succeed with exit code `0`. The `/health` check has a 60-second timeout from the moment the stack starts.

> The reviewer will also restart your stack (`docker compose down && docker compose up -d`) and confirm that previously stored chat history is still readable via `GET /chat/{image_id}`. In-memory storage will fail this check.

## Submitting

Reply to the assessment email with the template below. Keep the field names as-is, we parse them to trigger the automated gate.

```
Subject: Take-home submission - <your-name>

CANDIDATE_NAME: jane-doe
CANDIDATE_REPO: https://github.com/jane-doe/visual-assistant.git

Notes (optional): anything the reviewer should know before running it.
```

- `CANDIDATE_NAME`: lowercase, hyphen-separated, no spaces (used as a git branch name).
- `CANDIDATE_REPO`: a public git URL we can `git clone` without credentials. If the repo is private, include a read-only token in the URL (e.g. `https://<token>@github.com/...`).
