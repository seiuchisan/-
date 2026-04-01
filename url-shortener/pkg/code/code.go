package code

import "crypto/rand"

const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_"
const length = 10

// Generate создаёт случайный короткий код длиной 10 символов.
func Generate() (string, error) {
	buf := make([]byte, length)
	for i := 0; i < length; i++ {
		b := make([]byte, 1)
		if _, err := rand.Read(b); err != nil {
			return "", err
		}
		buf[i] = alphabet[int(b[0])%len(alphabet)]
	}
	return string(buf), nil
}

// Valid проверяет длину кода и допустимые символы.
func Valid(s string) bool {
	if len(s) != length {
		return false
	}
	for _, ch := range s {
		ok := false
		for _, a := range alphabet {
			if ch == a {
				ok = true
				break
			}
		}
		if !ok {
			return false
		}
	}
	return true
}
