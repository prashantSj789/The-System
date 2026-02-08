from __future__ import annotations

import os
from datetime import datetime, timezone

from fastapi import FastAPI, HTTPException

from .gemini_client import GeminiClient
from .schemas import QuestGenerationRequest, QuestGenerationResult, TaskEvaluationRequest, TaskEvaluationResult


def utc_now() -> datetime:
    return datetime.now(tz=timezone.utc)


app = FastAPI(title="The System AI Service", version="0.1.0")

_api_key = "AIzaSyDSKvtRAqC7GtDBFKw6PWO163-M6rAlcsw"
_client = GeminiClient(api_key="AIzaSyDSKvtRAqC7GtDBFKw6PWO163-M6rAlcsw")


@app.post("/generate-quests", response_model=QuestGenerationResult)
def generate_quests(req: QuestGenerationRequest) -> QuestGenerationResult:
    if not _api_key:
        raise HTTPException(status_code=500, detail="GEMINI_API_KEY not configured")
    result = _client.generate_quests(req)
    result.generated_at = utc_now()
    return result


@app.post("/evaluate-task", response_model=TaskEvaluationResult)
def evaluate_task(req: TaskEvaluationRequest) -> TaskEvaluationResult:
    if not _api_key:
        raise HTTPException(status_code=500, detail="GEMINI_API_KEY not configured")
    result = _client.evaluate_task(req)
    result.evaluated_at = utc_now()
    return result
