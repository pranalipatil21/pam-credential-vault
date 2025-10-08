package vault

import (
	"encoding/json"
	"errors"
	"os"
)

type Credential struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Password string `json:"password"` // encrypted
	Host     string `json:"host"`
}

const filePath = "data/credentials.json"

func LoadVault() ([]Credential, error) {
	file, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return []Credential{}, nil
		}
		return nil, err
	}

	var creds []Credential
	if err := json.Unmarshal(file, &creds); err != nil {
		return nil, err
	}
	return creds, nil
}

func SaveVault(creds []Credential) error {
	data, _ := json.MarshalIndent(creds, "", "  ")
	return os.WriteFile(filePath, data, 0644)
}

func AddCredential(newCred Credential) error {
	creds, _ := LoadVault()

	encPass, err := Encrypt(newCred.Password)
	if err != nil {
		return err
	}
	newCred.Password = encPass
	creds = append(creds, newCred)

	return SaveVault(creds)
}

func GetCredential(id string) (Credential, error) {
	creds, _ := LoadVault()
	for _, c := range creds {
		if c.ID == id {
			decPass, _ := Decrypt(c.Password)
			c.Password = decPass
			return c, nil
		}
	}
	return Credential{}, errors.New("credential not found")
}
