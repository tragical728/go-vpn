package crypto

import (
	"crypto/cipher"
	"crypto/rand"
	"errors"

	"golang.org/x/crypto/chacha20poly1305"
)

type Cipher struct {
	aead cipher.AEAD
}

func New(key []byte) (*Cipher, error) {

	if len(key) != chacha20poly1305.KeySize {
		return nil, errors.New("invalid key size")
	}

	aead, err := chacha20poly1305.New(key)
	if err != nil {
		return nil, err
	}

	return &Cipher{
		aead: aead,
	}, nil
}

func RandomNonce() ([]byte, error) {

	nonce := make([]byte, chacha20poly1305.NonceSize)

	_, err := rand.Read(nonce)
	if err != nil {
		return nil, err
	}

	return nonce, nil
}

func (c *Cipher) Encrypt(nonce []byte, data []byte) []byte {

	return c.aead.Seal(nil, nonce, data, nil)

}

func (c *Cipher) Decrypt(nonce []byte, data []byte) ([]byte, error) {

	return c.aead.Open(nil, nonce, data, nil)

}
