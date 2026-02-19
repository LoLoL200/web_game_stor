package test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"web_game_store/base"
	"web_game_store/handlers"
)

func resetProducts() {
	base.Products = []base.Product{}
}

func TestHandlers_TableDriven(t *testing.T) {

	resetProducts()

	tests := []struct {
		name           string
		method         string
		url            string
		body           interface{}
		expectedStatus int
		expectedCount  int
	}{
		{
			name:           "Create product",
			method:         http.MethodPost,
			url:            "/add",
			body:           base.Product{Name: "Game 1", Price: 50, Sale: false},
			expectedStatus: http.StatusCreated,
			expectedCount:  1,
		},
		{
			name:           "List products",
			method:         http.MethodGet,
			url:            "/list",
			body:           nil,
			expectedStatus: http.StatusOK,
			expectedCount:  1,
		},
		{
			name:           "Get product by ID",
			method:         http.MethodGet,
			url:            "/item?id=1",
			body:           nil,
			expectedStatus: http.StatusOK,
			expectedCount:  1,
		},
		{
			name:           "Get product with invalid ID",
			method:         http.MethodGet,
			url:            "/item?id=abc",
			body:           nil,
			expectedStatus: http.StatusBadRequest,
			expectedCount:  1,
		},
		{
			name:           "Get product not found",
			method:         http.MethodGet,
			url:            "/item?id=999",
			body:           nil,
			expectedStatus: http.StatusNotFound,
			expectedCount:  1,
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			var bodyBytes []byte
			if tt.body != nil {
				bodyBytes, _ = json.Marshal(tt.body)
			}

			req := httptest.NewRequest(tt.method, tt.url, bytes.NewBuffer(bodyBytes))
			rec := httptest.NewRecorder()

			switch tt.url {
			case "/add":
				handlers.AddHandler(rec, req)
			case "/list":
				handlers.ListHandler(rec, req)
			default:
				handlers.ItemHandler(rec, req)
			}

			if rec.Code != tt.expectedStatus {
				t.Fatalf("expected status %d, got %d", tt.expectedStatus, rec.Code)
			}

			if len(base.Products) != tt.expectedCount {
				t.Fatalf("expected %d products, got %d", tt.expectedCount, len(base.Products))
			}
		})
	}
}
