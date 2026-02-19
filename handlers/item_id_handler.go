package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"web_game_store/base"
)

func ItemHandler(write http.ResponseWriter, request *http.Request) {
	var product = base.Products

	//
	idStr := request.URL.Query().Get("id")
	//Check
	if idStr == "" {
		http.Error(write, "Missing 'id' parameter", http.StatusBadRequest)
		return
	}

	// Convert a string to an integer
	id, err := strconv.Atoi(idStr)
	// Check
	if err != nil {
		http.Error(write, "Invalid 'id' format, must be an integer", http.StatusBadRequest)
		return
	}

	// Cycle for searching by ID
	for _, p := range product {
		if p.ID == id {
			write.Header().Set("Content-Type", "application/json")
			write.WriteHeader(http.StatusOK)
			json.NewEncoder(write).Encode(p)
			return
		}
	}
	// Якщо цикл закінчився і нічого не знайдено
	http.Error(write, "Product not found", http.StatusNotFound)
}
