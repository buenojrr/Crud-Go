// Todo arquivo Go começa declarando seu pacote. O pacote "main" é especial,
// ele diz ao Go que este é um programa executável.
package main

import (
	"encoding/json" // Pacote para codificar e decodificar JSON
	"fmt"           // Pacote para formatação de strings (usado para logs)
	"log"           // Pacote para logging de erros
	"net/http"      // O principal pacote para criar servidores HTTP
	"strconv"       // Pacote para converter strings para outros tipos (e vice-versa)
	"strings"       // Pacote para manipulação de strings
)

// --- Nosso Modelo de Dados ---

// Produto define a estrutura dos nossos dados. As anotações `json:"..."`
// dizem ao Go como chamar esses campos quando converter para JSON.
type Produto struct {
	ID   int    `json:"id"`
	Nome string `json:"nome"`
}

// --- Nossa "Base de Dados" em Memória ---

// Vamos usar uma slice (um array dinâmico) de Produtos para armazenar os dados.
var produtos = []Produto{
	{ID: 1, Nome: "Teclado Mecânico"},
	{ID: 2, Nome: "Mouse Gamer"},
}

// Usaremos esta variável para gerar o próximo ID. Em um app real, o banco de dados faria isso.
var proximoID = 3

// --- Funções "Handler" (As que lidam com as requisições HTTP) ---

// produtosHandler é o nosso roteador principal para a rota "/produtos"
func produtosHandler(w http.ResponseWriter, r *http.Request) {
	// A estrutura "switch" verifica qual o método HTTP da requisição (GET, POST, etc.)
	switch r.Method {
	case http.MethodGet:
		getProdutos(w, r)
	case http.MethodPost:
		createProduto(w, r)
	default:
		// Se for um método não suportado (ex: PATCH), retornamos um erro.
		http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
	}
}

// produtoHandler é o nosso roteador para rotas que especificam um ID, como "/produtos/1"
func produtoHandler(w http.ResponseWriter, r *http.Request) {
	// Pega o ID da URL. O path será algo como "/produtos/1".
	// strings.TrimPrefix remove "/produtos/" do path, deixando apenas "1".
	idStr := strings.TrimPrefix(r.URL.Path, "/produtos/")
	id, err := strconv.Atoi(idStr) // Converte a string "1" para o inteiro 1
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		getProduto(w, r, id)
	case http.MethodPut:
		updateProduto(w, r, id)
	case http.MethodDelete:
		deleteProduto(w, r, id)
	default:
		http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
	}
}

// --- Funções CRUD ---

// GET /produtos
func getProdutos(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(produtos) // Codifica a nossa slice de produtos para JSON e a envia como resposta
}

// POST /produtos
func createProduto(w http.ResponseWriter, r *http.Request) {
	var produto Produto
	// Decodifica o JSON vindo no corpo da requisição para a nossa struct Produto
	err := json.NewDecoder(r.Body).Decode(&produto)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	produto.ID = proximoID // Atribui o próximo ID disponível
	proximoID++
	produtos = append(produtos, produto) // Adiciona o novo produto à nossa slice

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)  // Define o status HTTP para 201 (Created)
	json.NewEncoder(w).Encode(produto) // Envia o produto criado de volta como resposta
}

// GET /produtos/{id}
func getProduto(w http.ResponseWriter, r *http.Request, id int) {
	for _, p := range produtos {
		if p.ID == id {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(p)
			return
		}
	}
	// Se o loop terminar e não encontrarmos o produto, retorna um erro 404
	http.Error(w, "Produto não encontrado", http.StatusNotFound)
}

// PUT /produtos/{id}
func updateProduto(w http.ResponseWriter, r *http.Request, id int) {
	var updatedProduto Produto
	err := json.NewDecoder(r.Body).Decode(&updatedProduto)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	for i, p := range produtos {
		if p.ID == id {
			produtos[i].Nome = updatedProduto.Nome // Atualiza o nome do produto
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(produtos[i])
			return
		}
	}
	http.Error(w, "Produto não encontrado", http.StatusNotFound)
}

// DELETE /produtos/{id}
func deleteProduto(w http.ResponseWriter, r *http.Request, id int) {
	for i, p := range produtos {
		if p.ID == id {
			// Remove o elemento da slice. Esta é a forma idiomática de fazer isso em Go.
			produtos = append(produtos[:i], produtos[i+1:]...)
			w.WriteHeader(http.StatusNoContent) // Retorna um status 204 (No Content) que indica sucesso sem corpo de resposta
			return
		}
	}
	http.Error(w, "Produto não encontrado", http.StatusNotFound)
}

// --- Função Principal (O Ponto de Entrada do Programa) ---

func main() {
	// Registra nossos handlers para os caminhos da URL.
	// Note a barra no final de "/produtos/". Isso faz com que ele capture tudo que começa com esse prefixo.
	http.HandleFunc("/produtos", produtosHandler)
	http.HandleFunc("/produtos/", produtoHandler)

	// Imprime uma mensagem no console para sabermos que o servidor está rodando.
	fmt.Println("Servidor rodando na porta 8080...")

	// Inicia o servidor na porta 8080. O `log.Fatal` fará com que o programa pare se houver um erro ao iniciar o servidor.
	log.Fatal(http.ListenAndServe(":8080", nil))
}
