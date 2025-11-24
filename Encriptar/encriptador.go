// go_encrypt_client.go

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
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

func cipherValues(values []int, key string, length int) []int {
	keyDigits := make([]int, len(key))
	for i, k := range key {
		keyDigits[i], _ = strconv.Atoi(string(k))
	}
	ciphers := []int{}
	for i, val := range values {
		d := keyDigits[i%len(keyDigits)]
		c := (val + d + i) % length
		ciphers = append(ciphers, c)
	}
	return ciphers
}

func insertPiNoise(message string, piDigits string) string {
	var builder strings.Builder
	builder.WriteString("PI:")
	idx, piIndex := 0, 0
	for idx < len(message) && piIndex < len(piDigits) {
		skip, _ := strconv.Atoi(string(piDigits[piIndex]))
		piIndex++
		for i := 0; i < skip && idx < len(message); i++ {
			builder.WriteByte(message[idx])
			idx++
		}
		if idx < len(message) {
			builder.WriteByte(byte(rand.Intn(170-35) + 35))
		}
	}
	return builder.String()
}

func cipherMessage(message, key string) string {
	alphabet := generateDynamicAlphabet(key)
	values := messageToValues(message, alphabet)
	ciphers := cipherValues(values, key, len(alphabet))
	cipherText := valuesToMessage(ciphers, alphabet)
	piDigits := "14159265358979323846264338327950288419716939937510"
	return insertPiNoise(cipherText, piDigits)
}

func sendToServer(message, key string) {
	fmt.Println("📤 Enviando al servidor...")
	fmt.Println("Mensaje cifrado:", message)
	fmt.Println("Clave:", key)

	body, _ := json.Marshal(map[string]string{
		"mensaje": message,
		"clave":   key,
	})

	resp, err := http.Post("http://localhost:8080/desencriptar", "application/json", bytes.NewBuffer(body))
	if err != nil {
		fmt.Println("❌ Error al contactar el servidor:", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Println("❌ Error del servidor:", resp.Status)
		return
	}

	var response map[string]string
	err = json.NewDecoder(resp.Body).Decode(&response)
	if err != nil {
		fmt.Println("❌ Error al leer la respuesta:", err)
		return
	}

	fmt.Println("✅ Respuesta del servidor:", response["mensaje_descifrado"])
}

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Uso: go run go_encrypt_client.go \"mensaje\" \"clave\"")
		return
	}
	mensaje := os.Args[1]
	clave := os.Args[2]
	rand.Seed(time.Now().UnixNano())
	cifrado := cipherMessage(mensaje, clave)
	fmt.Println("🔐 Mensaje cifrado:", cifrado)
	sendToServer(cifrado, clave)
}