package main

import (
	"fmt"
	"html"
	"strings"
)

// Storyboard SVG e gráfico de linha do tempo, gerados pelo próprio
// código a partir do roteiro — determinísticos byte a byte.

func esc(s string) string { return html.EscapeString(s) }

// quebra texto em linhas de no máximo n runas, por palavras.
func quebrar(s string, n, maxLinhas int) []string {
	palavras := strings.Fields(s)
	linhas := []string{}
	atual := ""
	for _, p := range palavras {
		if atual != "" && len([]rune(atual))+1+len([]rune(p)) > n {
			linhas = append(linhas, atual)
			atual = p
			if len(linhas) == maxLinhas {
				return linhas
			}
		} else if atual == "" {
			atual = p
		} else {
			atual += " " + p
		}
	}
	if atual != "" && len(linhas) < maxLinhas {
		linhas = append(linhas, atual)
	}
	return linhas
}

// desenho simples e distinto por beat dentro do quadro do storyboard.
func desenhoBeat(b *strings.Builder, nome string, x, y, w, h float64, paleta []string) {
	fundo, destaque, acento, claro := paleta[0], paleta[1%len(paleta)], paleta[2%len(paleta)], paleta[len(paleta)-1]
	cx, cy := x+w/2, y+h/2
	fmt.Fprintf(b, `  <rect x="%.0f" y="%.0f" width="%.0f" height="%.0f" fill="%s"/>`+"\n", x, y, w, h, fundo)
	switch nome {
	case "Gancho":
		fmt.Fprintf(b, `  <polygon points="%.0f,%.0f %.0f,%.0f %.0f,%.0f" fill="%s" fill-opacity="0.55"/>`+"\n",
			x+18, y+h-14, cx, y+22, x+w-18, y+h-14, destaque)
		fmt.Fprintf(b, `  <circle cx="%.0f" cy="%.0f" r="17" fill="%s"/>`+"\n", cx, y+34, claro)
	case "Mundo da marca":
		for i := 0; i < 5; i++ {
			bx := x + 22 + float64(i)*(w-44)/4
			fmt.Fprintf(b, `  <circle cx="%.0f" cy="%.0f" r="4" fill="%s"/>`+"\n", bx, y+20, destaque)
		}
		fmt.Fprintf(b, `  <rect x="%.0f" y="%.0f" width="%.0f" height="%.0f" fill="%s"/>`+"\n", x+16, cy+6, w-32, h/2-20, acento)
		fmt.Fprintf(b, `  <circle cx="%.0f" cy="%.0f" r="15" fill="%s"/>`+"\n", cx, cy-16, claro)
	case "Construção":
		for i := 0; i < 4; i++ {
			bh := 22 + float64(i)*16
			fmt.Fprintf(b, `  <rect x="%.0f" y="%.0f" width="30" height="%.0f" fill="%s"/>`+"\n",
				x+34+float64(i)*56, y+h-16-bh, bh, []string{acento, destaque, claro, destaque}[i])
		}
	case "Respiro":
		fmt.Fprintf(b, `  <circle cx="%.0f" cy="%.0f" r="26" fill="none" stroke="%s" stroke-width="3"/>`+"\n", cx, cy, destaque)
		fmt.Fprintf(b, `  <circle cx="%.0f" cy="%.0f" r="5" fill="%s"/>`+"\n", cx, cy, claro)
	case "Virada":
		fmt.Fprintf(b, `  <path d="M %.0f %.0f A 46 46 0 1 1 %.0f %.0f" fill="none" stroke="%s" stroke-width="7"/>`+"\n",
			cx+44, cy-8, cx+10, cy+44, destaque)
		fmt.Fprintf(b, `  <polygon points="%.0f,%.0f %.0f,%.0f %.0f,%.0f" fill="%s"/>`+"\n",
			cx+2, cy+30, cx+26, cy+52, cx-12, cy+54, acento)
	case "Logo reveal":
		for i := 0; i < 9; i++ {
			bx := x + 26 + float64(i)*(w-52)/8
			fmt.Fprintf(b, `  <circle cx="%.0f" cy="%.0f" r="5" fill="%s"/>`+"\n", bx, y+16, destaque)
			fmt.Fprintf(b, `  <circle cx="%.0f" cy="%.0f" r="5" fill="%s"/>`+"\n", bx, y+h-16, destaque)
		}
		fmt.Fprintf(b, `  <circle cx="%.0f" cy="%.0f" r="19" fill="%s"/>`+"\n", cx, cy-14, claro)
		fmt.Fprintf(b, `  <rect x="%.0f" y="%.0f" width="%.0f" height="9" rx="4" fill="%s"/>`+"\n", cx-64, cy+16, 128.0, destaque)
	case "Assinatura":
		fmt.Fprintf(b, `  <circle cx="%.0f" cy="%.0f" r="15" fill="%s"/>`+"\n", cx, cy-24, claro)
		fmt.Fprintf(b, `  <rect x="%.0f" y="%.0f" width="%.0f" height="8" rx="4" fill="%s"/>`+"\n", cx-54, cy-2, 108.0, destaque)
		fmt.Fprintf(b, `  <rect x="%.0f" y="%.0f" width="%.0f" height="5" rx="2" fill="%s" fill-opacity="0.8"/>`+"\n", cx-40, cy+14, 80.0, claro)
	}
}

// StoryboardSVG: um quadro por beat, 3 por linha, com timecode e visual.
func StoryboardSVG(r Roteiro) string {
	const (
		largura = 960
		margem  = 36
		colunas = 3
		quadroW = 288.0
		quadroH = 150.0
		textoH  = 78.0
		espaco  = 12.0
		cabeca  = 92.0
	)
	linhas := (len(r.Beats) + colunas - 1) / colunas
	altura := int(cabeca + float64(linhas)*(quadroH+textoH+espaco) + 26)
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="Storyboard da abertura de %s">`+"\n",
		largura, altura, largura, altura, esc(r.Marca))
	fmt.Fprintf(&b, `  <rect width="%d" height="%d" fill="#17101F"/>`+"\n", largura, altura)
	// lâmpadas da marquise no topo
	for i := 0; i < 24; i++ {
		cor := "#E8B84B"
		if i%2 == 1 {
			cor = "#8A6A2A"
		}
		fmt.Fprintf(&b, `  <circle cx="%d" cy="18" r="6" fill="%s"/>`+"\n", 30+i*39, cor)
	}
	fmt.Fprintf(&b, `  <text x="%d" y="56" font-family="Georgia, serif" font-size="27" font-weight="bold" fill="#F5EBD7">Storyboard — %s</text>`+"\n", margem, esc(r.Marca))
	fmt.Fprintf(&b, `  <text x="%d" y="80" font-family="Georgia, serif" font-size="15" fill="#C9B48A">%s · tom %s · %gs a %d fps · formato %s · logo reveal aos %gs</text>`+"\n",
		margem, esc(r.Genero), esc(r.Tom), r.DuracaoSeg, r.FPS, esc(r.Formato), r.LogoReveal.InicioSeg)
	for i, beat := range r.Beats {
		col := float64(i % colunas)
		lin := float64(i / colunas)
		x := float64(margem) + col*(quadroW+espaco)
		y := cabeca + lin*(quadroH+textoH+espaco)
		desenhoBeat(&b, beat.Nome, x, y, quadroW, quadroH, r.Paleta)
		fmt.Fprintf(&b, `  <rect x="%.0f" y="%.0f" width="%.0f" height="%.0f" fill="none" stroke="#4A3A5E" stroke-width="2"/>`+"\n", x, y, quadroW, quadroH)
		fmt.Fprintf(&b, `  <text x="%.0f" y="%.0f" font-family="Georgia, serif" font-size="16" font-weight="bold" fill="#F5EBD7">%d · %s</text>`+"\n",
			x, y+quadroH+22, beat.Numero, esc(beat.Nome))
		fmt.Fprintf(&b, `  <text x="%.0f" y="%.0f" text-anchor="end" font-family="monospace" font-size="12" fill="#E8B84B">%s–%s · %gs</text>`+"\n",
			x+quadroW, y+quadroH+22, beat.InicioTC, beat.FimTC, beat.DuracaoSeg)
		for j, linha := range quebrar(beat.Visual, 46, 3) {
			fmt.Fprintf(&b, `  <text x="%.0f" y="%.0f" font-family="Georgia, serif" font-size="12.5" fill="#B8A888">%s</text>`+"\n",
				x, y+quadroH+42+float64(j)*16, esc(linha))
		}
	}
	b.WriteString("</svg>\n")
	return b.String()
}

// graficoSVG: linha do tempo da abertura da demo — faixa de beats
// proporcional às durações, marcador do logo reveal e pontos de
// sincronia da trilha, sob a marquise de lâmpadas.
func graficoSVG() string {
	r, _ := GerarRoteiro(PedidoDemo())
	const (
		largura = 820
		altura  = 460
		margemE = 44
		margemD = 44
		faixaY  = 176
		faixaH  = 86
	)
	util := float64(largura - margemE - margemD)
	cores := []string{"#5B3A8E", "#B01E2E", "#C75B2A", "#3F7D5A", "#E8B84B", "#7A4A21", "#4A3A5E"}
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="Linha do tempo da abertura de %s">`+"\n",
		largura, altura, largura, altura, esc(r.Marca))
	fmt.Fprintf(&b, `  <rect width="%d" height="%d" fill="#17101F"/>`+"\n", largura, altura)
	for i := 0; i < 20; i++ {
		cor := "#E8B84B"
		if i%2 == 1 {
			cor = "#8A6A2A"
		}
		fmt.Fprintf(&b, `  <circle cx="%d" cy="24" r="7" fill="%s"/>`+"\n", 34+i*40, cor)
	}
	b.WriteString(`  <text x="44" y="74" font-family="Georgia, serif" font-size="27" font-weight="bold" fill="#F5EBD7">ARA 844 · Vinhetas &amp; Aberturas</text>` + "\n")
	fmt.Fprintf(&b, `  <text x="44" y="100" font-family="Georgia, serif" font-size="16" fill="#C9B48A">Linha do tempo da abertura de %s — %gs, %d beats, trilha a %d BPM</text>`+"\n",
		esc(r.Marca), r.DuracaoSeg, len(r.Beats), r.Trilha.BPM)
	// cortinas laterais
	for _, x := range []int{0, largura - 26} {
		fmt.Fprintf(&b, `  <rect x="%d" y="118" width="26" height="300" fill="#7E1420"/>`+"\n", x)
		for i := 0; i < 3; i++ {
			fmt.Fprintf(&b, `  <rect x="%d" y="118" width="4" height="300" fill="#5E0E18"/>`+"\n", x+4+i*8)
		}
	}
	for i, beat := range r.Beats {
		x := float64(margemE) + util*beat.InicioSeg/r.DuracaoSeg
		w := util * beat.DuracaoSeg / r.DuracaoSeg
		fmt.Fprintf(&b, `  <rect x="%.1f" y="%d" width="%.1f" height="%d" fill="%s" stroke="#17101F" stroke-width="2"/>`+"\n",
			x, faixaY, w, faixaH, cores[i%len(cores)])
		for j, linha := range quebrar(beat.Nome, 12, 2) {
			fmt.Fprintf(&b, `  <text x="%.1f" y="%d" text-anchor="middle" font-family="Georgia, serif" font-size="13" font-weight="bold" fill="#FFF7E6">%s</text>`+"\n",
				x+w/2, faixaY+34+j*16, esc(linha))
		}
		fmt.Fprintf(&b, `  <text x="%.1f" y="%d" text-anchor="middle" font-family="monospace" font-size="11" fill="#FFF7E6">%gs</text>`+"\n",
			x+w/2, faixaY+faixaH-10, beat.DuracaoSeg)
		fmt.Fprintf(&b, `  <text x="%.1f" y="%d" font-family="monospace" font-size="11" fill="#C9B48A">%gs</text>`+"\n",
			x, faixaY+faixaH+20, beat.InicioSeg)
	}
	fmt.Fprintf(&b, `  <text x="%d" y="%d" text-anchor="end" font-family="monospace" font-size="11" fill="#C9B48A">%gs</text>`+"\n",
		largura-margemD, faixaY+faixaH+20, r.DuracaoSeg)
	// marcador do logo reveal
	rx := float64(margemE) + util*r.LogoReveal.InicioSeg/r.DuracaoSeg
	fmt.Fprintf(&b, `  <line x1="%.1f" y1="%d" x2="%.1f" y2="%d" stroke="#E8B84B" stroke-width="3"/>`+"\n", rx, faixaY-26, rx, faixaY+faixaH)
	fmt.Fprintf(&b, `  <polygon points="%.1f,%d %.1f,%d %.1f,%d" fill="#E8B84B"/>`+"\n", rx-8, faixaY-38, rx+8, faixaY-38, rx, faixaY-24)
	fmt.Fprintf(&b, `  <text x="%.1f" y="%d" text-anchor="middle" font-family="Georgia, serif" font-size="14" font-weight="bold" fill="#E8B84B">logo reveal · %gs · hold de %gs</text>`+"\n",
		rx, faixaY-46, r.LogoReveal.InicioSeg, r.LogoReveal.HoldSeg)
	// pontos de sincronia da trilha
	b.WriteString(`  <text x="44" y="330" font-family="Georgia, serif" font-size="15" fill="#F5EBD7">Sincronia da trilha</text>` + "\n")
	fmt.Fprintf(&b, `  <line x1="%d" y1="356" x2="%d" y2="356" stroke="#4A3A5E" stroke-width="2"/>`+"\n", margemE, largura-margemD)
	for _, s := range r.Trilha.Sincronia {
		x := float64(margemE) + util*s.TempoSeg/r.DuracaoSeg
		raio, cor := 5.0, "#C9B48A"
		if s.Tipo == "hit do logo" {
			raio, cor = 9, "#E8B84B"
		}
		fmt.Fprintf(&b, `  <circle cx="%.1f" cy="356" r="%.0f" fill="%s"/>`+"\n", x, raio, cor)
	}
	fmt.Fprintf(&b, `  <text x="44" y="392" font-family="Georgia, serif" font-size="14" fill="#B8A888">%s · %d BPM · %s · loudness sugerido %g LUFS · nota de direção %d/100</text>`+"\n",
		esc(r.Trilha.Estilo), r.Trilha.BPM, esc(r.Trilha.Tonalidade), r.Trilha.LoudnessLUFS, r.Nota)
	fmt.Fprintf(&b, `  <text x="44" y="420" font-family="Georgia, serif" font-size="13" font-style="italic" fill="#8A7A5E">«%s» — a cortina abre, o letreiro acende, a marca fica.</text>`+"\n", esc(r.Slogan))
	b.WriteString("</svg>\n")
	return b.String()
}
