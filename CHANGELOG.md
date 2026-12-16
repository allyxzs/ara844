# Changelog

## 1.0.0 — 2026-12-16

- Primeira versão do ARA 844 — Vinhetas & Aberturas (família 8xx
  Criação & Mídia).
- Núcleo Go só com biblioteca padrão: roteiro de abertura a partir de
  pedido JSON (marca, gênero, tom, duração, formato, fps, paleta,
  elementos) com beats e timecodes somando a duração exata (4, 6 ou 7
  beats conforme a duração), logo reveal com técnica por tom e hold,
  trilha sugerida (BPM, tonalidade, instrumentos, loudness por gênero,
  pontos de sincronia), cortes de 5s/15s/30s, alertas de direção, nota
  de qualidade e storyboard SVG gerado pelo próprio código.
- CLI: `demo`, `roteiro`, `storyboard`, `grafico`, `serve`, `--version`.
- Interface web em marquise de cinema com cortina de veludo
  (127.0.0.1:8440): letreiro de lâmpadas piscando, prévia beat a beat
  com a cortina abrindo, bilheteria do pedido, programa da sessão e
  storyboard.
