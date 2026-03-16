package data

import (
	"encoding/csv"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"
)

func CriarAlunos() {
	// Lista de nomes e cursos
	nomes := []string{
		"Ana", "Bruno", "Carlos", "Daniela", "Eduardo", "Fernanda", "Gabriel", "Helena", "Igor", "Juliana",
		"Karla", "Lucas", "Mariana", "Nicolas", "Olivia", "Paulo", "Quintino", "Rafaela", "Sofia", "Tiago",
		"Ursula", "Victor", "Wesley", "Ximena", "Yuri", "Zuleica", "Amanda", "Ricardo", "Patrícia", "Felipe",
		"Camila", "André", "Larissa", "Rodrigo", "Vanessa", "Thiago", "Beatriz", "Marcelo", "Cláudia", "João",
		"Renata", "Gustavo", "Priscila", "Leandro", "Tatiane", "Rafael", "Simone", "Fábio", "Letícia", "Adriana",
		"Alberto", "Bianca", "Cecília", "Denis", "Elisa", "Flávio", "Giovana", "Hugo", "Isabela", "Júlio",
		"Karen", "Leonardo", "Milena", "Natália", "Otávio", "Patrícia", "Rogério", "Sabrina", "Tadeu", "Vera",
		"William", "Xavier", "Yasmin", "Zeca",
	}
	cursos := []string{
		"Engenharia", "Medicina", "Direito", "Arquitetura",
	}

	// Solicitar o nome do arquivo
	var nomeArquivo string
	fmt.Print("Digite o nome do arquivo (exemplo: alunos-500.csv): ")
	fmt.Scanln(&nomeArquivo)

	// Extrair a quantidade de registros do nome do arquivo
	quantidadeStr := strings.TrimSuffix(strings.TrimPrefix(nomeArquivo, "alunos-"), ".csv")
	quantidade, err := strconv.Atoi(quantidadeStr)
	if err != nil {
		fmt.Println("Erro ao extrair a quantidade de registros do nome do arquivo:", err)
		return
	}

	// Abrir o arquivo para escrita
	arquivo, err := os.Create("data/" + nomeArquivo)
	if err != nil {
		fmt.Println("Erro ao criar o arquivo:", err)
		return
	}
	defer arquivo.Close()

	// Criar o writer CSV
	writer := csv.NewWriter(arquivo)
	defer writer.Flush()

	// Escrever o cabeçalho
	header := []string{"ID", "Nome", "Curso"}
	if err := writer.Write(header); err != nil {
		fmt.Println("Erro ao escrever o cabeçalho:", err)
		return
	}

	// Gerar registros aleatórios
	rand.Seed(time.Now().UnixNano())

	for i := 1; i <= quantidade; i++ {
		id := strconv.Itoa(i)
		nome := nomes[rand.Intn(len(nomes))]
		curso := cursos[rand.Intn(len(cursos))]
		record := []string{id, nome, curso}
		if err := writer.Write(record); err != nil {
			fmt.Println("Erro ao escrever o registro:", err)
			return
		}
	}

	fmt.Printf("Arquivo '%s' criado com sucesso com %d registros!\n", nomeArquivo, quantidade)
}
