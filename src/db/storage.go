package db

import (
	"banco/src/models"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
)

const dbDir = "db"
var dbFile = filepath.Join(dbDir, "accounts.enc")
var chaveSecreta = []byte("banco-super-secreto-123456789012")

func encripta(dados []byte) ([]byte, error) {
	block, err := aes.NewCipher(chaveSecreta)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	cipher := gcm.Seal(nonce, nonce, dados, nil)
	return cipher, nil
}

func decripta(dados []byte) ([]byte, error) {
	block, err := aes.NewCipher(chaveSecreta)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	ns := gcm.NonceSize()
	if len(dados) < ns {
		return nil, err
	}
	nonce, cipher := dados[:ns], dados[ns:]
	plano, err := gcm.Open(nil, nonce, cipher, nil)
	if err != nil {
		return nil, err
	}
	return plano, nil
}

func InitDB() (map[string]*models.Account, error) {
	if _, err := os.Stat(dbDir); os.IsNotExist(err) {
		err := os.Mkdir(dbDir, 0755)
		if err != nil {
			return nil, err
		}
	}

	if _, err := os.Stat(dbFile); os.IsNotExist(err) {
		vazio := make(map[string]*models.Account)
		err = SaveDB(vazio)
		if err != nil {
			return nil, err
		}
		return vazio, nil
	}

	dadosEnc, err := os.ReadFile(dbFile)
	if err != nil {
		return nil, err
	}

	dados, err := decripta(dadosEnc)
	if err != nil {
		return make(map[string]*models.Account), nil
	}

	var contas map[string]*models.Account
	err = json.Unmarshal(dados, &contas)
	if err != nil {
		return nil, err
	}

	return contas, nil
}

func SaveDB(contas map[string]*models.Account) error {
	dados, err := json.MarshalIndent(contas, "", "  ")
	if err != nil {
		return err
	}

	dadosEnc, err := encripta(dados)
	if err != nil {
		return err
	}

	return os.WriteFile(dbFile, dadosEnc, 0644)
}

