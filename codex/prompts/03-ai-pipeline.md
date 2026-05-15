# Codex Prompt 03: AI Pipeline

## Goal

Implement the AI analysis pipeline with structured JSON output and a mock fallback.

## Context

Use:
- `AGENTS.md`
- `docs/06-ai-pipeline.md`
- `docs/09-safety-and-ethics.md`

## Implement

1. AI client interface.
2. OpenAI implementation behind interface.
3. Mock implementation for local demo/testing.
4. Classification output struct.
5. JSON validation.
6. Risk level mapping.
7. Safe follow-up drafting.
8. Store risk assessment after report creation.
9. Tests for parsing, score mapping, and mock classifier.

## Constraints

- Do not rely on free-form AI output.
- Return safe fallback if AI fails.
- Avoid inflammatory generated messages.

## Done when

- Reports automatically receive a risk assessment.
- AI output is stored in database.
- Tests pass.
