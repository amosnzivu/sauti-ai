package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/andela/sauti-ai/internal/broadcast"
	"github.com/go-chi/chi/v5"
)

type BroadcastHandler struct {
	service *broadcast.Service
}

func NewBroadcastHandler(service *broadcast.Service) *BroadcastHandler {
	return &BroadcastHandler{service: service}
}

func (h *BroadcastHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input broadcast.CreateCampaignInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	result, err := h.service.Create(r.Context(), input)
	if err != nil {
		if errors.Is(err, broadcast.ErrValidation) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "could not create broadcast")
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (h *BroadcastHandler) Approve(w http.ResponseWriter, r *http.Request) {
	var input broadcast.ApproveInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	result, err := h.service.Approve(r.Context(), chi.URLParam(r, "id"), input)
	if err != nil {
		if errors.Is(err, broadcast.ErrValidation) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if errors.Is(err, broadcast.ErrNotFound) {
			writeError(w, http.StatusNotFound, "broadcast not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "could not approve broadcast")
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *BroadcastHandler) Send(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.Send(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		if errors.Is(err, broadcast.ErrUnapprovedBroadcast) {
			writeError(w, http.StatusConflict, err.Error())
			return
		}
		if errors.Is(err, broadcast.ErrNotFound) {
			writeError(w, http.StatusNotFound, "broadcast not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "could not send broadcast")
		return
	}
	writeJSON(w, http.StatusAccepted, result)
}

func (h *BroadcastHandler) Deliveries(w http.ResponseWriter, r *http.Request) {
	deliveries, err := h.service.ListDeliveries(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list deliveries")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deliveries": deliveries})
}

func (h *BroadcastHandler) RegisterMember(w http.ResponseWriter, r *http.Request) {
	var input broadcast.CreateMemberInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	result, err := h.service.RegisterMember(r.Context(), input)
	if err != nil {
		if errors.Is(err, broadcast.ErrValidation) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "could not register member")
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (h *BroadcastHandler) Members(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.ListMembers(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list members")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"members": result})
}
