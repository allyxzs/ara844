package main

import (
	"fmt"
	"strings"
)

// Demo determinística e offline: a abertura fictícia da Luar Filmes,
// mesmos beats, timecodes e nota em qualquer máquina.
func rodarDemo() string {
	r, err := GerarRoteiro(PedidoDemo())
	if err != nil {
		return "erro na demo: " + err.Error() + "\n"
	}
	var b strings.Builder
	b.WriteString("ARA 844 — Vinhetas & Aberturas · sessão de demonstração\n")
	b.WriteString("A cortina abre e o letreiro acende: roteiro de abertura 100% local.\n\n")
	fmt.Fprintf(&b, "marca: %s · slogan: «%s»\n", r.Marca, r.Slogan)
	fmt.Fprintf(&b, "%s · tom %s · formato %s · %gs a %d fps (%d frames)\n\n",
		r.Genero, r.Tom, r.Formato, r.DuracaoSeg, r.FPS, r.Frames)
	b.WriteString("beats da abertura:\n")
	for _, beat := range r.Beats {
		fmt.Fprintf(&b, "  %d · %-14s %s–%s (%4.1fs) %s\n",
			beat.Numero, beat.Nome, beat.InicioTC, beat.FimTC, beat.DuracaoSeg, beat.Visual)
	}
	fmt.Fprintf(&b, "\nlogo reveal: beat %d, aos %gs (%s, %.1f%% da abertura), hold de %gs\n",
		r.LogoReveal.BeatNumero, r.LogoReveal.InicioSeg, r.LogoReveal.InicioTC,
		r.LogoReveal.PosicaoPct, r.LogoReveal.HoldSeg)
	fmt.Fprintf(&b, "técnica: %s\n", r.LogoReveal.Tecnica)
	fmt.Fprintf(&b, "\ntrilha sugerida: %s · %d BPM · %s · %g LUFS\n",
		r.Trilha.Estilo, r.Trilha.BPM, r.Trilha.Tonalidade, r.Trilha.LoudnessLUFS)
	fmt.Fprintf(&b, "instrumentos: %s\n", strings.Join(r.Trilha.Instrumentos, ", "))
	b.WriteString("sincronia:")
	for _, s := range r.Trilha.Sincronia {
		fmt.Fprintf(&b, " %gs=%s ·", s.TempoSeg, s.Tipo)
	}
	b.WriteString("\n\ncortes derivados:\n")
	for _, c := range r.Cortes {
		partes := make([]string, len(c.BeatsSeg))
		for i, v := range c.BeatsSeg {
			partes[i] = fmt.Sprintf("%g", v)
		}
		fmt.Fprintf(&b, "  %s: beats de %ss — %s\n", c.Nome, strings.Join(partes, "/"), c.Nota)
	}
	fmt.Fprintf(&b, "\nnota de direção: %d/100 · alertas: %d\n", r.Nota, len(r.Alertas))
	for _, a := range r.Alertas {
		fmt.Fprintf(&b, "  ! %s\n", a)
	}
	return b.String()
}
