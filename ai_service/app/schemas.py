from __future__ import annotations

from datetime import datetime
from typing import Any, Dict, List, Optional

from pydantic import BaseModel, Field


class GoalInput(BaseModel):
    id: str
    title: str
    category: str
    target: str
    priority: int


class QuestGenerationRequest(BaseModel):
    user_id: str
    goals: List[GoalInput]
    level: int
    stats: Dict[str, int]
    history_summary: str = ""
    weaknesses: List[str] = []
    count: int = 3
    requested_at: Optional[datetime] = None
    additional_hints: Dict[str, str] = Field(default_factory=dict)


class TaskOutput(BaseModel):
    title: str
    description: str
    criteria: List[str]


class QuestOutput(BaseModel):
    type: str
    difficulty: int
    base_xp: int
    stat_focus: str
    description: str
    tasks: List[TaskOutput]


class QuestGenerationResult(BaseModel):
    user_id: str
    generated: List[QuestOutput]
    generated_at: Optional[datetime] = None


class TaskEvaluationRequest(BaseModel):
    attempt_id: str
    user_id: str
    quest_id: str
    task_id: str
    task: TaskOutput
    proof: str
    metrics: Optional[Dict[str, Any]] = None
    submitted_at: Optional[datetime] = None


class TaskEvaluationResult(BaseModel):
    attempt_id: str
    status: str
    confidence: float
    suggested_xp: int
    reasoning: str
    feedback: str
    fraud_flags: List[str] = []
    evaluated_at: Optional[datetime] = None
