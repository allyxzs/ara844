package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Núcleo do ARA 844 — Vinhetas & Aberturas.
// A partir de um pedido (marca, gênero, tom, duração-alvo, paleta e
// elementos visuais) monta o roteiro completo de uma abertura: beats
// com timecodes que somam exatamente a duração, momento e técnica do
// logo reveal, trilha sugerida com pontos de sincronia, versões de
// corte (5s/15s/30s), alertas de direção e nota de qualidade.
// Tudo determinístico e offline: mesmo pedido, mesmo roteiro.

type Pedido struct {
	Marca          string   `json:"marca"`
	Slogan         string   `json:"slogan,omitempty"`
	Genero         string   `json:"genero"` // cinema, serie, podcast, canal, evento, produto
	Tom            string   `json:"tom"`    // epico, elegante, divertido, tenso, acolhedor, minimalista
	DuracaoAlvoSeg float64  `json:"duracaoAlvoSeg"`
	Formato        string   `json:"formato,omitempty"` // 16:9, 9:16, 1:1, 4:5, 21:9
	FPS            int      `json:"fps,omitempty"`     // 24, 25, 30 ou 60
	Paleta         []string `json:"paleta,omitempty"`  // cores #RRGGBB
	Elementos      []string `json:"elementos,omitempty"`
	Publico        string   `json:"publico,omitempty"`
}

type Beat struct {
	Numero     int     `json:"numero"`
	Nome       string  `json:"nome"`
	InicioSeg  float64 `json:"inicioSeg"`
	FimSeg     float64 `json:"fimSeg"`
	DuracaoSeg float64 `json:"duracaoSeg"`
	InicioTC   string  `json:"inicioTimecode"`
	FimTC      string  `json:"fimTimecode"`
	Visual     string  `json:"visual"`
	Camera     string  `json:"camera"`
	Audio      string  `json:"audio"`
	TextoTela  string  `json:"textoTela,omitempty"`
	Transicao  string  `json:"transicao"`
}

type LogoReveal struct {
	BeatNumero int     `json:"beatNumero"`
	InicioSeg  float64 `json:"inicioSeg"`
	InicioTC   string  `json:"inicioTimecode"`
	Tecnica    string  `json:"tecnica"`
	HoldSeg    float64 `json:"holdSeg"` // tempo de logo parado e legível (reveal + assinatura)
	PosicaoPct float64 `json:"posicaoPct"`
}

type PontoSync struct {
	TempoSeg  float64 `json:"tempoSeg"`
	TempoTC   string  `json:"tempoTimecode"`
	Tipo      string  `json:"tipo"` // entrada, virada, hit do logo, assinatura
	Descricao string  `json:"descricao"`
}

type Trilha struct {
	Estilo       string      `json:"estilo"`
	BPM          int         `json:"bpm"`
	Tonalidade   string      `json:"tonalidade"`
	Instrumentos []string    `json:"instrumentos"`
	Energia      string      `json:"energia"`
	LoudnessLUFS float64     `json:"loudnessLufsSugerido"`
	FadeOutSeg   float64     `json:"fadeOutSeg"`
	Sincronia    []PontoSync `json:"sincronia"`
}

type Corte struct {
	Nome       string    `json:"nome"`
	DuracaoSeg float64   `json:"duracaoSeg"`
	BeatsSeg   []float64 `json:"beatsSeg"`
	Nota       string    `json:"nota"`
}

type Roteiro struct {
	Marca      string     `json:"marca"`
	Slogan     string     `json:"slogan,omitempty"`
	Genero     string     `json:"genero"`
	Tom        string     `json:"tom"`
	Formato    string     `json:"formato"`
	FPS        int        `json:"fps"`
	DuracaoSeg float64    `json:"duracaoSeg"`
	Frames     int        `json:"framesTotais"`
	Beats      []Beat     `json:"beats"`
	LogoReveal LogoReveal `json:"logoReveal"`
	Trilha     Trilha     `json:"trilha"`
	Cortes     []Corte    `json:"cortes"`
	Paleta     []string   `json:"paleta"`
	Nota       int        `json:"notaQualidade"` // 0..100
	Alertas    []string   `json:"alertas"`
}

var generosValidos = map[string]bool{
	"cinema": true, "serie": true, "podcast": true,
	"canal": true, "evento": true, "produto": true,
}

var tonsValidos = map[string]bool{
	"epico": true, "elegante": true, "divertido": true,
	"tenso": true, "acolhedor": true, "minimalista": true,
}

var formatosValidos = map[string]bool{
	"16:9": true, "9:16": true, "1:1": true, "4:5": true, "21:9": true,
}

// faixa ideal de duração por gênero (segundos): fora dela, alerta.
var faixaIdeal = map[string][2]float64{
	"cinema": {8, 20}, "serie": {15, 45}, "podcast": {5, 15},
	"canal": {3, 10}, "evento": {8, 30}, "produto": {4, 12},
}

func normalizar(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	trocas := strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u",
		"â", "a", "ê", "e", "ô", "o", "ã", "a", "õ", "o", "ç", "c")
	return trocas.Replace(s)
}

func corValida(c string) bool {
	if len(c) != 7 || c[0] != '#' {
		return false
	}
	_, err := strconv.ParseUint(c[1:], 16, 32)
	return err == nil
}

// luminancia relativa simples (0..1) para checar contraste da paleta.
func luminancia(c string) float64 {
	v, _ := strconv.ParseUint(c[1:], 16, 32)
	r := float64((v>>16)&0xff) / 255
	g := float64((v>>8)&0xff) / 255
	b := float64(v&0xff) / 255
	return 0.2126*r + 0.7152*g + 0.0722*b
}

func validar(p *Pedido) error {
	p.Marca = strings.TrimSpace(p.Marca)
	p.Slogan = strings.TrimSpace(p.Slogan)
	p.Genero = normalizar(p.Genero)
	p.Tom = normalizar(p.Tom)
	p.Formato = strings.TrimSpace(p.Formato)
	if p.Marca == "" {
		return fmt.Errorf("marca é obrigatória")
	}
	if len([]rune(p.Marca)) > 60 {
		return fmt.Errorf("marca longa demais (máx. 60 caracteres)")
	}
	if len([]rune(p.Slogan)) > 90 {
		return fmt.Errorf("slogan longo demais (máx. 90 caracteres)")
	}
	if p.Genero == "" {
		p.Genero = "canal"
	}
	if !generosValidos[p.Genero] {
		return fmt.Errorf("gênero %q inválido (cinema, serie, podcast, canal, evento, produto)", p.Genero)
	}
	if p.Tom == "" {
		p.Tom = "elegante"
	}
	if !tonsValidos[p.Tom] {
		return fmt.Errorf("tom %q inválido (epico, elegante, divertido, tenso, acolhedor, minimalista)", p.Tom)
	}
	if p.DuracaoAlvoSeg == 0 {
		p.DuracaoAlvoSeg = 10
	}
	if p.DuracaoAlvoSeg < 2 || p.DuracaoAlvoSeg > 120 {
		return fmt.Errorf("duracaoAlvoSeg %.1f fora da faixa 2..120", p.DuracaoAlvoSeg)
	}
	if p.Formato == "" {
		p.Formato = "16:9"
	}
	if !formatosValidos[p.Formato] {
		return fmt.Errorf("formato %q inválido (16:9, 9:16, 1:1, 4:5, 21:9)", p.Formato)
	}
	if p.FPS == 0 {
		p.FPS = 24
		if p.Genero == "canal" || p.Genero == "produto" {
			p.FPS = 30
		}
	}
	switch p.FPS {
	case 24, 25, 30, 60:
	default:
		return fmt.Errorf("fps %d inválido (24, 25, 30 ou 60)", p.FPS)
	}
	if len(p.Paleta) > 6 {
		return fmt.Errorf("paleta com cores demais (máx. 6)")
	}
	for i, c := range p.Paleta {
		c = strings.ToUpper(strings.TrimSpace(c))
		if !corValida(c) {
			return fmt.Errorf("cor %q inválida (use #RRGGBB)", p.Paleta[i])
		}
		p.Paleta[i] = c
	}
	if len(p.Paleta) == 0 {
		p.Paleta = []string{"#1B1035", "#E8B84B", "#B01E2E", "#F5EBD7"}
	}
	if len(p.Elementos) > 8 {
		return fmt.Errorf("elementos demais (máx. 8)")
	}
	for i, e := range p.Elementos {
		e = strings.TrimSpace(e)
		if e == "" || len([]rune(e)) > 40 {
			return fmt.Errorf("elemento %d inválido (1..40 caracteres)", i+1)
		}
		p.Elementos[i] = e
	}
	return nil
}

// timecode MM:SS:FF no fps do pedido.
func timecode(seg float64, fps int) string {
	totalFrames := int(math.Round(seg * float64(fps)))
	f := totalFrames % fps
	s := (totalFrames / fps) % 60
	m := totalFrames / (fps * 60)
	return fmt.Sprintf("%02d:%02d:%02d", m, s, f)
}

func arred1(v float64) float64 { return math.Round(v*10) / 10 }

// estrutura de beats: frações acumuladas do fim de cada beat.
// Abertura curta enxuga para 4 beats; longa ganha respiro (7).
type moldeBeat struct {
	nome    string
	fimFrac float64
}

func molde(duracao float64) []moldeBeat {
	switch {
	case duracao < 6:
		return []moldeBeat{
			{"Gancho", 0.18}, {"Construção", 0.45},
			{"Logo reveal", 0.78}, {"Assinatura", 1.0},
		}
	case duracao > 20:
		return []moldeBeat{
			{"Gancho", 0.10}, {"Mundo da marca", 0.26}, {"Construção", 0.42},
			{"Respiro", 0.54}, {"Virada", 0.68}, {"Logo reveal", 0.88},
			{"Assinatura", 1.0},
		}
	default:
		return []moldeBeat{
			{"Gancho", 0.12}, {"Mundo da marca", 0.32}, {"Construção", 0.52},
			{"Virada", 0.68}, {"Logo reveal", 0.88}, {"Assinatura", 1.0},
		}
	}
}

var cameraPorTom = map[string][]string{
	"epico":       {"grua subindo em arco lento", "travelling para frente entre colunas de luz", "órbita de 180° ao redor do símbolo", "push-in decidido até o logo"},
	"elegante":    {"plano fixo com respiro, foco puxando devagar", "panorâmica lenta da esquerda para a direita", "dolly-in suave de 10%", "quadro simétrico, câmera imóvel"},
	"divertido":   {"zoom rápido com leve balanço (whip pan)", "câmera na mão alegre, cortes no ritmo", "giro de 360° brincalhão", "pulo de escala: do detalhe ao todo"},
	"tenso":       {"handheld contido, respiração audível", "push-in lento sem piscar", "cortes secos cada vez mais curtos", "plano fechado que abre de repente"},
	"acolhedor":   {"câmera flutuando como quem entra em casa", "panorâmica macia acompanhando a luz", "aproximação lenta e calorosa", "quadro aberto, tudo em foco"},
	"minimalista": {"quadro fixo, um elemento por vez", "movimento único e preciso", "corte limpo no compasso", "logo centrado, nada mais se move"},
}

var tecnicaReveal = map[string]string{
	"epico":       "o símbolo se monta de fragmentos de luz e o nome acende letra a letra, como letreiro de marquise",
	"elegante":    "traço fino desenha o símbolo em um gesto contínuo e o nome surge em fade com tracking abrindo",
	"divertido":   "o logo entra quicando (squash & stretch) e pousa com um giro e confetes de cor da paleta",
	"tenso":       "corte seco para o preto, um feixe varre e revela o logo em alto contraste, sem enfeite",
	"acolhedor":   "o logo se forma de traços desenhados à mão, como giz em quadro, e aquece em cor",
	"minimalista": "um ponto vira linha, a linha vira o símbolo; o nome aparece em corte limpo",
}

type perfilTrilha struct {
	estilo       string
	bpm          int
	tonalidade   string
	instrumentos []string
	energia      string
}

var trilhaPorTom = map[string]perfilTrilha{
	"epico":       {"orquestral cinematográfico", 84, "Ré menor", []string{"cordas em ostinato", "tímpanos", "metais graves", "coro discreto"}, "crescente até o hit do logo"},
	"elegante":    {"piano e cordas de câmara", 72, "Sol maior", []string{"piano", "violoncelo", "harpa", "vibrafone"}, "constante e refinada"},
	"divertido":   {"funk leve com metais", 112, "Dó maior", []string{"baixo slap", "metais curtos", "palmas", "sintetizador brilhante"}, "alta desde o primeiro compasso"},
	"tenso":       {"pulso eletrônico sombrio", 96, "Lá menor", []string{"sub-bass pulsante", "cordas tremolo", "percussão metálica", "silêncios calculados"}, "contida, explode no reveal"},
	"acolhedor":   {"folk acústico caloroso", 88, "Fá maior", []string{"violão dedilhado", "piano feltro", "shaker", "vozes em coro suave"}, "macia, abraça o slogan"},
	"minimalista": {"ambiente de um motivo só", 60, "Mi maior", []string{"piano de notas soltas", "sine pad", "um sino no reveal"}, "quase silêncio, cada nota conta"},
}

func elemento(p Pedido, i int, padrao string) string {
	if len(p.Elementos) == 0 {
		return padrao
	}
	return p.Elementos[i%len(p.Elementos)]
}

func visualDoBeat(nome string, p Pedido) string {
	e1 := elemento(p, 0, "o símbolo da marca")
	e2 := elemento(p, 1, "luz da paleta")
	e3 := elemento(p, 2, "textura do universo da marca")
	switch nome {
	case "Gancho":
		return fmt.Sprintf("preto total; um feixe acende %s em close extremo — a pergunta que segura o olhar", e1)
	case "Mundo da marca":
		return fmt.Sprintf("o quadro abre e revela o cenário: %s e %s compõem o mundo de %s", e2, e3, p.Marca)
	case "Construção":
		return fmt.Sprintf("elementos entram no ritmo (%s, %s, %s), cada um ocupando seu lugar na composição", e1, e2, e3)
	case "Respiro":
		return "quase tudo para: um único elemento respira no centro e o silêncio prepara a virada"
	case "Virada":
		return fmt.Sprintf("a composição gira/expande e %s assume o centro — o sentido da cena muda", e1)
	case "Logo reveal":
		return fmt.Sprintf("reveal de %s: %s", p.Marca, tecnicaReveal[p.Tom])
	case "Assinatura":
		if p.Slogan != "" {
			return fmt.Sprintf("logo parado e legível; o slogan «%s» entra abaixo, sem competir", p.Slogan)
		}
		return "logo parado e legível, respiro final antes do conteúdo"
	}
	return ""
}

func audioDoBeat(nome string, p Pedido) string {
	switch nome {
	case "Gancho":
		return "primeira nota da trilha, sozinha; um som-assinatura curto"
	case "Mundo da marca":
		return "a harmonia se apresenta; camadas entram uma a uma"
	case "Construção":
		return "percussão marca cada entrada de elemento (hits nos cortes)"
	case "Respiro":
		return "trilha recua para um pedal grave; quase silêncio"
	case "Virada":
		return "riser curto e corte de respiração antes do reveal"
	case "Logo reveal":
		return "hit principal sincronizado ao logo completo; a melodia resolve"
	case "Assinatura":
		return "acorde final sustentado e fade-out limpo"
	}
	return ""
}

func transicaoDoBeat(nome string, ultimo bool) string {
	if ultimo {
		return "fade para o conteúdo (ou corte seco, se for vinheta de canal)"
	}
	switch nome {
	case "Gancho":
		return "match cut do detalhe para o plano aberto"
	case "Virada":
		return "whip/expansão que desemboca no reveal"
	case "Logo reveal":
		return "sem corte: o logo apenas aquieta para a assinatura"
	default:
		return "corte no compasso da trilha"
	}
}

// GerarRoteiro é o comando principal: pedido -> roteiro completo.
func GerarRoteiro(p Pedido) (Roteiro, error) {
	if err := validar(&p); err != nil {
		return Roteiro{}, err
	}
	dur := arred1(p.DuracaoAlvoSeg)
	moldes := molde(dur)
	cameras := cameraPorTom[p.Tom]

	beats := make([]Beat, 0, len(moldes))
	inicio := 0.0
	for i, m := range moldes {
		fim := arred1(dur * m.fimFrac)
		if i == len(moldes)-1 {
			fim = dur
		}
		if fim <= inicio { // duração mínima viável por beat
			fim = arred1(inicio + 0.2)
		}
		b := Beat{
			Numero: i + 1, Nome: m.nome,
			InicioSeg: inicio, FimSeg: fim, DuracaoSeg: arred1(fim - inicio),
			InicioTC: timecode(inicio, p.FPS), FimTC: timecode(fim, p.FPS),
			Visual: visualDoBeat(m.nome, p), Audio: audioDoBeat(m.nome, p),
			Camera: cameras[i%len(cameras)], Transicao: transicaoDoBeat(m.nome, i == len(moldes)-1),
		}
		if m.nome == "Logo reveal" {
			b.TextoTela = p.Marca
		}
		if m.nome == "Assinatura" && p.Slogan != "" {
			b.TextoTela = p.Slogan
		}
		beats = append(beats, b)
		inicio = fim
	}

	// Logo reveal: beat próprio + hold da assinatura.
	var reveal LogoReveal
	for _, b := range beats {
		if b.Nome == "Logo reveal" {
			reveal = LogoReveal{
				BeatNumero: b.Numero, InicioSeg: b.InicioSeg, InicioTC: b.InicioTC,
				Tecnica: tecnicaReveal[p.Tom], HoldSeg: arred1(dur - b.InicioSeg),
				PosicaoPct: math.Round(b.InicioSeg/dur*1000) / 10,
			}
		}
	}

	perfil := trilhaPorTom[p.Tom]
	sync := []PontoSync{}
	for _, b := range beats {
		tipo := "entrada"
		desc := "entrada do beat " + b.Nome
		switch b.Nome {
		case "Virada":
			tipo, desc = "virada", "riser e respiração antes do reveal"
		case "Logo reveal":
			tipo, desc = "hit do logo", "hit principal: logo completo na tela"
		case "Assinatura":
			tipo, desc = "assinatura", "acorde final e início do fade-out"
		}
		sync = append(sync, PontoSync{b.InicioSeg, b.InicioTC, tipo, desc})
	}
	lufs := -16.0
	if p.Genero == "cinema" || p.Genero == "serie" {
		lufs = -23.0
	} else if p.Genero == "canal" || p.Genero == "produto" {
		lufs = -14.0
	}
	trilha := Trilha{
		Estilo: perfil.estilo, BPM: perfil.bpm, Tonalidade: perfil.tonalidade,
		Instrumentos: perfil.instrumentos, Energia: perfil.energia,
		LoudnessLUFS: lufs, FadeOutSeg: arred1(math.Max(0.3, dur*0.06)),
		Sincronia: sync,
	}

	cortes := make([]Corte, 0, 3)
	for _, alvo := range []float64{5, 15, 30} {
		partes := make([]float64, len(beats))
		soma := 0.0
		for i, b := range beats {
			if i == len(beats)-1 {
				partes[i] = arred1(alvo - soma)
			} else {
				partes[i] = arred1(alvo * b.DuracaoSeg / dur)
				soma += partes[i]
			}
		}
		nota := "mesma estrutura, beats reescalados proporcionalmente"
		if alvo == dur {
			nota = "é a própria duração do roteiro"
		} else if alvo < dur {
			nota = "versão enxuta: proteja o hold do logo ao cortar"
		} else {
			nota = "versão estendida: dê o tempo extra a Mundo da marca e Construção"
		}
		cortes = append(cortes, Corte{fmt.Sprintf("corte de %gs", alvo), alvo, partes, nota})
	}

	// Alertas e nota de direção.
	alertas := []string{}
	nota := 100
	faixa := faixaIdeal[p.Genero]
	if dur < faixa[0] || dur > faixa[1] {
		alertas = append(alertas, fmt.Sprintf("duração de %gs fora da faixa típica de %s (%g–%gs): confira se é intencional", dur, p.Genero, faixa[0], faixa[1]))
		nota -= 10
	}
	if reveal.HoldSeg < 1.2 {
		alertas = append(alertas, fmt.Sprintf("hold do logo de apenas %.1fs: abaixo de 1,2s a marca não fixa — alongue reveal/assinatura", reveal.HoldSeg))
		nota -= 15
	}
	if p.Slogan == "" {
		alertas = append(alertas, "sem slogan: a assinatura fica só com o logo (funciona, mas perde a frase memorável)")
		nota -= 5
	} else if n := len(strings.Fields(p.Slogan)); n > 6 {
		alertas = append(alertas, fmt.Sprintf("slogan com %d palavras: acima de 6, ninguém lê na assinatura — encurte", n))
		nota -= 10
	}
	if len(p.Elementos) == 0 {
		alertas = append(alertas, "nenhum elemento visual informado: o roteiro usa símbolos genéricos da marca")
		nota -= 10
	}
	if len(p.Paleta) >= 2 {
		dif := math.Abs(luminancia(p.Paleta[0]) - luminancia(p.Paleta[1]))
		if dif < 0.25 {
			alertas = append(alertas, fmt.Sprintf("contraste baixo entre %s e %s (Δluminância %.2f): o logo pode sumir no fundo", p.Paleta[0], p.Paleta[1], dif))
			nota -= 15
		}
	} else {
		alertas = append(alertas, "paleta com uma cor só: defina ao menos fundo + cor do logo")
		nota -= 5
	}
	if p.Formato == "9:16" && (p.Genero == "cinema" || p.Genero == "serie") {
		alertas = append(alertas, "formato vertical 9:16 para cinema/série: provavelmente é corte para redes — gere também o 16:9")
		nota -= 5
	}
	if nota < 0 {
		nota = 0
	}

	return Roteiro{
		Marca: p.Marca, Slogan: p.Slogan, Genero: p.Genero, Tom: p.Tom,
		Formato: p.Formato, FPS: p.FPS, DuracaoSeg: dur,
		Frames: int(math.Round(dur * float64(p.FPS))),
		Beats:  beats, LogoReveal: reveal, Trilha: trilha, Cortes: cortes,
		Paleta: p.Paleta, Nota: nota, Alertas: alertas,
	}, nil
}

// PedidoDemo é a abertura fictícia fixa da demonstração.
func PedidoDemo() Pedido {
	return Pedido{
		Marca: "Luar Filmes", Slogan: "histórias que acendem a noite",
		Genero: "cinema", Tom: "epico", DuracaoAlvoSeg: 12,
		Formato: "21:9", FPS: 24,
		Paleta:    []string{"#14102E", "#E8B84B", "#B01E2E", "#F5EBD7"},
		Elementos: []string{"lua cheia", "feixe do projetor", "cortina de veludo"},
		Publico:   "plateia de cinema independente",
	}
}
