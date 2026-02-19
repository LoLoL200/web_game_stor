package test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"web_game_store/handlers"
)

func TestItemHandler(t *testing.T) {
	// 1. Создаем запрос без параметра "id"
	req, err := http.NewRequest("GET", "/item", nil)
	if err != nil {
		t.Fatal(err)
	}

	// 2. Создаем ResponseRecorder (имитация записи ответа)
	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(handlers.ItemHandler)

	// 3. Вызываем обработчик
	handler.ServeHTTP(rr, req)

	// 4. Проверяем статус код (ожидаем 400 Bad Request)
	if status := rr.Code; status != http.StatusBadRequest {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusBadRequest)
	}

	// 5. Проверяем тело ответа на наличие сообщения об ошибке
	expected := "Missing 'id' parameter"
	if !strings.Contains(rr.Body.String(), expected) {
		t.Errorf("handler returned unexpected body: got %v want %v",
			rr.Body.String(), expected)
	}
}
