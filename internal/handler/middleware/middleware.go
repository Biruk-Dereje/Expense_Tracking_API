package middleware

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"golang.org/x/crypto/chacha20poly1305"
)

type EncryptedPayload struct {
	CipherText string `json:"cipherText"`
	IV         string `json:"iv"`
	Tag        string `json:"tag"`
}

type CryptoMiddleware struct {
	key []byte
}

func NewCryptoMiddleware(key string) (*CryptoMiddleware, error) {
	decoded, err := base64.StdEncoding.DecodeString(key)
	if err != nil {
		return nil, fmt.Errorf("invalid base64 crypto key: %w", err)
	}

	if len(decoded) != chacha20poly1305.KeySize {
		return nil, fmt.Errorf("crypto key must be 32 bytes, got %d", len(decoded))
	}

	return &CryptoMiddleware{key: decoded}, nil
}

func (m *CryptoMiddleware) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("enable_encryption") != "enabled" {
			next.ServeHTTP(w, r)
			return
		}

		var req EncryptedPayload
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
			http.Error(w, `{"message":"invalid encrypted payload"}`, http.StatusBadRequest)
			return
		}

		if req.CipherText != "" {
			nonce, err := base64.StdEncoding.DecodeString(req.IV)
			if err != nil {
				http.Error(w, "invalid iv", http.StatusBadRequest)
				return
			}
			ct, err := base64.StdEncoding.DecodeString(req.CipherText)
			if err != nil {
				http.Error(w, "invalid ciphertext", http.StatusBadRequest)
				return
			}
			tag, err := base64.StdEncoding.DecodeString(req.Tag)
			if err != nil {
				http.Error(w, "invalid tag", http.StatusBadRequest)
				return
			}

			aead, err := chacha20poly1305.New(m.key)
			if err != nil {
				http.Error(w, "encryption init failed", http.StatusInternalServerError)
				return
			}

			plaintext, err := aead.Open(nil, nonce, append(ct, tag...), nil)
			if err != nil {
				http.Error(w, `{"message":"decryption failed"}`, http.StatusUnauthorized)
				return
			}

			r.Body = io.NopCloser(bytes.NewReader(plaintext))
			r.ContentLength = int64(len(plaintext))
		}

		rec := &responseRecorder{
			ResponseWriter: w,
			body:           &bytes.Buffer{},
			status:         http.StatusOK,
		}

		next.ServeHTTP(rec, r)

		rawResponse := rec.body.Bytes()
		if len(rawResponse) == 0 {
			return
		}

		var resp interface{}
		if err := json.Unmarshal(rawResponse, &resp); err != nil {
			resp = string(rawResponse)
		}
		plain, _ := json.Marshal(resp)

		nonce := make([]byte, chacha20poly1305.NonceSize)
		if _, err := rand.Read(nonce); err != nil {
			http.Error(w, "failed to generate nonce", http.StatusInternalServerError)
			return
		}

		aead, err := chacha20poly1305.New(m.key)
		if err != nil {
			http.Error(w, "encryption init failed", http.StatusInternalServerError)
			return
		}

		sealed := aead.Seal(nil, nonce, plain, nil)
		tag := sealed[len(sealed)-aead.Overhead():]
		ct := sealed[:len(sealed)-aead.Overhead()]

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(rec.status)
		json.NewEncoder(w).Encode(EncryptedPayload{
			CipherText: base64.StdEncoding.EncodeToString(ct),
			IV:         base64.StdEncoding.EncodeToString(nonce),
			Tag:        base64.StdEncoding.EncodeToString(tag),
		})
	})
}

type responseRecorder struct {
	http.ResponseWriter
	body   *bytes.Buffer
	status int
}

func (r *responseRecorder) Write(b []byte) (int, error) {
	return r.body.Write(b)
}

func (r *responseRecorder) WriteHeader(statusCode int) {
	r.status = statusCode
}
