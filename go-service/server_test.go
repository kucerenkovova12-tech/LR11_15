package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestAPI() http.Handler {
	return (&api{catalog: newCourseCatalog()}).routes()
}

func send(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestCourseLifecycle(t *testing.T) {
	h := newTestAPI()
	rec := send(t, h, http.MethodPost, "/courses", `{"title":"Основы Go","teacher":"Иванов","price":199.5,"tags":["go"]}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("создание: %d %s", rec.Code, rec.Body)
	}
	var created Course
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil || created.ID != 1 {
		t.Fatalf("ответ на создание: %s (%v)", rec.Body, err)
	}
	cases := map[string]int{"/courses/1": http.StatusOK, "/courses/7": http.StatusNotFound, "/courses/x": http.StatusBadRequest}
	for path, want := range cases {
		if got := send(t, h, http.MethodGet, path, "").Code; got != want {
			t.Errorf("GET %s: ждали %d, получили %d", path, want, got)
		}
	}
}

func TestCourseValidation(t *testing.T) {
	h := newTestAPI()
	for _, body := range []string{
		`{"title":"G","teacher":"Иванов","price":10}`,
		`{"title":"Основы Go","teacher":"Иванов","price":0}`,
		`{"title":"Основы Go","price":10}`,
		`{`,
	} {
		if rec := send(t, h, http.MethodPost, "/courses", body); rec.Code != http.StatusUnprocessableEntity {
			t.Errorf("%s: ждали 422, получили %d", body, rec.Code)
		}
	}
}

func TestSummarize(t *testing.T) {
	got := summarize(OrderRequest{Customer: "c1", Lines: []OrderLine{
		{Name: "a", Price: 10, Qty: 2}, {Name: "b", Price: 5, Qty: 1},
		{Name: "c", Price: 1, Qty: 1}, {Name: "d", Price: 100, Qty: 1},
	}})
	if got.Total != 126 || got.ItemCount != 5 || len(got.Top) != topLines || got.Top[0].Name != "d" {
		t.Fatalf("неверный итог: %+v", got)
	}
}

func TestAnalyzeEndpoint(t *testing.T) {
	h := newTestAPI()
	if rec := send(t, h, http.MethodPost, "/analyze", `{"customer":"c1","lines":[{"name":"a","price":10,"qty":2}]}`); rec.Code != http.StatusOK {
		t.Fatalf("analyze: %d %s", rec.Code, rec.Body)
	}
	if rec := send(t, h, http.MethodPost, "/analyze", `{"customer":"c1","lines":[]}`); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("пустой заказ: %d", rec.Code)
	}
}

func TestDocsServed(t *testing.T) {
	h := newTestAPI()
	if rec := send(t, h, http.MethodGet, "/openapi.yaml", ""); rec.Code != http.StatusOK || !strings.HasPrefix(rec.Body.String(), "openapi:") {
		t.Fatalf("openapi.yaml: %d", rec.Code)
	}
}
