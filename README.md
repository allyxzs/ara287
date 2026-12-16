# ARA 287 · Segurança Digital em Grupo

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="84" alt="logo">

**Proteção coletiva contra golpes e vazamentos: checklist anti-golpe do grupo + simulação local de mensagens suspeitas.**

Agente local e privado da família ARA (Comunicação & Comunidades). Roda só na sua máquina, em `127.0.0.1:2870`, sem rede externa e sem telemetria. Go, só biblioteca padrão.

> **Ressalva:** checklist educativo e simulação de sinais conhecidos de golpe — não detecta tudo e não substitui o canal oficial do banco ou serviço. **Nunca compartilhe código, senha ou token**, nem com quem diz ser suporte. Na dúvida, confirme por outro canal antes de pagar ou clicar.

## O que faz

- **Checklist por membro** (20 pontos cada): MFA, senha única, atualizações automáticas, backup recente e bloqueio de tela.
- **Pontuação do grupo** e nível (frágil/médio/forte), com o que falta para cada pessoa.
- **Plano de ação** ordenado pela lacuna mais comum do grupo.
- **Simulação local anti-golpe**: analisa mensagens coladas e aponta sinais (Pix urgente, troca de número, pedido de código, link encurtado, prêmio, conta bloqueada) com risco e veredito.
- **Segredos mascarados**: e-mails, telefones, senhas e tokens na entrada nunca aparecem inteiros na saída.
- Demo determinística offline com dados fictícios.

## Demo conferida

```text
ARA 287 · Segurança Digital em Grupo — demo (dados fictícios, offline)
Grupo: Família Exemplo (fictícia) · pontuação 60/100 · médio — fechar as lacunas mais comuns
  Ana (fictícia)     100/100
  Beto (fictício)     40/100 · falta: verificação em duas etapas (MFA), senha única por serviço, backup recente
  Cida (fictícia)     40/100 · falta: senha única por serviço, atualizações automáticas, bloqueio de tela
  Davi (fictício)     60/100 · falta: verificação em duas etapas (MFA), backup recente
Mensagens analisadas (simulação local):
  risco  75 · número desconhecido — ALTO RISCO: não pague, não clique, confirme por outro canal
  risco  65 · suporte falso — ALTO RISCO: não pague, não clique, confirme por outro canal
  risco   0 · Ana (fictícia) — sem sinais conhecidos — continue conferindo pelo canal oficial
Plano de ação:
  - 2 de 4 sem verificação em duas etapas (MFA): ative o MFA nos aplicativos de mensagem e e-mail
  - 2 de 4 sem senha única por serviço: use um gerenciador de senhas e não repita senhas
  - 2 de 4 sem backup recente: faça backup das conversas e fotos importantes
  - 1 de 4 sem atualizações automáticas: ative atualizações automáticas do sistema e dos apps
  - 1 de 4 sem bloqueio de tela: ative PIN/biometria e bloqueio automático curto
Ressalva: Checklist educativo e simulação local de sinais de golpe; não detecta tudo e não substitui o canal oficial do banco/serviço. Nunca compartilhe código, senha ou token — nem com quem diz ser suporte.
```

![print da interface](assets/print.png)

![gráfico](assets/grafico.svg)

## Como rodar

```bash
make demo        # demo offline
make serve       # http://127.0.0.1:2870
./bin/ara287 auditar exemplo/grupo.json
./bin/ara287 grafico assets/grafico.svg
make check       # vet + testes + demo + exemplo + diff do gráfico
```

Entrada JSON: `grupo`, `membros[]` (nome, mfa, senha_unica, atualizacoes, backup, bloqueio_tela, contato opcional) e `mensagens[]` (de/texto). Veja `exemplo/grupo.json`.

## API local

- `GET /api/health` → `{"ok":true,"agente":"ara287","porta":2870}`
- `GET /api/demo` → auditoria da demo fictícia
- `POST /api/auditar` → corpo JSON como o exemplo

## Testes e privacidade

`make test` cobre pontuação, detecção de golpe, mascaramento, plano, gráfico determinístico e o servidor (health/demo/POST/página). Nada sai da máquina.

## Licença

MIT © 2026 allyxzs
