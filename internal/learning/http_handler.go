package learning

import (
	"encoding/json"
	"errors"
	"net/http"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/practice/next", h.handleNext)
	mux.HandleFunc("POST /api/practice/submit", h.handleSubmit)
}

type submitRequest struct {
	StudentID  string     `json:"student_id"`
	TemplateID TemplateID `json:"template_id"`
	Seed       Seed       `json:"seed"`
	Selected   string     `json:"selected"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func (h *Handler) handleNext(w http.ResponseWriter, r *http.Request) {
	studentID := r.URL.Query().Get("student_id")
	q, err := h.svc.NextQuestion(r.Context(), studentID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, q)
}

func (h *Handler) handleSubmit(w http.ResponseWriter, r *http.Request) {
	var req submitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid json body"})
		return
	}

	res, err := h.svc.SubmitAnswer(r.Context(), req.StudentID, req.TemplateID, req.Seed, req.Selected)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrEmptyStudentID),
		errors.Is(err, ErrEmptySelection),
		errors.Is(err, ErrInvalidSeed),
		errors.Is(err, ErrUnknownTemplate):
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
	default:
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal server error"})
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}