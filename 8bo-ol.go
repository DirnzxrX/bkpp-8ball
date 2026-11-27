package main

import "fmt"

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

	fmt.Println("=== MAGIC 8-BALL ===")

	var seed int = 1

	for {
		fmt.Print("\nTanya (ketik 'keluar' atau Enter untuk berhenti): ")
		var tanya string

		n, err := fmt.Scanln(&tanya)

		if n == 0 || tanya == "keluar" {
			fmt.Println("Sampai jumpa!")
			break
		}

		seed += len(tanya)

		for err != nil {
			var sisa string
			n, err = fmt.Scanln(&sisa)
			if n == 0 {
				break
			}
			seed += len(sisa)
		}
		fmt.Println("Magic 8-Ball:", answers[seed%len(answers)])
	}
}
