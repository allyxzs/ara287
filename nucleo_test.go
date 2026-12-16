package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDemoDeterministicaEPontuacao(t *testing.T) {
	if Demo() != Demo() {
		t.Fatal("demo não determinística")
	}
	r, err := Auditar(DemoDados())
	if err != nil {
		t.Fatal(err)
	}
	if r.Pontuacao != 60 {
		t.Fatalf("pontuação esperada 60, veio %d", r.Pontuacao)
	}
	if r.ResumoCheck["verificação em duas etapas (MFA)"] != 50 {
		t.Fatalf("MFA esperado 50%%: %v", r.ResumoCheck)
	}
}

func TestGolpeAltoRiscoEInocente(t *testing.T) {
	r, _ := Auditar(DemoDados())
	if r.Mensagens[0].Risco < 60 {
		t.Fatalf("golpe do Pix deveria ser alto risco: %d", r.Mensagens[0].Risco)
	}
	if r.Mensagens[2].Risco != 0 {
		t.Fatalf("mensagem inocente com risco %d", r.Mensagens[2].Risco)
	}
}

func TestMascaramento(t *testing.T) {
	s := Mascarar("ana@exemplo.invalid token=abc123secreto (11) 90000-0000")
	for _, vazou := range []string{"ana@exemplo", "abc123secreto", "90000-0000"} {
		if strings.Contains(s, vazou) {
			t.Fatalf("vazou %q em %q", vazou, s)
		}
	}
	r, _ := Auditar(DemoDados())
	b, _ := json.Marshal(r)
	if strings.Contains(string(b), "abc123secreto") || strings.Contains(string(b), "ana@exemplo") {
		t.Fatal("segredo vazou no resultado")
	}
}

func TestPlanoPriorizaLacunaComum(t *testing.T) {
	r, _ := Auditar(DemoDados())
	if !strings.Contains(r.Plano[0], "2 de 4") {
		t.Fatalf("plano deveria começar pela lacuna mais comum: %v", r.Plano)
	}
}

func TestEntradaVaziaEGrafico(t *testing.T) {
	if _, err := Auditar(Entrada{}); err == nil {
		t.Fatal("entrada vazia deveria dar erro")
	}
	if GraficoSVG() != GraficoSVG() || !strings.Contains(GraficoSVG(), "<svg") {
		t.Fatal("gráfico não determinístico")
	}
}

func TestServidor(t *testing.T) {
	srv := httptest.NewServer(rotas())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	json.NewDecoder(resp.Body).Decode(&health)
	if health["agente"] != "ara287" || health["porta"] != float64(2870) {
		t.Fatalf("health inesperado: %v", health)
	}
	resp, _ = http.Get(srv.URL + "/api/demo")
	var demo Resultado
	json.NewDecoder(resp.Body).Decode(&demo)
	if demo.Pontuacao != 60 {
		t.Fatalf("demo API pontuação %d", demo.Pontuacao)
	}
	resp, _ = http.Get(srv.URL + "/")
	buf := make([]byte, 8192)
	n, _ := resp.Body.Read(buf)
	if !strings.Contains(string(buf[:n]), "Segurança Digital") {
		t.Fatal("página sem título")
	}
	corpo := `{"grupo":"Teste","membros":[{"nome":"X","mfa":true,"senha_unica":true,"atualizacoes":true,"backup":true,"bloqueio_tela":true}]}`
	resp, err = http.Post(srv.URL+"/api/auditar", "application/json", strings.NewReader(corpo))
	if err != nil {
		t.Fatal(err)
	}
	var res Resultado
	json.NewDecoder(resp.Body).Decode(&res)
	if res.Pontuacao != 100 {
		t.Fatalf("grupo completo deveria ser 100, veio %d", res.Pontuacao)
	}
}
