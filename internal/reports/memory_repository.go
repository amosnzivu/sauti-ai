package reports

import (
	"context"
	"database/sql"
	"sort"
	"sync"
)

type MemoryRepository struct {
	mu      sync.Mutex
	reports map[string]Report
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{reports: map[string]Report{}}
}

func (r *MemoryRepository) Create(_ context.Context, report Report) (Report, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.reports[report.ID] = report
	return report, nil
}

func (r *MemoryRepository) FindByID(_ context.Context, id string) (Report, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	report, ok := r.reports[id]
	if !ok {
		return Report{}, sql.ErrNoRows
	}
	return report, nil
}

func (r *MemoryRepository) ListSummaries(_ context.Context) ([]ReportSummary, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	summaries := make([]ReportSummary, 0, len(r.reports))
	for _, report := range r.reports {
		summaries = append(summaries, ReportSummary{Report: report})
	}
	sort.Slice(summaries, func(i, j int) bool {
		return summaries[i].CreatedAt.After(summaries[j].CreatedAt)
	})
	return summaries, nil
}

type MemoryRiskAssessmentRepository struct {
	mu          sync.Mutex
	assessments map[string]RiskAssessment
}

func NewMemoryRiskAssessmentRepository() *MemoryRiskAssessmentRepository {
	return &MemoryRiskAssessmentRepository{assessments: map[string]RiskAssessment{}}
}

func (r *MemoryRiskAssessmentRepository) Create(_ context.Context, assessment RiskAssessment) (RiskAssessment, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.assessments[assessment.ID] = assessment
	return assessment, nil
}

func (r *MemoryRiskAssessmentRepository) FindLatestByConversationID(_ context.Context, conversationID string) (RiskAssessment, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var latest RiskAssessment
	for _, assessment := range r.assessments {
		if assessment.ConversationID != conversationID {
			continue
		}
		if latest.ID == "" || assessment.CreatedAt.After(latest.CreatedAt) {
			latest = assessment
		}
	}
	if latest.ID == "" {
		return RiskAssessment{}, sql.ErrNoRows
	}
	return latest, nil
}

type MemoryResponseMessageRepository struct {
	mu       sync.Mutex
	messages map[string][]ResponseMessage
}

func NewMemoryResponseMessageRepository() *MemoryResponseMessageRepository {
	return &MemoryResponseMessageRepository{messages: map[string][]ResponseMessage{}}
}

func (r *MemoryResponseMessageRepository) Create(_ context.Context, message ResponseMessage) (ResponseMessage, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.messages[message.ConversationID] = append(r.messages[message.ConversationID], message)
	return message, nil
}

func (r *MemoryResponseMessageRepository) ListByConversationID(_ context.Context, conversationID string) ([]ResponseMessage, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	messages := append([]ResponseMessage(nil), r.messages[conversationID]...)
	sort.Slice(messages, func(i, j int) bool {
		return messages[i].CreatedAt.Before(messages[j].CreatedAt)
	})
	return messages, nil
}
