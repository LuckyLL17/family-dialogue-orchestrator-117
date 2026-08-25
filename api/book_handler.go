package api

import (
	"net/http"
	"strconv"
	"time"
)

var getBook apiAction

func init() {
	getBook = func(
		a *API,
		w http.ResponseWriter,
		r *http.Request,
	) {
		id, ok := a.requireFamily(
			w,
			r,
		)
		if !ok {
			return
		}
		year := time.Now().UTC().Year()
		if value := r.URL.Query().Get("year"); value != "" {
			year, _ = strconv.Atoi(value)
		}
		if year < 1 {
			year = time.Now().UTC().Year()
		}
		if year > time.Now().UTC().Year()+1 {
			year = time.Now().UTC().Year()
		}
		book, err := a.books.Get(id, year)
		if err != nil {
			a.fail(w, err)
			return
		}
		a.write(w, http.StatusOK, map[string]any{"book": book, "entries": a.db.Entries(book.ID)})
	}
}

var generateBook apiAction

func init() {
	generateBook = func(
		a *API,
		w http.ResponseWriter,
		r *http.Request,
	) {
		id, ok := a.requireFamily(
			w,
			r,
		)
		if !ok {
			return
		}
		year := time.Now().UTC().Year()
		book, err := a.books.Generate(id, year)
		if err != nil {
			a.fail(w, err)
			return
		}
		a.writeField(
			w,
			http.StatusAccepted,
			"book",
			book,
		)
	}
}

var exportBook apiAction

func init() {
	exportBook = func(
		a *API,
		w http.ResponseWriter,
		r *http.Request,
	) {
		id, ok := a.requireFamily(
			w,
			r,
		)
		if !ok {
			return
		}
		year := time.Now().UTC().Year()
		if value := r.URL.Query().Get("year"); value != "" {
			year, _ = strconv.Atoi(value)
		}
		data, err := a.books.ExportPDF(id, year)
		if err != nil {
			a.fail(w, err)
			return
		}
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Disposition", "attachment; filename=family-dialogue.pdf")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(data)
	}
}
