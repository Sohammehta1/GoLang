package main

import (
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
)

type Quote struct {
	Text   string `json:"quote"`
	Author string `json:"author"`
}

// A small hardcoded database of quotes (you could easily load your quotes.json here!)
var quotes = []Quote{
	{"“The world as we have created it is a process of our thinking. It cannot be changed without changing our thinking.”", "Albert Einstein"},
	{"“It is our choices, Harry, that show what we truly are, far more than our abilities.”", "J.K. Rowling"},
	{"“There are only two ways to live your life. One is as though nothing is a miracle. The other is as though everything is a miracle.”", "Albert Einstein"},
	{"“The person, be it gentleman or lady, who has not pleasure in a good novel, must be intolerably stupid.”", "Jane Austen"},
	{"“Imperfection is beauty, madness is genius and it's better to be absolutely ridiculous than absolutely boring.”", "Marilyn Monroe"},
	{"“Try not to become a man of success. Rather become a man of value.”", "Albert Einstein"},
	{"“It is better to be hated for what you are than to be loved for what you are not.”", "André Gide"},
	{"“I have not failed. I've just found 10,000 ways that won't work.”", "Thomas A. Edison"},
	{"“A woman is like a tea bag; you never know how strong it is until it's in hot water.”", "Eleanor Roosevelt"},
	{"“A day without sunshine is like, you know, night.”", "Steve Martin"},
}

func quoteHandler(w http.ResponseWriter, r *http.Request) {
	randomQuote := quotes[rand.Intn(len(quotes))]

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(randomQuote)

	log.Println("Quote Service: Served a quote")
}

func main() {
	http.HandleFunc("/api/quote", quoteHandler)

	log.Println("Quote Service running on http://localhost:8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}
