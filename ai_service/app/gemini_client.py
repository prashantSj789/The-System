from __future__ import annotations

from typing import List

from .schemas import QuestGenerationRequest, QuestGenerationResult, QuestOutput, TaskEvaluationRequest, TaskEvaluationResult, TaskOutput


class GeminiClient:
    def __init__(self, api_key: str):
        self.api_key = api_key

    def generate_quests(self, req: QuestGenerationRequest) -> QuestGenerationResult:
        # Placeholder: replace with Gemini call + structured JSON parsing.
        demo_task = TaskOutput(
            title="Daily Focus Block",
            description="Complete a 45-minute deep work session on your highest priority goal.",
            criteria=["45 minutes uninterrupted", "No distractions logged"],
        )
        quest = QuestOutput(
            type="daily",
            difficulty=max(1, min(10, req.level)),
            base_xp=200,
            stat_focus="discipline",
            description="Build momentum with a focused work session.",
            tasks=[demo_task],
        )
        return QuestGenerationResult(user_id=req.user_id, generated=[quest])

    def evaluate_task(self, req: TaskEvaluationRequest) -> TaskEvaluationResult:
        # Placeholder: replace with Gemini call + structured JSON parsing.
        return TaskEvaluationResult(
            attempt_id=req.attempt_id,
            status="pass",
            confidence=0.78,
            suggested_xp=150,
            reasoning="Proof indicates completion of the required focus block.",
            feedback="Nice work. Increase difficulty slightly next time.",
            fraud_flags=[],
        )
