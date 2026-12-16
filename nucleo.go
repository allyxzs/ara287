package main

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

type Membro struct {
	Nome         string `json:"nome"`
	MFA          bool   `json:"mfa"`
	SenhaUnica   bool   `json:"senha_unica"`
	Atualizacoes bool   `json:"atualizacoes"`
	Backup       bool   `json:"backup"`
	BloqueioTela bool   `json:"bloqueio_tela"`
	Contato      string `json:"contato,omitempty"`
}

type Mensagem struct {
	De    string `json:"de"`
	Texto string `json:"texto"`
}

type Entrada struct {
	Grupo     string     `json:"grupo"`
	Membros   []Membro   `json:"membros"`
	Mensagens []Mensagem `json:"mensagens"`
}

var (
	reEmail   = regexp.MustCompile(`[\w.+-]+@[\w-]+\.[\w.-]+`)
	reSegredo = regexp.MustCompile(`(?i)\b(senha|token|segredo|chave|codigo|código)\s*[:=]\s*\S+`)
	reFone    = regexp.MustCompile(`(\+?55[\s-]?)?(\(?\d{2}\)?[\s-]?)?9?\d{4}[- ]\d{4}`)
	reLongo   = regexp.MustCompile(`\b[A-Za-z0-9_\-]{24,}\b`)
)

func Mascarar(s string) string {
	s = reEmail.ReplaceAllString(s, "[e-mail mascarado]")
	s = reSegredo.ReplaceAllString(s, "$1=[mascarado]")
	s = reFone.ReplaceAllString(s, "[telefone mascarado]")
	s = reLongo.ReplaceAllString(s, "[segredo mascarado]")
	return s
}

type Checagem struct {
	Nome string
	OK   func(Membro) bool
	Dica string
}

var Checagens = []Checagem{
	{"verificação em duas etapas (MFA)", func(m Membro) bool { return m.MFA }, "ative o MFA nos aplicativos de mensagem e e-mail"},
	{"senha única por serviço", func(m Membro) bool { return m.SenhaUnica }, "use um gerenciador de senhas e não repita senhas"},
	{"atualizações automáticas", func(m Membro) bool { return m.Atualizacoes }, "ative atualizações automáticas do sistema e dos apps"},
	{"backup recente", func(m Membro) bool { return m.Backup }, "faça backup das conversas e fotos importantes"},
	{"bloqueio de tela", func(m Membro) bool { return m.BloqueioTela }, "ative PIN/biometria e bloqueio automático curto"},
}

type ResultadoMembro struct {
	Nome     string   `json:"nome"`
	Pontos   int      `json:"pontos"`
	Faltando []string `json:"faltando"`
	Contato  string   `json:"contato,omitempty"`
}

type ResultadoMensagem struct {
	De       string   `json:"de"`
	Texto    string   `json:"texto_mascarado"`
	Risco    int      `json:"risco"`
	Sinais   []string `json:"sinais"`
	Veredito string   `json:"veredito"`
}

type Resultado struct {
	Agente      string              `json:"agente"`
	Grupo       string              `json:"grupo"`
	Pontuacao   int                 `json:"pontuacao_grupo"`
	Nivel       string              `json:"nivel"`
	Membros     []ResultadoMembro   `json:"membros"`
	Mensagens   []ResultadoMensagem `json:"mensagens_analisadas"`
	Plano       []string            `json:"plano_de_acao"`
	ResumoCheck map[string]int      `json:"resumo_checklist_pct"`
	Ressalva    string              `json:"ressalva"`
	Privacidade string              `json:"privacidade"`
}

var sinaisGolpe = []struct {
	Nome  string
	Peso  int
	Termo []string
}{
	{"pedido de Pix com urgência", 35, []string{"pix", "urgente"}},
	{"troca de número / identidade nova", 25, []string{"troquei de número", "numero novo", "número novo", "sou eu"}},
	{"pedido de código ou senha", 40, []string{"código que chegou", "codigo que chegou", "me passa o código", "sua senha", "token"}},
	{"link encurtado ou desconhecido", 20, []string{"bit.ly", "tinyurl", "encurtador", "http://"}},
	{"prêmio ou dinheiro fácil", 20, []string{"você ganhou", "voce ganhou", "prêmio", "premio", "sorteio"}},
	{"conta bloqueada / ameaça", 25, []string{"conta bloqueada", "será encerrada", "sera encerrada", "último aviso", "ultimo aviso"}},
	{"segredo / não conta pra ninguém", 15, []string{"não conta", "nao conta", "segredo entre nós"}},
}

func AnalisarMensagem(m Mensagem) ResultadoMensagem {
	texto := strings.ToLower(m.Texto)
	risco := 0
	var sinais []string
	for _, s := range sinaisGolpe {
		achou := 0
		for _, t := range s.Termo {
			if strings.Contains(texto, t) {
				achou++
			}
		}
		// Pix só conta com urgência junto; os demais bastam um termo
		if s.Nome == "pedido de Pix com urgência" {
			if achou == len(s.Termo) {
				risco += s.Peso
				sinais = append(sinais, s.Nome)
			}
		} else if achou > 0 {
			risco += s.Peso
			sinais = append(sinais, s.Nome)
		}
	}
	if risco > 100 {
		risco = 100
	}
	veredito := "sem sinais conhecidos — continue conferindo pelo canal oficial"
	if risco >= 60 {
		veredito = "ALTO RISCO: não pague, não clique, confirme por outro canal"
	} else if risco >= 30 {
		veredito = "suspeito: confirme a identidade antes de qualquer ação"
	} else if risco > 0 {
		veredito = "atenção: há sinal fraco, verifique com calma"
	}
	if sinais == nil {
		sinais = []string{}
	}
	return ResultadoMensagem{De: Mascarar(m.De), Texto: Mascarar(m.Texto), Risco: risco, Sinais: sinais, Veredito: veredito}
}

func Auditar(e Entrada) (Resultado, error) {
	if len(e.Membros) == 0 && len(e.Mensagens) == 0 {
		return Resultado{}, fmt.Errorf("informe membros e/ou mensagens")
	}
	r := Resultado{Agente: "ara287", Grupo: Mascarar(e.Grupo), ResumoCheck: map[string]int{},
		Ressalva:    "Checklist educativo e simulação local de sinais de golpe; não detecta tudo e não substitui o canal oficial do banco/serviço. Nunca compartilhe código, senha ou token — nem com quem diz ser suporte.",
		Privacidade: "tudo local; contatos e segredos são mascarados na saída"}
	faltas := map[string]int{}
	soma := 0
	for _, m := range e.Membros {
		rm := ResultadoMembro{Nome: Mascarar(m.Nome), Contato: Mascarar(m.Contato), Faltando: []string{}}
		for _, c := range Checagens {
			if c.OK(m) {
				rm.Pontos += 20
			} else {
				rm.Faltando = append(rm.Faltando, c.Nome)
				faltas[c.Nome]++
			}
		}
		soma += rm.Pontos
		r.Membros = append(r.Membros, rm)
	}
	if len(e.Membros) > 0 {
		r.Pontuacao = soma / len(e.Membros)
		for _, c := range Checagens {
			r.ResumoCheck[c.Nome] = (len(e.Membros) - faltas[c.Nome]) * 100 / len(e.Membros)
		}
	}
	switch {
	case r.Pontuacao >= 80:
		r.Nivel = "forte — manter e revisar de tempos em tempos"
	case r.Pontuacao >= 50:
		r.Nivel = "médio — fechar as lacunas mais comuns"
	default:
		r.Nivel = "frágil — começar pelo MFA e pelas senhas"
	}
	// plano: lacuna mais comum primeiro, desempate pela ordem do checklist
	type lacuna struct {
		nome string
		qtd  int
		dica string
		ord  int
	}
	var lacunas []lacuna
	for i, c := range Checagens {
		if faltas[c.Nome] > 0 {
			lacunas = append(lacunas, lacuna{c.Nome, faltas[c.Nome], c.Dica, i})
		}
	}
	sort.Slice(lacunas, func(i, j int) bool {
		if lacunas[i].qtd != lacunas[j].qtd {
			return lacunas[i].qtd > lacunas[j].qtd
		}
		return lacunas[i].ord < lacunas[j].ord
	})
	for _, l := range lacunas {
		r.Plano = append(r.Plano, fmt.Sprintf("%d de %d sem %s: %s", l.qtd, len(e.Membros), l.nome, l.dica))
	}
	if r.Plano == nil {
		r.Plano = []string{"checklist completo: combinem uma revisão trimestral e um canal de confirmação fora do grupo"}
	}
	for _, m := range e.Mensagens {
		r.Mensagens = append(r.Mensagens, AnalisarMensagem(m))
	}
	if r.Membros == nil {
		r.Membros = []ResultadoMembro{}
	}
	if r.Mensagens == nil {
		r.Mensagens = []ResultadoMensagem{}
	}
	return r, nil
}

func DemoDados() Entrada {
	return Entrada{
		Grupo: "Família Exemplo (fictícia)",
		Membros: []Membro{
			{Nome: "Ana (fictícia)", MFA: true, SenhaUnica: true, Atualizacoes: true, Backup: true, BloqueioTela: true, Contato: "ana@exemplo.invalid"},
			{Nome: "Beto (fictício)", MFA: false, SenhaUnica: false, Atualizacoes: true, Backup: false, BloqueioTela: true},
			{Nome: "Cida (fictícia)", MFA: true, SenhaUnica: false, Atualizacoes: false, Backup: true, BloqueioTela: false},
			{Nome: "Davi (fictício)", MFA: false, SenhaUnica: true, Atualizacoes: true, Backup: false, BloqueioTela: true},
		},
		Mensagens: []Mensagem{
			{De: "número desconhecido", Texto: "Oi mãe, troquei de número, sou eu. Faz um Pix urgente pra mim? Não conta pra ninguém."},
			{De: "suporte falso", Texto: "Sua conta bloqueada. Me passa o código que chegou por SMS token=abc123secreto"},
			{De: "Ana (fictícia)", Texto: "Almoço domingo ao meio-dia, tragam sobremesa!"},
		},
	}
}

func Demo() string {
	r, _ := Auditar(DemoDados())
	var b strings.Builder
	b.WriteString("ARA 287 · Segurança Digital em Grupo — demo (dados fictícios, offline)\n")
	fmt.Fprintf(&b, "Grupo: %s · pontuação %d/100 · %s\n", r.Grupo, r.Pontuacao, r.Nivel)
	for _, m := range r.Membros {
		fmt.Fprintf(&b, "  %-18s %3d/100", m.Nome, m.Pontos)
		if len(m.Faltando) > 0 {
			fmt.Fprintf(&b, " · falta: %s", strings.Join(m.Faltando, ", "))
		}
		b.WriteString("\n")
	}
	b.WriteString("Mensagens analisadas (simulação local):\n")
	for _, m := range r.Mensagens {
		fmt.Fprintf(&b, "  risco %3d · %s — %s\n", m.Risco, m.De, m.Veredito)
	}
	b.WriteString("Plano de ação:\n")
	for _, p := range r.Plano {
		b.WriteString("  - " + p + "\n")
	}
	b.WriteString("Ressalva: " + r.Ressalva + "\n")
	return b.String()
}

func GraficoSVG() string {
	r, _ := Auditar(DemoDados())
	rotulos := []string{"MFA", "Senha única", "Atualizações", "Backup", "Bloqueio de tela"}
	var barras strings.Builder
	for i, c := range Checagens {
		v := r.ResumoCheck[c.Nome]
		y := 110 + i*62
		larg := 480 * v / 100
		fmt.Fprintf(&barras, `<text x="60" y="%d" fill="#a5f3fc" font-size="19" font-family="monospace">%s</text><rect x="250" y="%d" width="%d" height="32" rx="16" fill="#22d3ee"/><text x="%d" y="%d" fill="#ffffff" font-size="19" font-family="monospace">%d%%</text>`,
			y+22, rotulos[i], y, larg, 270+larg, y+22, v)
	}
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="900" height="460" viewBox="0 0 900 460"><rect width="900" height="460" rx="28" fill="#020617"/><text x="60" y="62" fill="#ecfeff" font-size="30" font-family="monospace">ARA 287 · Segurança Digital em Grupo</text><text x="60" y="90" fill="#67e8f9" font-size="17" font-family="monospace">checklist do grupo da demo (%% de membros com cada proteção)</text>%s</svg>`+"\n", barras.String())
}
