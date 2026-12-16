package main

import (
	"math"
	"strings"
	"testing"
)

func TestDemoRoteiroCompleto(t *testing.T) {
	r, err := GerarRoteiro(PedidoDemo())
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Beats) != 6 || r.DuracaoSeg != 12 || r.Frames != 288 {
		t.Fatalf("demo inesperada: %d beats, %gs, %d frames", len(r.Beats), r.DuracaoSeg, r.Frames)
	}
	// beats contíguos somando a duração exata
	soma := 0.0
	for i, b := range r.Beats {
		if i > 0 && b.InicioSeg != r.Beats[i-1].FimSeg {
			t.Fatalf("buraco entre beats %d e %d", i, i+1)
		}
		soma += b.DuracaoSeg
		if b.Visual == "" || b.Camera == "" || b.Audio == "" || b.Transicao == "" {
			t.Fatalf("beat %d incompleto: %+v", b.Numero, b)
		}
	}
	if math.Abs(soma-12) > 0.001 || r.Beats[5].FimSeg != 12 {
		t.Fatalf("soma dos beats = %v", soma)
	}
	if r.Beats[0].InicioTC != "00:00:00" || r.Beats[5].FimTC != "00:12:00" {
		t.Fatalf("timecodes: %s .. %s", r.Beats[0].InicioTC, r.Beats[5].FimTC)
	}
}

func TestLogoRevealEHold(t *testing.T) {
	r, _ := GerarRoteiro(PedidoDemo())
	if r.LogoReveal.BeatNumero != 5 || r.LogoReveal.InicioSeg != 8.2 {
		t.Fatalf("reveal = %+v", r.LogoReveal)
	}
	if math.Abs(r.LogoReveal.HoldSeg-3.8) > 0.001 {
		t.Fatalf("hold = %v, esperado 3.8", r.LogoReveal.HoldSeg)
	}
	if !strings.Contains(r.LogoReveal.Tecnica, "marquise") {
		t.Fatalf("técnica épica inesperada: %s", r.LogoReveal.Tecnica)
	}
	if r.Beats[4].TextoTela != "Luar Filmes" || r.Beats[5].TextoTela != "histórias que acendem a noite" {
		t.Fatalf("texto de tela: %q / %q", r.Beats[4].TextoTela, r.Beats[5].TextoTela)
	}
}

func TestEstruturasCurtaELonga(t *testing.T) {
	curto, err := GerarRoteiro(Pedido{Marca: "Canal X", Genero: "canal", Tom: "divertido", DuracaoAlvoSeg: 4})
	if err != nil {
		t.Fatal(err)
	}
	if len(curto.Beats) != 4 || curto.Beats[3].FimSeg != 4 {
		t.Fatalf("curto: %d beats fim %v", len(curto.Beats), curto.Beats[len(curto.Beats)-1].FimSeg)
	}
	if curto.FPS != 30 { // canal ganha 30 fps por padrão
		t.Fatalf("fps padrão de canal = %d", curto.FPS)
	}
	longo, err := GerarRoteiro(Pedido{Marca: "Série Y", Genero: "serie", Tom: "tenso", DuracaoAlvoSeg: 30})
	if err != nil {
		t.Fatal(err)
	}
	if len(longo.Beats) != 7 || longo.Beats[3].Nome != "Respiro" || longo.Beats[6].FimSeg != 30 {
		t.Fatalf("longo: %+v", longo.Beats)
	}
}

func TestTrilhaESincronia(t *testing.T) {
	r, _ := GerarRoteiro(PedidoDemo())
	if r.Trilha.BPM != 84 || r.Trilha.LoudnessLUFS != -23 {
		t.Fatalf("trilha demo: %+v", r.Trilha)
	}
	if len(r.Trilha.Sincronia) != len(r.Beats) {
		t.Fatalf("sincronia = %d pontos", len(r.Trilha.Sincronia))
	}
	achouHit := false
	for _, s := range r.Trilha.Sincronia {
		if s.Tipo == "hit do logo" && s.TempoSeg == r.LogoReveal.InicioSeg {
			achouHit = true
		}
	}
	if !achouHit {
		t.Fatal("hit do logo não sincroniza com o reveal")
	}
	canal, _ := GerarRoteiro(Pedido{Marca: "C", Genero: "canal", Tom: "divertido", DuracaoAlvoSeg: 5})
	if canal.Trilha.LoudnessLUFS != -14 || canal.Trilha.BPM != 112 {
		t.Fatalf("trilha canal: %+v", canal.Trilha)
	}
}

func TestCortesSomamAlvo(t *testing.T) {
	r, _ := GerarRoteiro(PedidoDemo())
	if len(r.Cortes) != 3 {
		t.Fatalf("cortes = %d", len(r.Cortes))
	}
	for _, c := range r.Cortes {
		soma := 0.0
		for _, v := range c.BeatsSeg {
			soma += v
		}
		if math.Abs(soma-c.DuracaoSeg) > 0.001 || len(c.BeatsSeg) != len(r.Beats) {
			t.Fatalf("corte %s soma %v", c.Nome, soma)
		}
	}
}

func TestAlertasENota(t *testing.T) {
	// slogan longo, sem elementos, paleta sem contraste, duração fora da faixa
	r, err := GerarRoteiro(Pedido{
		Marca: "Marca Z", Slogan: "uma frase muito longa que ninguém consegue ler na tela",
		Genero: "canal", Tom: "elegante", DuracaoAlvoSeg: 30,
		Paleta: []string{"#808080", "#8A8A8A"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Alertas) < 4 || r.Nota >= 70 {
		t.Fatalf("alertas=%v nota=%d", r.Alertas, r.Nota)
	}
	// demo bem-comportada: nota cheia, sem alertas
	demo, _ := GerarRoteiro(PedidoDemo())
	if demo.Nota != 100 || len(demo.Alertas) != 0 {
		t.Fatalf("demo nota=%d alertas=%v", demo.Nota, demo.Alertas)
	}
}

func TestValidacao(t *testing.T) {
	invalidos := []Pedido{
		{Genero: "cinema"}, // sem marca
		{Marca: "X", Genero: "teatro"},
		{Marca: "X", Tom: "maluco"},
		{Marca: "X", DuracaoAlvoSeg: 1},
		{Marca: "X", DuracaoAlvoSeg: 200},
		{Marca: "X", Formato: "3:2"},
		{Marca: "X", FPS: 12},
		{Marca: "X", Paleta: []string{"vermelho"}},
		{Marca: "X", Elementos: []string{"a", "b", "c", "d", "e", "f", "g", "h", "i"}},
	}
	for i, p := range invalidos {
		if _, err := GerarRoteiro(p); err == nil {
			t.Fatalf("pedido inválido %d aceito: %+v", i, p)
		}
	}
	// acentos e maiúsculas normalizam
	r, err := GerarRoteiro(Pedido{Marca: "X", Genero: "Série", Tom: "ÉPICO", DuracaoAlvoSeg: 20})
	if err != nil || r.Genero != "serie" || r.Tom != "epico" {
		t.Fatalf("normalização: %+v err=%v", r, err)
	}
}

func TestStoryboardEGraficoDeterministicos(t *testing.T) {
	r, _ := GerarRoteiro(PedidoDemo())
	sb1, sb2 := StoryboardSVG(r), StoryboardSVG(r)
	if sb1 != sb2 {
		t.Fatal("storyboard não determinístico")
	}
	for _, trecho := range []string{"Storyboard — Luar Filmes", "Logo reveal", "00:08:05", "<svg"} {
		if !strings.Contains(sb1, trecho) {
			t.Fatalf("storyboard sem %q", trecho)
		}
	}
	g1, g2 := graficoSVG(), graficoSVG()
	if g1 != g2 {
		t.Fatal("gráfico não determinístico")
	}
	for _, trecho := range []string{"ARA 844", "logo reveal", "84 BPM", "Luar Filmes"} {
		if !strings.Contains(g1, trecho) {
			t.Fatalf("gráfico sem %q", trecho)
		}
	}
	// marca com caracteres de XML é escapada
	r2, _ := GerarRoteiro(Pedido{Marca: "A<B> & C", DuracaoAlvoSeg: 8})
	if strings.Contains(StoryboardSVG(r2), "A<B>") {
		t.Fatal("storyboard não escapou a marca")
	}
}

func TestDemoDeterministica(t *testing.T) {
	d1, d2 := rodarDemo(), rodarDemo()
	if d1 != d2 {
		t.Fatal("demo não determinística")
	}
	for _, trecho := range []string{"Luar Filmes", "logo reveal: beat 5", "84 BPM", "nota de direção: 100/100"} {
		if !strings.Contains(d1, trecho) {
			t.Fatalf("demo sem %q:\n%s", trecho, d1)
		}
	}
}
