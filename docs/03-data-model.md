# Data Model

## conversations

Stores an anonymous case thread.

Fields:
- id
- public_case_id
- status
- risk_level
- created_at
- updated_at

## channel_identities

Maps external channel identities to conversations.

Fields:
- id
- conversation_id
- channel
- external_user_hash
- reply_address_encrypted
- consent_to_contact
- created_at
- updated_at

## reports

Stores inbound community reports.

Fields:
- id
- conversation_id
- channel
- external_message_id
- original_text
- translated_text
- summary
- language
- category
- urgency
- created_at

## risk_assessments

Stores AI risk outputs.

Fields:
- id
- report_id
- conversation_id
- risk_score
- risk_level
- categories
- location_mentions
- actors_mentioned
- recommended_action
- safe_follow_up_question
- explanation
- created_at

## alerts

Stores routed alerts to responders.

Fields:
- id
- conversation_id
- risk_assessment_id
- assigned_responder_id
- status
- reason
- created_at
- updated_at

## response_messages

Stores replies from mediators and NGOs.

Fields:
- id
- conversation_id
- responder_id
- channel
- message
- delivery_status
- provider_message_id
- created_at

## broadcast_campaigns

Stores approved or draft safety broadcasts.

Fields:
- id
- title
- purpose
- target_region
- target_channels
- body
- voice_script
- language
- priority
- status
- created_by
- approved_by
- approved_at
- created_at
- updated_at

Status values:
- draft
- pending_approval
- approved
- sending
- sent
- cancelled
- failed

## broadcast_recipients

Stores intended recipients for a broadcast.

Fields:
- id
- broadcast_campaign_id
- channel
- recipient_hash
- reply_address_encrypted
- consent
- language
- region
- created_at

## broadcast_deliveries

Tracks delivery attempts.

Fields:
- id
- broadcast_campaign_id
- broadcast_recipient_id
- channel
- status
- provider_message_id
- error_message
- sent_at
- delivered_at
- created_at

## audit_logs

Stores sensitive actions.

Fields:
- id
- actor_type
- actor_id
- action
- resource_type
- resource_id
- metadata
- created_at
