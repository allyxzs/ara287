package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

func escreverJSON(w http.ResponseWriter, codigo int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(codigo)
	json.NewEncoder(w).Encode(v)
}

func rotas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, 200, map[string]any{"ok": true, "agente": "ara287", "porta": 2870})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		res, _ := Auditar(DemoDados())
		escreverJSON(w, 200, res)
	})
	mux.HandleFunc("/api/auditar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			escreverJSON(w, 405, map[string]string{"erro": "use POST"})
			return
		}
		var e Entrada
		if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
			escreverJSON(w, 400, map[string]string{"erro": "JSON inválido: " + err.Error()})
			return
		}
		res, err := Auditar(e)
		if err != nil {
			escreverJSON(w, 400, map[string]string{"erro": err.Error()})
			return
		}
		escreverJSON(w, 200, res)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && r.URL.Path != "/index.html" {
			escreverJSON(w, 404, map[string]string{"erro": "não encontrado"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, Pagina)
	})
	return mux
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" {
		fmt.Println("Uso: ara287 <demo|auditar arquivo.json|grafico [saida.svg]|serve|--version>")
		return
	}
	switch args[0] {
	case "--version":
		fmt.Println("ara287 1.0.0")
	case "demo":
		fmt.Print(Demo())
	case "auditar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "informe o arquivo JSON")
			os.Exit(2)
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		var e Entrada
		if err := json.Unmarshal(dados, &e); err != nil {
			fmt.Fprintln(os.Stderr, "JSON inválido:", err)
			os.Exit(2)
		}
		res, err := Auditar(e)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		saida, _ := json.MarshalIndent(res, "", "  ")
		fmt.Println(string(saida))
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(GraficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		fmt.Println("gráfico em " + destino)
	case "serve":
		porta := "2870"
		if len(args) > 1 {
			porta = args[1]
		}
		fmt.Printf("ARA 287 em http://127.0.0.1:%s (Ctrl+C para parar)\n", porta)
		if err := http.ListenAndServe("127.0.0.1:"+porta, rotas()); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "comando desconhecido:", args[0])
		os.Exit(2)
	}
}
