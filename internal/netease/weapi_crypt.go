package netease

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"math/big"
	"net/url"
)

// The weapi encrypts what it posts as the website does: the data twice with
// AES, a key of this call's, and that key with RSA.

func weapiEncrypt(data map[string]any) (url.Values, error) {
	plain, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	key := make([]byte, 16)
	for i := range key {
		n, err := rand.Int(rand.Reader, big.NewInt(62))
		if err != nil {
			return nil, err
		}
		key[i] = alphabet[n.Int64()]
	}
	return weapiEncryptKey(plain, key)
}

func weapiEncryptKey(plain, key []byte) (url.Values, error) {
	encrypt := func(text, key []byte) (string, error) {
		block, err := aes.NewCipher(key)
		if err != nil {
			return "", err
		}
		pad := aes.BlockSize - len(text)%aes.BlockSize
		padded := append(append([]byte(nil), text...), make([]byte, pad)...)
		for i := len(text); i < len(padded); i++ {
			padded[i] = byte(pad)
		}
		cipher.NewCBCEncrypter(block, []byte("0102030405060708")).CryptBlocks(padded, padded)
		return base64.StdEncoding.EncodeToString(padded), nil
	}
	first, err := encrypt(plain, []byte("0CoJUm6Qyw8W8jud"))
	if err != nil {
		return nil, err
	}
	params, err := encrypt([]byte(first), key)
	if err != nil {
		return nil, err
	}
	block, _ := pem.Decode([]byte(weapiPublicKey))
	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	rsaKey := pub.(*rsa.PublicKey)
	reversed := append([]byte(nil), key...)
	for i, j := 0, len(reversed)-1; i < j; i, j = i+1, j-1 {
		reversed[i], reversed[j] = reversed[j], reversed[i]
	}
	n := new(big.Int).Exp(new(big.Int).SetBytes(reversed), big.NewInt(int64(rsaKey.E)), rsaKey.N)
	return url.Values{"params": {params}, "encSecKey": {fmt.Sprintf("%0256x", n)}}, nil
}

const weapiPublicKey = `-----BEGIN PUBLIC KEY-----
MIGfMA0GCSqGSIb3DQEBAQUAA4GNADCBiQKBgQDgtQn2JZ34ZC28NWYpAUd98iZ37BUrX/aKzmFbt7clFSs6sXqHauqKWqdtLkF2KexO40H1YTX8z2lSg
BBOAxLsvaklV8k4cBFK9snQXE9/DDaFt6Rr7iVZMldczhC0JNgTz+SHXT6CBHuX3e9SdB1Ua44oncaTWz7OBGLbCiK45wIDAQAB
-----END PUBLIC KEY-----`
