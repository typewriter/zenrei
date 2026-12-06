// Command webapp serves Zenrei: the API under /v1 and the React frontend,
// which is embedded from frontend/dist (run `npm run build` in frontend/ first).
package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/aaaton/golem"
	"github.com/aaaton/golem/dicts/en"
	_ "github.com/mattn/go-sqlite3"
	"github.com/typewriter/zenrei/webapp/index"
)

func main() {
	addr := getenv("ZENREI_ADDR", ":8080")
	idx, err := index.Load(getenv("ZENREI_INDEX", "./zenrei.idx"))
	if err != nil {
		log.Fatal(err)
	}
	wordnet, err := sql.Open("sqlite3", "file:"+getenv("ZENREI_WORDNET", "./wnjpn.db")+"?mode=ro")
	if err != nil {
		log.Fatal(err)
	}
	lemmatizer, err := golem.New(en.New())
	if err != nil {
		log.Fatal(err)
	}
	static, err := newStatic()
	if err != nil {
		log.Fatal(err)
	}

	a := &api{idx: idx, wordnet: wordnet, lemmatizer: lemmatizer}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/search", a.search)
	mux.HandleFunc("GET /v1/suggest", a.suggest)
	mux.HandleFunc("GET /v1/counter", a.counter)
	mux.HandleFunc("GET /v1/synonym", a.synonym)
	mux.Handle("GET /", static)

	log.Printf("listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, cors(mux)))
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
