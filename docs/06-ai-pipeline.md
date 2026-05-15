# AI Pipeline

## Pipeline steps

1. Language detection.
2. Translation to English for analysis.
3. Report summarization.
4. Category classification.
5. Entity extraction.
6. Risk scoring.
7. Safe follow-up drafting.
8. Recommended action generation.
9. Related-report linking.
10. Optional broadcast draft generation.

## Categories

- rumor
- hate_speech
- resource_dispute
- rising_tension
- displacement_risk
- security_incident
- gender_based_violence
- mediation_request
- humanitarian_need
- misinformation

## Structured output

AI must return JSON. Validate before saving.

```json
{
  "language": "en",
  "translated_text": "...",
  "summary": "...",
  "categories": ["rumor"],
  "risk_score": 76,
  "urgency": "high",
  "location_mentions": ["..."],
  "actors_mentioned": ["..."],
  "recommended_action": "...",
  "safe_follow_up_question": "...",
  "explanation": "..."
}
```

## Safe response drafting

Drafts must be:

- short
- neutral
- safety-first
- de-escalatory
- non-accusatory

Bad:

```txt
Those people are dangerous. Stay ready.
```

Good:

```txt
Thank you for sharing. Please stay safe and avoid confrontation. Can you confirm the nearest landmark so trusted mediators can verify the report?
```

## Broadcast draft rules

Broadcast drafts must never name or blame a group unless verified by trusted human actors. Prefer verification and calm guidance.
