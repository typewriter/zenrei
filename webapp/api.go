package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/aaaton/golem"
	"github.com/typewriter/zenrei/webapp/index"
)

// The responses are a public API (see README.md) and must stay as the former
// echo-based server wrote them: Go's default JSON encoding of these types,
// a trailing newline, and null for empty results.

type api struct {
	idx        *index.Index
	wordnet    *sql.DB
	lemmatizer *golem.Lemmatizer
}

type Synonym struct {
	Synset string
	Lang   string
	Name   string
}

// GET /v1/search?q=a,b: up to 101 uses per comma-separated prefix (case sensitive).
func (a *api) search(w http.ResponseWriter, r *http.Request) {
	results := make(map[string][]index.Name)
	for _, q := range strings.Split(r.URL.Query().Get("q"), ",") {
		results[q] = a.idx.Search(q, 101)
	}
	writeJSON(w, r, results)
}

// GET /v1/suggest?q=prefix: the 50 most used names with the prefix (case insensitive).
func (a *api) suggest(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, r, a.idx.Suggest(r.URL.Query().Get("q"), 50))
}

// GET /v1/counter?q=a,b: counts of the comma-separated names (exact match).
func (a *api) counter(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, r, a.idx.Counter(strings.Split(r.URL.Query().Get("q"), ",")))
}

// GET /v1/synonym?q=word: WordNet synonyms of the word's lemma.
func (a *api) synonym(w http.ResponseWriter, r *http.Request) {
	lemma := a.lemmatizer.Lemma(r.URL.Query().Get("q"))
	rows, err := a.wordnet.QueryContext(r.Context(), `
		select s2.synset, w2.lang, w2.lemma
		from word
		inner join sense on sense.wordid = word.wordid
		inner join sense s2 on s2.synset = sense.synset
		inner join word w2 on w2.wordid = s2.wordid
		where word.lemma = ?`, lemma)
	if err != nil {
		log.Printf("synonym %q: %v", lemma, err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	var synsets []Synonym
	for rows.Next() {
		var s Synonym
		if err := rows.Scan(&s.Synset, &s.Lang, &s.Name); err != nil {
			log.Printf("synonym %q: %v", lemma, err)
			continue
		}
		synsets = append(synsets, s)
	}
	writeJSON(w, r, synsets)
}

func writeJSON(w http.ResponseWriter, r *http.Request, v any) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	if _, pretty := r.URL.Query()["pretty"]; pretty {
		enc.SetIndent("", "  ")
	}
	if err := enc.Encode(v); err != nil {
		log.Print(err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	writeCompressed(w, r, buf.Bytes())
}

// cors answers like echo's default CORS middleware did: any origin may read
// the responses, and preflight requests get 204.
func cors(next http.Handler) http.Handler {
	const methods = "GET,HEAD,PUT,PATCH,POST,DELETE"
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Add("Vary", "Origin")
		h.Set("Access-Control-Allow-Origin", "*")
		if r.Method != http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}
		h.Add("Vary", "Access-Control-Request-Method")
		h.Add("Vary", "Access-Control-Request-Headers")
		h.Set("Access-Control-Allow-Methods", methods)
		if rh := r.Header.Get("Access-Control-Request-Headers"); rh != "" {
			h.Set("Access-Control-Allow-Headers", rh)
		}
		w.WriteHeader(http.StatusNoContent)
	})
}
