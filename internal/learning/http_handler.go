package learning

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/fn121/temanbelajar/internal/learning/generated/apigen"
)

// Pastikan Handler mengimplementasikan StrictServerInterface dari apigen
var _ apigen.StrictServerInterface = (*Handler)(nil)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	opts := apigen.StrictHTTPServerOptions{
		RequestErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			writeJSONError(w, http.StatusBadRequest, "invalid json body")
		},
		ResponseErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			writeJSONError(w, http.StatusInternalServerError, "internal server error")
		},
	}

	strictHandler := apigen.NewStrictHandlerWithOptions(h, nil, opts)
	apigen.HandlerFromMux(strictHandler, mux)
}

// GetNextQuestion mengimplementasikan GET /api/practice/next
func (h *Handler) GetNextQuestion(ctx context.Context, request apigen.GetNextQuestionRequestObject) (apigen.GetNextQuestionResponseObject, error) {
	q, err := h.svc.NextQuestion(ctx, request.Params.StudentId)
	if err != nil {
		if isBadRequestError(err) {
			return apigen.GetNextQuestion400JSONResponse{Error: err.Error()}, nil
		}
		return apigen.GetNextQuestion500JSONResponse{Error: "internal server error"}, nil
	}

	return apigen.GetNextQuestion200JSONResponse{
		TemplateId: string(q.TemplateID),
		KcId:       string(q.KCID),
		Seed:       int64(q.Seed),
		Prompt:     q.Prompt,
		Options:    q.Options,
	}, nil
}

// SubmitAnswer mengimplementasikan POST /api/practice/submit
func (h *Handler) SubmitAnswer(ctx context.Context, request apigen.SubmitAnswerRequestObject) (apigen.SubmitAnswerResponseObject, error) {
	if request.Body == nil {
		return apigen.SubmitAnswer400JSONResponse{Error: "invalid json body"}, nil
	}

	res, err := h.svc.SubmitAnswer(
		ctx,
		request.Body.StudentId,
		TemplateID(request.Body.TemplateId),
		Seed(request.Body.Seed),
		request.Body.Selected,
	)
	if err != nil {
		if isBadRequestError(err) {
			return apigen.SubmitAnswer400JSONResponse{Error: err.Error()}, nil
		}
		return apigen.SubmitAnswer500JSONResponse{Error: "internal server error"}, nil
	}

	return apigen.SubmitAnswer200JSONResponse{
		IsCorrect:     res.IsCorrect,
		CorrectAnswer: res.CorrectAnswer,
		Steps:         res.Steps,
		Mastery: apigen.MasteryState{
			StudentID:     res.Mastery.StudentID,
			KCID:          string(res.Mastery.KCID),
			Streak:        res.Mastery.Streak,
			Mastered:      res.Mastery.Mastered,
			TotalAttempts: res.Mastery.TotalAttempts,
		},
	}, nil
}

func isBadRequestError(err error) bool {
	return errors.Is(err, ErrEmptyStudentID) ||
		errors.Is(err, ErrEmptySelection) ||
		errors.Is(err, ErrInvalidSeed) ||
		errors.Is(err, ErrUnknownTemplate)
}

func writeJSONError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(apigen.ErrorResponse{Error: msg})
}
