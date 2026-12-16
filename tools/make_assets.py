#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) a partir da saída
REAL de `./bin/ara844 demo` — marca, beats, reveal, BPM e nota são os
que o programa imprime, parseados na hora. A cena é a marquise de
cinema: letreiro de lâmpadas, cortinas de veludo e a tela com o logo.
No GIF as lâmpadas piscam alternadas, a cortina abre e o logo acende."""
import re
import subprocess
import sys
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

RAIZ = Path(__file__).resolve().parent.parent
L, A = 820, 460
FD = "/usr/share/fonts/truetype/dejavu/"


def fonte(nome, tam):
    caminho = Path(FD + nome)
    if not caminho.exists():  # sem a itálica instalada, usa a serifada comum
        caminho = Path(FD + "DejaVuSerif.ttf")
    return ImageFont.truetype(str(caminho), tam)


SERIF = lambda t: fonte("DejaVuSerif.ttf", t)          # noqa: E731
SERIF_B = lambda t: fonte("DejaVuSerif-Bold.ttf", t)   # noqa: E731
SERIF_I = lambda t: fonte("DejaVuSerif-Italic.ttf", t)  # noqa: E731
MONO = lambda t: fonte("DejaVuSansMono.ttf", t)        # noqa: E731

FUNDO = (18, 11, 24)
MARQUISE = (36, 20, 54)
OURO = (232, 184, 75)
OURO_CLARO = (255, 233, 168)
OURO_APAGADO = (138, 106, 42)
VELUDO = (142, 22, 34)
VELUDO_ESCURO = (94, 14, 24)
VELUDO_CLARO = (165, 30, 44)
CREME = (245, 235, 215)
TELA = (10, 6, 16)


def ler_demo():
    saida = subprocess.run(
        [str(RAIZ / "bin" / "ara844"), "demo"],
        capture_output=True, text=True, check=True, cwd=RAIZ,
    ).stdout
    marca = re.search(r"marca: (.+?) · slogan: «(.+?)»", saida)
    beats = re.findall(r"^  (\d) · (.+?)\s+(\d\d:\d\d:\d\d)–(\d\d:\d\d:\d\d) \(\s*([\d.]+)s\)",
                       saida, re.M)
    reveal = re.search(r"logo reveal: beat (\d+), aos ([\d.]+)s .*hold de ([\d.]+)s", saida)
    bpm = re.search(r"(\d+) BPM", saida)
    nota = re.search(r"nota de direção: (\d+)/100", saida)
    if not (marca and len(beats) == 6 and reveal and bpm and nota):
        sys.exit("demo inesperada: não consegui parsear marca/beats/reveal/bpm/nota")
    return {
        "marca": marca.group(1), "slogan": marca.group(2),
        "beats": [(n, nome.strip(), dur) for n, nome, _i, _f, dur in beats],
        "reveal_beat": int(reveal.group(1)), "reveal_seg": reveal.group(2),
        "hold": reveal.group(3), "bpm": bpm.group(1), "nota": nota.group(1),
    }


def lampadas(d, y, fase):
    for i in range(22):
        x = 46 + i * 34
        acesa = (i + fase) % 2 == 0
        cor = OURO_CLARO if acesa else OURO_APAGADO
        if acesa:
            d.ellipse([x - 11, y - 11, x + 11, y + 11], fill=(255, 214, 110, 70))
        d.ellipse([x - 6, y - 6, x + 6, y + 6], fill=cor)


def cortina(d, x0, x1, y0, y1):
    """Veludo com dobras verticais e franja dourada embaixo."""
    if x1 - x0 < 8:
        return
    largura = x1 - x0
    for x in range(int(x0), int(x1), 4):
        t = ((x - x0) % 52) / 52
        cor = VELUDO if t < 0.45 else (VELUDO_ESCURO if t < 0.75 else VELUDO_CLARO)
        d.line([(x, y0), (x, y1)], fill=cor, width=4)
    for x in range(int(x0), int(x1), 12):
        d.rectangle([x, y1 - 14, x + 6, y1], fill=OURO if (x // 12) % 2 else (184, 137, 46))
    d.line([(x0, y0), (x0, y1)], fill=VELUDO_ESCURO, width=3)
    d.line([(x1, y0), (x1, y1)], fill=VELUDO_ESCURO, width=3)
    _ = largura


def cena(dados, abertura=1.0, fase=0):
    img = Image.new("RGB", (L, A), FUNDO)
    d = ImageDraw.Draw(img, "RGBA")
    # marquise com letreiro
    d.rounded_rectangle([26, 14, 794, 118], 14, fill=MARQUISE, outline=OURO, width=3)
    lampadas(d, 32, fase)
    lampadas(d, 100, fase + 1)
    d.text((410, 40), "ARA 844", font=SERIF_B(32), fill=OURO_CLARO, anchor="ma")
    d.text((410, 75), "Vinhetas & Aberturas — hoje: a sua marca em cartaz",
           font=SERIF_I(15), fill=(232, 207, 160), anchor="ma")
    # palco e tela
    d.rounded_rectangle([60, 134, 760, 372], 8, fill=TELA, outline=(58, 36, 16), width=6)
    # feixe do projetor + lua na tela
    d.polygon([(410, 356), (250, 180), (570, 180)], fill=(255, 233, 168, 26))
    # logo acende conforme a abertura passa do reveal
    brilho = max(0.0, min(1.0, (abertura - 0.55) / 0.35))
    if brilho > 0:
        lua_r = 17 + 6 * brilho
        d.ellipse([410 - lua_r, 208 - lua_r, 410 + lua_r, 208 + lua_r],
                  fill=tuple(int(90 + 165 * brilho) for _ in range(3)))
        cor_logo = tuple(int(c * (0.25 + 0.75 * brilho)) for c in OURO_CLARO)
        d.text((410, 238), dados["marca"].upper(), font=SERIF_B(40), fill=cor_logo, anchor="ma")
        d.text((410, 286), dados["slogan"], font=SERIF_I(16),
               fill=tuple(int(c * (0.3 + 0.7 * brilho)) for c in CREME), anchor="ma")
        d.text((410, 318), f"logo reveal aos {dados['reveal_seg']}s · hold de {dados['hold']}s",
               font=MONO(12), fill=(184, 168, 136), anchor="ma")
    else:
        d.text((410, 240), "· a cortina está abrindo ·", font=SERIF_I(17),
               fill=(150, 132, 104), anchor="ma")
    # bandô e cortinas (abertura 0=fechada, 1=aberta)
    meia = 350
    fechada = meia * (1 - abertura * 0.86)
    cortina(d, 64, 64 + fechada, 168, 368)
    cortina(d, 756 - fechada, 756, 168, 368)
    for x in range(64, 756, 30):
        cor = VELUDO if (x // 30) % 2 else VELUDO_ESCURO
        d.rectangle([x, 138, min(x + 30, 756), 172], fill=cor)
    d.line([(64, 172), (756, 172)], fill=OURO, width=4)
    # programa: cartões dos beats
    x = 34
    for n, nome, dur in dados["beats"]:
        destaque = int(n) == dados["reveal_beat"]
        d.rounded_rectangle([x, 388, x + 118, 440], 6,
                            fill=(58, 38, 12) if destaque else (30, 18, 41),
                            outline=OURO if destaque else (74, 58, 94), width=2)
        d.text((x + 59, 392), n, font=SERIF_B(17),
               fill=OURO_CLARO if destaque else (176, 30, 46), anchor="ma")
        rotulo = nome if len(nome) <= 14 else nome[:13] + "…"
        d.text((x + 59, 412), rotulo, font=SERIF(11.5), fill=CREME, anchor="ma")
        d.text((x + 59, 425), f"{dur}s", font=MONO(10), fill=(184, 168, 136), anchor="ma")
        x += 126
    d.text((786, 446), f"trilha {dados['bpm']} BPM · nota {dados['nota']}/100",
           font=MONO(11), fill=OURO, anchor="ra")
    return img


def main():
    dados = ler_demo()
    (RAIZ / "assets").mkdir(exist_ok=True)
    cena(dados, abertura=1.0, fase=0).save(RAIZ / "assets" / "print.png")
    quadros = []
    for i in range(16):
        t = i / 15
        abertura = min(1.0, t * 1.25)
        quadros.append(cena(dados, abertura=abertura, fase=i % 2))
    quadros[0].save(RAIZ / "assets" / "demo.gif", save_all=True,
                    append_images=quadros[1:], duration=150, loop=0)
    print("assets/print.png e assets/demo.gif gerados (820x460, cortina abrindo em 16 quadros)")


if __name__ == "__main__":
    main()
