package db

import (
	"banco/src/models"
	"encoding/json"
	"os"
	"path/filepath"
)

const dbDir = "db"
var dbFile = filepath.Join(dbDir, "accounts.json")

func InitDB() (map[string]*models.Account, error) {
	if _, err := os.Stat(dbDir); os.IsNotExist(err) {
		err := os.Mkdir(dbDir, 0755)
		if err != nil {
			return nil, err
		}
	}

	if _, err := os.Stat(dbFile); os.IsNotExist(err) {
		emptyAccounts := make(map[string]*models.Account)
		err = SaveDB(emptyAccounts)
		if err != nil {
			return nil, err
		}
		return emptyAccounts, nil
	}

	data, err := os.ReadFile(dbFile)
	if err != nil {
		return nil, err
	}

	var accounts map[string]*models.Account
	err = json.Unmarshal(data, &accounts)
	if err != nil {
		return nil, err
	}

	return accounts, nil
}

func SaveDB(accounts map[string]*models.Account) error {
	data, err := json.MarshalIndent(accounts, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(dbFile, data, 0644)
}
