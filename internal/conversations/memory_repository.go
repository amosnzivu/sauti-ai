package conversations

import (
	"context"
	"sync"
)

type MemoryRepository struct {
	mu             sync.Mutex
	conversations  map[string]Conversation
	identityToConv map[string]string
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		conversations:  map[string]Conversation{},
		identityToConv: map[string]string{},
	}
}

func (r *MemoryRepository) Create(_ context.Context, c Conversation) (Conversation, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.conversations[c.ID] = c
	return c, nil
}

func (r *MemoryRepository) FindByID(_ context.Context, id string) (Conversation, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	conversation, ok := r.conversations[id]
	if !ok {
		return Conversation{}, ErrNotFound
	}
	return conversation, nil
}

func (r *MemoryRepository) UpdateWorkflow(_ context.Context, conversation Conversation) (Conversation, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	current, ok := r.conversations[conversation.ID]
	if !ok {
		return Conversation{}, ErrNotFound
	}
	current.Status = conversation.Status
	current.AssignedTeam = conversation.AssignedTeam
	current.Progress = conversation.Progress
	current.ResolutionNote = conversation.ResolutionNote
	current.UpdatedAt = conversation.UpdatedAt
	r.conversations[conversation.ID] = current
	return current, nil
}

func (r *MemoryRepository) FindByChannelIdentity(_ context.Context, channel, externalUserID string) (Conversation, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	id, ok := r.identityToConv[channel+":"+HashExternalUserID(channel, externalUserID)]
	if !ok {
		return Conversation{}, ErrNotFound
	}
	return r.conversations[id], nil
}

func (r *MemoryRepository) LinkChannelIdentity(_ context.Context, identity ChannelIdentity) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.identityToConv[identity.Channel+":"+identity.ExternalUserHash] = identity.ConversationID
	return nil
}
