package main

import (
	"html/template"
	"log"
	"net/http"
)


type PageData struct {
	Pertanyaan string
	Jawaban    string
}

func main() {
	var answers = []string{
		"Pasti iya!",
		"Tentu saja.",
		"Kemungkinan besar iya.",
		"Coba tanya lagi nanti.",
		"Lebih baik rahasia dulu.",
		"Sulit diprediksi saat ini.",
		"Jangan terlalu berharap.",
		"Jawabanku adalah tidak.",
		"Sepertinya tidak bagus.",
		"Sangat meragukan.",
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		data := PageData{}

		if r.Method == http.MethodPost {
			pertanyaan := r.FormValue("pertanyaan")
			if pertanyaan != "" {
				data.Pertanyaan = pertanyaan
				
				seed := len(pertanyaan)
				data.Jawaban = answers[seed%len(answers)]
			}
		}

		tmpl, err := template.ParseFiles("index.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		
		tmpl.Execute(w, data)
	})

	log.Println("Server berjalan! Buka http://localhost:8080 di browser.")
	http.ListenAndServe(":8080", nil)
}