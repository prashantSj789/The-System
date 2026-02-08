# The System AI Service

Python microservice for quest generation and task evaluation (Gemini-backed).

## Endpoints
- `POST /generate-quests`
- `POST /evaluate-task`

## Env
- `GEMINI_API_KEY`
- `AI_SERVICE_PORT` (default 8088)

## Notes
This service validates all requests and responses via Pydantic models.
Replace the placeholder Gemini client with real model calls as needed.
