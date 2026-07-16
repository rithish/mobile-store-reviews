package appstore

import (
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"math/big"
	"os"
	"strings"
	"time"
)

const appStoreConnectAudience = "appstoreconnect-v1"

func buildJWT(key *ecdsa.PrivateKey, issuerID, keyID string, now time.Time) (string, time.Time, error) {
	exp := now.Add(20 * time.Minute)

	header, err := json.Marshal(map[string]string{
		"alg": "ES256",
		"kid": keyID,
		"typ": "JWT",
	})
	if err != nil {
		return "", time.Time{}, fmt.Errorf("appstore: marshal jwt header: %w", err)
	}

	payload, err := json.Marshal(map[string]any{
		"iss": issuerID,
		"iat": now.Unix(),
		"exp": exp.Unix(),
		"aud": appStoreConnectAudience,
	})
	if err != nil {
		return "", time.Time{}, fmt.Errorf("appstore: marshal jwt payload: %w", err)
	}

	unsigned := encodeSegment(header) + "." + encodeSegment(payload)
	hash := sha256.Sum256([]byte(unsigned))

	r, s, err := ecdsa.Sign(rand.Reader, key, hash[:])
	if err != nil {
		return "", time.Time{}, fmt.Errorf("appstore: sign jwt: %w", err)
	}

	sig := encodeSegment(jwtSignatureBytes(r, s))
	return unsigned + "." + sig, exp, nil
}

func encodeSegment(data []byte) string {
	return strings.TrimRight(base64.URLEncoding.EncodeToString(data), "=")
}

func jwtSignatureBytes(r, s *big.Int) []byte {
	curveBits := r.BitLen()
	if s.BitLen() > curveBits {
		curveBits = s.BitLen()
	}
	size := (curveBits + 7) / 8
	if size < 32 {
		size = 32
	}
	out := make([]byte, size*2)
	r.FillBytes(out[:size])
	s.FillBytes(out[size:])
	return out
}

func loadPrivateKey(path string) (*ecdsa.PrivateKey, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("appstore: read private key: %w", err)
	}
	block, _ := pem.Decode(data)
	if block == nil {
		return nil, fmt.Errorf("appstore: decode private key pem")
	}

	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		key, err = x509.ParseECPrivateKey(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("appstore: parse private key: %w", err)
		}
	}

	ecKey, ok := key.(*ecdsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("appstore: private key is not ECDSA")
	}
	return ecKey, nil
}
