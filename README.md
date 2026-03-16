# ADS Primeira Avaliação

## Resumo
Este projeto foi desenvolvido como parte da disciplina de **Avaliação de Desenvolvimento de Sistemas (ADS)** na universidade. Ele implementa um sistema de busca em arquivos CSV contendo informações de alunos, utilizando dois métodos de busca: **linear** e **binária**. O objetivo é demonstrar o funcionamento de algoritmos de busca e manipulação de dados em arquivos.

## Endpoints Expostos

### 1. Busca Linear
- **Endpoint:** `GET /search/linear/{data}/{id}`
- **Descrição:** Realiza uma busca linear no arquivo especificado para encontrar o aluno com o ID fornecido.
- **Parâmetros:**
  - `{data}`: Nome do arquivo CSV (sem a extensão `.csv`, por exemplo, `alunos-500`).
  - `{id}`: ID do aluno a ser buscado.

### 2. Busca Binária
- **Endpoint:** `GET /search/binary/{data}/{id}`
- **Descrição:** Realiza uma busca binária no arquivo especificado para encontrar o aluno com o ID fornecido. O arquivo deve estar ordenado por ID para que a busca funcione corretamente.
- **Parâmetros:**
  - `{data}`: Nome do arquivo CSV (sem a extensão `.csv`, por exemplo, `alunos-500`).
  - `{id}`: ID do aluno a ser buscado.

## Como Rodar o Projeto

### Pré-requisitos
- **Go:** Certifique-se de ter o Go instalado na sua máquina (versão 1.25.4 ou superior).
- **Arquivos CSV:** Certifique-se de que os arquivos CSV estão na pasta `data/` do projeto.

### Passos
1. Clone o repositório:
   ```bash
   git clone https://github.com/SouzaBernardo/ads-1-avaliacao.git
   ```
2. Navegue até o diretório do projeto:
   ```bash
   cd ads-1-avaliacao
   ```
3. Execute o servidor:
   ```bash
   go run main.go
   ```
4. Acesse os endpoints utilizando ferramentas como `curl`, Postman ou o navegador.

### Exemplos de Requisição

#### Busca Linear
```bash
curl -X GET "http://localhost:8080/search/linear/alunos-500/1"
```

#### Busca Binária
```bash
curl -X GET "http://localhost:8080/search/binary/alunos-500/1"
```

## Estrutura do Projeto
- **`main.go`**: Contém a lógica principal do servidor e os endpoints.
- **`data/`**: Diretório onde os arquivos CSV estão armazenados.
- **`go.mod`**: Arquivo de configuração do módulo Go.

## Autor
- **Bernardo Souza**

---
Projeto desenvolvido para fins acadêmicos.