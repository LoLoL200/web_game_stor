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
	for _, products := range product {
		if products.ID == id {
			jsonData, err := json.Marshal(products)
			if err != nil {
				http.Error(write, "Internal Error", http.StatusInternalServerError)
				return
			}
			write.Header().Set("Content-Type", "application/json")
			write.WriteHeader(http.StatusOK)
			write.Write(jsonData)
			return
		}
	}
	http.Error(write, "Not found", http.StatusNotFound)
}
