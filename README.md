<p align="center">
  <img src="assets/demo.gif" width="820" alt="Marquise de cinema com lâmpadas piscando, cortina de veludo abrindo e o logo da Luar Filmes acendendo na tela">
</p>

<p align="center">
  <img src="assets/logo.svg" width="170" alt="Marquise com letreiro 844 cercado de lâmpadas e cortinas de veludo abertas">
</p>

<h1 align="center">ARA 844 — Vinhetas &amp; Aberturas</h1>

<p align="center"><em>A cortina abre, o letreiro acende e a marca fica.</em></p>

O **Vinhetas &amp; Aberturas** é o diretor da sua abertura **100% na sua
máquina**: a partir de um pedido (marca, slogan, gênero, tom,
duração-alvo, formato, paleta e elementos visuais) ele monta o roteiro
completo — **beats com timecodes** que somam exatamente a duração,
**logo reveal** com técnica e tempo de hold, **trilha sugerida** (BPM,
tonalidade, instrumentos, loudness e pontos de sincronia), **versões
de corte** de 5s/15s/30s, **storyboard em SVG**, alertas de direção e
nota de qualidade. Tudo em Go, só com a biblioteca padrão: sem
dependência, sem nuvem, sem conta, sem telemetria.

É o agente **844** da família ARA, na leva **8xx Criação &amp; Mídia**.

<p align="center">
  <img src="assets/print.png" width="820" alt="Marquise do ARA 844 com a cortina aberta, logo da Luar Filmes na tela e os seis beats da abertura em cartões">
</p>

## A sessão de demonstração

`./bin/ara844 demo` roteiriza a abertura fictícia da **Luar Filmes**
(cinema, tom épico, 12s em 21:9 a 24 fps) — mesmos valores em qualquer
máquina:

| Beat | Timecode | Duração | O que acontece |
|---|---|---|---|
| 1 · Gancho | 00:00:00–00:01:10 | 1,4s | preto total; um feixe acende a lua cheia em close |
| 2 · Mundo da marca | 00:01:10–00:03:19 | 2,4s | o quadro abre: feixe do projetor e cortina de veludo |
| 3 · Construção | 00:03:19–00:06:05 | 2,4s | elementos entram no ritmo da trilha |
| 4 · Virada | 00:06:05–00:08:05 | 2,0s | a composição gira e a lua assume o centro |
| 5 · Logo reveal | 00:08:05–00:10:14 | 2,4s | o nome acende letra a letra, como letreiro de marquise |
| 6 · Assinatura | 00:10:14–00:12:00 | 1,4s | logo parado; o slogan entra abaixo |

O logo aparece aos **8,2s** (68,3% da abertura) com **hold de 3,8s**;
a trilha sugerida é orquestral a **84 BPM** em Ré menor, loudness de
**−23 LUFS** (padrão de cinema), com o hit principal sincronizado ao
reveal. Os cortes derivados reescalam os beats: 5s
(0,6/1/1/0,8/1/0,6), 15s e 30s. Nota de direção da demo: **100/100**,
sem alertas.

<p align="center">
  <img src="assets/grafico.svg" width="820" alt="Linha do tempo da abertura da Luar Filmes com os beats proporcionais, marcador do logo reveal e pontos de sincronia da trilha">
</p>

## Como rodar

Requer Go 1.22+ (só biblioteca padrão). O lançador compila na primeira
chamada:

```sh
./bin/ara844 demo                                # abertura da Luar Filmes
./bin/ara844 roteiro exemplo/abertura.json       # roteiro completo em JSON
./bin/ara844 storyboard exemplo/abertura.json    # storyboard.svg (um quadro por beat)
./bin/ara844 grafico                             # linha do tempo em assets/grafico.svg
./bin/ara844 serve                               # marquise web em http://127.0.0.1:8440
./bin/ara844 --version
```

Ou com `make`: `make test`, `make demo`, `make grafico`, `make serve`,
`make check` (testes + gráfico conferido byte a byte + demo).

## O pedido

Um JSON com a sua marca — veja [`exemplo/abertura.json`](exemplo/abertura.json):

```json
{
  "marca": "Luar Filmes",
  "slogan": "histórias que acendem a noite",
  "genero": "cinema",
  "tom": "epico",
  "duracaoAlvoSeg": 12,
  "formato": "21:9",
  "fps": 24,
  "paleta": ["#14102E", "#E8B84B", "#B01E2E", "#F5EBD7"],
  "elementos": ["lua cheia", "feixe do projetor", "cortina de veludo"]
}
```

- **Gêneros**: `cinema`, `serie`, `podcast`, `canal`, `evento`, `produto`
  (cada um com faixa típica de duração e loudness de trilha próprios).
- **Tons**: `epico`, `elegante`, `divertido`, `tenso`, `acolhedor`,
  `minimalista` — mudam câmera, técnica de reveal e perfil da trilha.
- **Duração** de 2 a 120s: até 6s a estrutura enxuga para 4 beats;
  acima de 20s ganha um beat de respiro (7 beats).
- **Formatos** 16:9, 9:16, 1:1, 4:5 e 21:9; **fps** 24, 25, 30 ou 60.

A direção avisa quando algo não fecha: hold do logo abaixo de 1,2s,
slogan com mais de 6 palavras, paleta sem contraste entre fundo e logo,
duração fora da faixa do gênero — e desconta da nota de qualidade.

## A marquise web

`./bin/ara844 serve` acende a marquise em `http://127.0.0.1:8440`
(**só nesta máquina**): letreiro cercado de lâmpadas que piscam
alternadas, cortinas de veludo que se abrem para a **prévia beat a
beat** (o logo acende no reveal, o slogan entra na assinatura), a
bilheteria com o formulário do pedido, o programa da sessão com os
beats e o storyboard gerado na hora. Sem CDN, sem fonte externa, sem
imagem externa.

## API local

| Rota | O que devolve |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara844","porta":8440,...}` |
| `GET /api/demo` | pedido + roteiro da Luar Filmes + storyboard SVG |
| `POST /api/roteiro` | corpo = pedido JSON → roteiro + storyboard SVG |
| `GET /api/storyboard.svg` | storyboard da demo como SVG |

Erros de validação voltam como `400 {"erro": "..."}` em português.

## Testes

```sh
make check
```

14 testes cobrem o núcleo (beats contíguos somando a duração, reveal e
hold, estruturas curta/longa, trilha e sincronia, cortes, alertas e
nota, validação), a demo e o gráfico/storyboard determinísticos e o
servidor (página da marquise, health, demo, POST válido e inválido,
storyboard SVG).

## Privacidade

Local e privado por desenho: o servidor escuta só em `127.0.0.1`, nada
é enviado para a rede, não há telemetria nem dependências. Sua marca,
seu slogan e seu roteiro não saem da sala.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
