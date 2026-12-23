package learning_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/fn121/temanbelajar/internal/learning"
)

func TestHTTP_NextAndSubmitFlow(t *testing.T) {
	svc := learning.NewService(newSafeMemStore())
	h := learning.NewHandler(svc)

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	// 1. Missing student_id -> 400
	reqBad := httptest.NewRequest(http.MethodGet, "/api/practice/next", nil)
	recBad := httptest.NewRecorder()
	mux.ServeHTTP(recBad, reqBad)
	if recBad.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", recBad.Code)
	}

	// 2. Get next question
	reqNext := httptest.NewRequest(http.MethodGet, "/api/practice/next?student_id=s1", nil)
	recNext := httptest.NewRecorder()
	mux.ServeHTTP(recNext, reqNext)
	if recNext.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recNext.Code, recNext.Body.String())
	}

	var q learning.QuestionDTO
	if err := json.Unmarshal(recNext.Body.Bytes(), &q); err != nil {
		t.Fatalf("unmarshal question: %v", err)
	}
	if q.Seed == 0 || len(q.Options) != 4 {
		t.Fatalf("invalid question payload: %+v", q)
	}

	// 3. Submit correct answer derived deterministically from seed
	gen, err := learning.GenerateQuestion(q.TemplateID, q.Seed)
	if err != nil {
		t.Fatalf("generate question: %v", err)
	}

	body, _ := json.Marshal(map[string]any{
		"student_id":  "s1",
		"template_id": q.TemplateID,
		"seed":        q.Seed,
		"selected":    gen.Answer,
	})
	reqSub := httptest.NewRequest(http.MethodPost, "/api/practice/submit", bytes.NewReader(body))
	recSub := httptest.NewRecorder()
	mux.ServeHTTP(recSub, reqSub)
	if recSub.Code != http.StatusOK {
		t.Fatalf("expected 200 on submit, got %d: %s", recSub.Code, recSub.Body.String())
	}

	var res learning.SubmitResult
	if err := json.Unmarshal(recSub.Body.Bytes(), &res); err != nil {
		t.Fatalf("unmarshal submit result: %v", err)
	}
	if !res.IsCorrect || res.Mastery.Streak != 1 {
		t.Fatalf("unexpected submit result: %+v", res)
	}
}