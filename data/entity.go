package data

import (
	"encoding/csv"
	"log"
	"os"
)

type User struct {
	ID    string
	Nome  string
	Curso string
}

func LoadData(data string) []User {
	file, err := os.Open(data)
	if err != nil {
		log.Fatalf("Erro ao abrir o arquivo: %v", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		log.Fatalf("Erro ao ler o arquivo CSV: %v", err)
	}

	var users []User
	for _, record := range records[1:] { // Ignorar o cabeçalho
		users = append(users, User{
			ID:    record[0],
			Nome:  record[1],
			Curso: record[2],
		})
	}

	return users
}
