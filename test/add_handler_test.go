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

func TestAdd(t *testing.T) {
	// 1. Ready data for asking
	newProduct := base.Product{
		ID:          1,
		Name:        "FIFA 2026",
		Price:       2499.99,
		Description: "Football game",
		Sale:        true,
		Quantity:    15,
	}
	jsonBody, _ := json.Marshal(newProduct)
	// 2. Creating a dummy HTTP request (Request)
	req, err := http.NewRequest("POST", "/add", bytes.NewBuffer(jsonBody))
	if err != nil {
		t.Fatal(err)
		return
	}
	// 3. Create a ResponseRecorder (ResponseWriter imitation)
	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(handlers.AddHandler)
	// 4.Calling the handler
	handler.ServeHTTP(rr, req)
	// 5. Check the status code (expect 201 Created)
	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusCreated)
		return
	}

	// 6. Checking the response body
	var returnedProduct base.Product
	if err := json.NewDecoder(rr.Body).Decode(&returnedProduct); err != nil {
		t.Fatalf("could not decode response: %v", err)
		return
	}

	// Check if the ID has been assigned and if the name matches
	if returnedProduct.ID == 0 {
		t.Error("expected product ID to be set, got 0")
		return
	}
	if returnedProduct.Name != newProduct.Name {
		t.Errorf("expected product name %v, got %v", newProduct.Name, returnedProduct.Name)
		return
	}
}
