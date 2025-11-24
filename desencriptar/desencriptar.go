package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
)

var ALPHABET = []rune("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnñopqrstuvwxyz0123456789 ,.!?!¡\n")

func generateDynamicAlphabet(key string) []rune {
	rand.Seed(hashKey(key))
	runes := make([]rune, len(ALPHABET))
	copy(runes, ALPHABET)
	rand.Shuffle(len(runes), func(i, j int) {
		runes[i], runes[j] = runes[j], runes[i]
	})
	return runes
}

func hashKey(key string) int64 {
	sum := int64(0)
	for _, ch := range key {
		sum += int64(ch)
	}
	return sum
}

func messageToValues(message string, alphabet []rune) []int {
	values := []int{}
	for _, ch := range message {
		for i, r := range alphabet {
			if ch == r {
				values = append(values, i)
				break
			}
		}
	}
	return values
}

func valuesToMessage(values []int, alphabet []rune) string {
	var builder strings.Builder
	for _, v := range values {
		builder.WriteRune(alphabet[v])
	}
	return builder.String()
}

func decipherValues(values []int, key string, length int) []int {
	keyDigits := make([]int, len(key))
	for i, k := range key {
		keyDigits[i], _ = strconv.Atoi(string(k))
	}
	originals := []int{}
	for i, val := range values {
		d := keyDigits[i%len(keyDigits)]
		o := (val - d - i + length) % length
		originals = append(originals, o)
	}
	return originals
}

func removePiNoise(message string, piDigits string) string {
	if !strings.HasPrefix(message, "PI:") {
		return message
	}
	message = message[3:]
	var builder strings.Builder
	idx, piIndex := 0, 0
	for idx < len(message) && piIndex < len(piDigits) {
		skip, _ := strconv.Atoi(string(piDigits[piIndex]))
		piIndex++
		for i := 0; i < skip && idx < len(message); i++ {
			builder.WriteByte(message[idx])
			idx++
		}
		idx++ // Saltar el carácter aleatorio (ruido)
	}
	return builder.String()
}

func decipherMessage(cipheredMessage, key string) string {
	piDigits := "14159265358979323846264338327950288419716939937510"
	cleaned := removePiNoise(cipheredMessage, piDigits)
	alphabet := generateDynamicAlphabet(key)
	values := messageToValues(cleaned, alphabet)
	originals := decipherValues(values, key, len(alphabet))
	return valuesToMessage(originals, alphabet)
}

func handleDecrypt(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido. Usa POST.", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Mensaje string `json:"mensaje"`
		Clave   string `json:"clave"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Error al leer el cuerpo JSON", http.StatusBadRequest)
		return
	}

	// Logs útiles para depurar
	fmt.Println("📥 Mensaje recibido:", req.Mensaje)
	fmt.Println("🔑 Clave recibida:", req.Clave)

	resultado := decipherMessage(req.Mensaje, req.Clave)

	fmt.Println("🔓 Mensaje desencriptado:", resultado)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"mensaje_descifrado": resultado,
	})
}

func main() {
	http.HandleFunc("/desencriptar", handleDecrypt)
	fmt.Println("🟢 Servidor de desencriptado en http://localhost:8080/desencriptar")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
