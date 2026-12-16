package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
)

const versao = "1.0.0"

const ajuda = `ARA 844 — Vinhetas & Aberturas
A cortina abre, o letreiro acende e a marca fica: roteiros de abertura
(beats, logo reveal, trilha, storyboard) 100% locais (Go, só stdlib).

Uso:
  ara844 demo                            abertura fictícia da Luar Filmes
  ara844 roteiro <pedido.json>           roteiro completo em JSON
  ara844 storyboard <pedido.json> [saida.svg]
                                         storyboard SVG (padrão: storyboard.svg)
  ara844 grafico [arquivo]               linha do tempo da demo em SVG
                                         (padrão: assets/grafico.svg)
  ara844 serve [porta]                   marquise web em http://127.0.0.1:8440
  ara844 --version                       mostra a versão
  ara844 --help                          esta ajuda

Pedido JSON: marca, slogan, genero (cinema/serie/podcast/canal/evento/
produto), tom (epico/elegante/divertido/tenso/acolhedor/minimalista),
duracaoAlvoSeg (2..120), formato (16:9/9:16/1:1/4:5/21:9), fps
(24/25/30/60), paleta [#RRGGBB], elementos, publico.
Veja exemplo/abertura.json. Nada sai da máquina: servidor só em 127.0.0.1.
`

func falhar(codigo int, formato string, args ...any) {
	fmt.Fprintf(os.Stderr, "erro: "+formato+"\n", args...)
	os.Exit(codigo)
}

func lerPedido(caminho string) Pedido {
	dados, err := os.ReadFile(caminho)
	if err != nil {
		falhar(1, "%v", err)
	}
	var p Pedido
	dec := json.NewDecoder(bytes.NewReader(dados))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		falhar(2, "pedido JSON inválido em %s: %v", caminho, err)
	}
	return p
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(os.Stdout, ajuda)
	case "versao", "--version", "-v":
		fmt.Printf("ARA 844 Vinhetas & Aberturas %s\n", versao)
	case "demo":
		fmt.Print(rodarDemo())
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			falhar(1, "%v", err)
		}
		fmt.Printf("gráfico gravado em %s\n", destino)
	case "serve", "servir":
		porta := 8440
		if len(args) > 1 {
			p, err := strconv.Atoi(args[1])
			if err != nil || p < 1 || p > 65535 {
				falhar(2, "porta inválida: %s", args[1])
			}
			porta = p
		}
		if err := servir(porta); err != nil {
			falhar(1, "%v", err)
		}
	case "roteiro":
		if len(args) != 2 {
			falhar(2, "uso: ara844 roteiro <pedido.json>")
		}
		r, err := GerarRoteiro(lerPedido(args[1]))
		if err != nil {
			falhar(2, "%v", err)
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(r)
	case "storyboard":
		if len(args) < 2 || len(args) > 3 {
			falhar(2, "uso: ara844 storyboard <pedido.json> [saida.svg]")
		}
		destino := "storyboard.svg"
		if len(args) == 3 {
			destino = args[2]
		}
		r, err := GerarRoteiro(lerPedido(args[1]))
		if err != nil {
			falhar(2, "%v", err)
		}
		if err := os.WriteFile(destino, []byte(StoryboardSVG(r)), 0o644); err != nil {
			falhar(1, "%v", err)
		}
		fmt.Printf("storyboard de %s gravado em %s (%d quadros)\n", r.Marca, destino, len(r.Beats))
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n%s", args[0], ajuda)
		os.Exit(2)
	}
}
