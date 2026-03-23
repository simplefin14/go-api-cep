package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Endereco struct {
	Logradouro string `json:"logradouro"`
	Bairro     string `json:"bairro"`
	Localidade string `json:"localidade"`
	UF         string `json:"uf"`
}

func buscarCEP(cep string) (*Endereco, error) {
	url := fmt.Sprintf("https://viacep.com.br/ws/%s/json/", cep)

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var endereco Endereco
	err = json.NewDecoder(resp.Body).Decode(&endereco)
	if err != nil {
		return nil, err
	}

	return &endereco, nil
}

// API endpoint
func apiHandler(w http.ResponseWriter, r *http.Request) {
	cep := r.URL.Query().Get("cep")

	endereco, err := buscarCEP(cep)
	if err != nil {
		http.Error(w, "Erro ao buscar CEP", 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(endereco)
}

// Serve HTML
func homeHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "index.html")
}

func main() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/api/cep", apiHandler)

	fmt.Println("Servidor rodando em http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}