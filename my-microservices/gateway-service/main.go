package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
)

// The structure we expect to receive from the Quote Service
type QuoteResponse struct {
	Text   string `json:"quote"`
	Author string `json:"author"`
}

// The final structure we will send to the user
type GatewayResponse struct {
	Message string        `json:"message"`
	Data    QuoteResponse `json:"data"`
	Status  string        `json:"status"`
}

func gatewayHandler(w http.ResponseWriter, r *http.Request) {
	//Request to internal quote server
	resp, err := http.Get("http://localhost:8081/api/quote")
	if err != nil {
		http.Error(w, "Failed to reach Quote Service", http.StatusServiceUnavailable)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var quote QuoteResponse
	json.Unmarshal(body, &quote)

	finalResponse := GatewayResponse{
		Message: "Welcome to the API Gateway!",
		Data:    quote,
		Status:  "Success",
	}

	// Provide response to user
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(finalResponse)

	log.Println("Gateway: Handled user request successfully")
}

func main() {
	http.HandleFunc("/", gatewayHandler)

	log.Println("Gateway Service running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}