# Codex Prompt 06: Dashboard

## Goal

Build the React dashboard for mediators and NGOs.

## Context

Use:
- `AGENTS.md`
- `docs/08-demo-script.md`
- `docs/05-broadcast-design.md`

## Implement

1. Dashboard shell with navigation.
2. Overview cards: reports, alerts, high-risk cases, broadcasts.
3. Incident map placeholder or Leaflet map.
4. Case detail with timeline and AI explanation.
5. Response box for mediator replies.
6. Broadcast center UI.
7. Broadcast approval and send controls.
8. Delivery status table.
9. Demo mode with mock data if backend is unavailable.


## Constraints

- Keep UI clean and demo-friendly.
- Do not show raw phone numbers or chat IDs.
- Make risk explanation visible.
- Broadcast approval state must be obvious.

## Done when

- `npm run build` passes.
- Dashboard can demonstrate the full MVP flow.
