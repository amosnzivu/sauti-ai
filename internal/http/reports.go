package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/andela/sauti-ai/internal/reports"
	"github.com/go-chi/chi/v5"
)

type ReportHandler struct {
	service *reports.Service
}

func NewReportHandler(service *reports.Service) *ReportHandler {
	return &ReportHandler{service: service}
}

func (h *ReportHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input reports.CreateReportInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	result, err := h.service.Create(r.Context(), input)
	if err != nil {
		switch err.Error() {
		case "text is required", "unsupported channel":
			writeError(w, http.StatusBadRequest, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, "could not create report")
		}
		return
	}

	writeJSON(w, http.StatusCreated, result)
}

func (h *ReportHandler) List(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.List(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list reports")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"reports": result})
}

func (h *ReportHandler) SendResponse(w http.ResponseWriter, r *http.Request) {
	var input reports.SendResponseInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	result, err := h.service.SendResponse(r.Context(), chi.URLParam(r, "id"), input)
	if err != nil {
		switch {
		case errors.Is(err, reports.ErrConversationNotFound):
			writeError(w, http.StatusNotFound, "conversation not found")
		case err.Error() == "message is required" || err.Error() == "unsupported channel" || err.Error() == "conversation is required":
			writeError(w, http.StatusBadRequest, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, "could not send response")
		}
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (h *ReportHandler) ListResponses(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.ListResponses(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list messages")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"messages": result})
}

func (h *ReportHandler) UpdateCaseWorkflow(w http.ResponseWriter, r *http.Request) {
	var input reports.UpdateCaseWorkflowInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	result, err := h.service.UpdateCaseWorkflow(r.Context(), chi.URLParam(r, "id"), input)
	if err != nil {
		switch {
		case errors.Is(err, reports.ErrConversationNotFound):
			writeError(w, http.StatusNotFound, "conversation not found")
		case err.Error() == "unsupported case status" || err.Error() == "progress must be between 0 and 100":
			writeError(w, http.StatusBadRequest, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, "could not update case")
		}
		return
	}
	writeJSON(w, http.StatusOK, result)
}
