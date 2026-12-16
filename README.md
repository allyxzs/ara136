<p align="center"><img src="assets/demo.gif" alt="ARA 136 Ciência para Curiosos em ação: frasco borbulhando e curva de crescimento" width="820"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo do ARA 136" width="96"></p>

<h1 align="center">ARA 136 — Ciência para Curiosos</h1>

<p align="center"><b>Método científico e experimentos caseiros seguros, do desenho ao veredito.</b></p>

<p align="center">Família ARA 1xx · Fundamentos &amp; Aprendizado · Go (só biblioteca padrão) · 127.0.0.1:1360</p>

## O que faz

Um laboratório de bolso para curiosos de todas as idades:

1. **Escolha um experimento** do catálogo seguro (feijão e luz, gelo e sal,
   pêndulo caseiro, evaporação e vento, cristais de sal, som e distância),
   cada um com pergunta, hipótese sugerida, variáveis, controles, materiais,
   passos e nota de segurança;
2. **Monte o desenho**: pergunta de pesquisa, hipótese no formato
   "se…, então…", variável independente (o que muda), dependente (o que
   mede) e controles (o que fica igual) — o agente dá uma **nota de
   qualidade do desenho** de 0 a 100 com avisos do que melhorar;
3. **Registre observações** dia a dia e **analise**: média, mínimo, máximo,
   variação percentual, **tendência por dia** (regressão linear) e um
   **veredito** honesto — inclusive quando os dados vão contra a hipótese,
   porque isso também é ciência.

> **Ressalva de segurança:** só entram experimentos caseiros seguros — nada
> de fogo, produtos de limpeza, tomada ou materiais perigosos. Água quente
> e circuitos com pilha pedem um adulto por perto, e cada experimento do
> catálogo traz sua nota de segurança. O agente não substitui a supervisão
> de um adulto nem orientações de um professor.

## Demonstração (saída real, conferida)

```text
$ ./bin/ara136 demo
ARA 136 Ciência para Curiosos — demonstração offline (referência 2026-12-16)
Catálogo: 6 experimentos caseiros seguros

== Feijão na janela (grupo luz) ==
Pergunta: Plantas de feijão crescem mais rápido com luz do Sol ou na sombra?
Hipótese: Se o feijão receber luz direta, então crescerá mais alto em 7 dias.
Observações: 7 dias · altura 0.5 cm → 8.8 cm (variação +1660.0%)
Média: 4.21 cm · tendência +1.425 cm/dia · desenho 100/100
Veredito: Os dados apoiam a hipótese: tendência de +1.42 por dia, na direção prevista. Repita o experimento para confirmar.
```

<p align="center"><img src="assets/print.png" alt="Interface do ARA 136: teal escuro, vidro, neon lima e frasco-herói" width="820"></p>

<p align="center"><img src="assets/grafico.svg" alt="Curva de crescimento do feijão gerada pelo próprio código" width="820"></p>

## Como rodar

Requer Go 1.22+. Zero dependências.

```sh
./bin/ara136 demo                                      # demonstração offline
./bin/ara136 catalogo                                  # experimentos seguros em JSON
./bin/ara136 experimento exemplo/experimento-exemplo.json
./bin/ara136 grafico assets/grafico.svg                # gráfico determinístico
./bin/ara136 serve                                     # http://127.0.0.1:1360
make check                                             # testes + diff do gráfico + demo + exemplo
```

Na interface web (teal escuro, vidro fosco, neon lima), o herói é o
**frasco de laboratório** com a hipótese dentro e bolhas subindo; ao lado,
o catálogo seguro, o formulário de montagem, a tabela de observações e os
números grandes da análise.

## API local

| Rota | Descrição |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara136","porta":1360}` |
| `GET /api/demo` | catálogo + projeto e análise da demonstração |
| `GET /api/catalogo` | experimentos seguros |
| `POST /api/analisar` | corpo com o projeto completo → estatísticas, qualidade do desenho, avisos e veredito |

## Testes

```sh
go test ./... -count=1   # ou: make test (com go vet)
```

Cobrem o catálogo completo e seguro, a análise da demo (tendência, nota
100, veredito), veredito contra a hipótese, poucas observações, desenho
fraco com avisos, ordenação das observações, demo/gráfico determinísticos
e o servidor (health, página, demo, POST e erros).

## Privacidade

Local e privado por desenho: o servidor escuta só em `127.0.0.1:1360`, sem
CDN, telemetria ou chamadas externas. Observações e cadernos de experimento
ficam na sua máquina.

## Estrutura

```text
ciencia.go       catálogo seguro, avaliação do desenho e análise dos dados
demo.go          projeto fictício fixo (feijão, 7 dias) e demonstração
grafico.go       curva de crescimento em SVG, gerada pelo próprio código
pagina.go        interface frasco-herói (teal/vidro/lima)
web.go           HTTP local 127.0.0.1:1360
main.go          CLI
exemplo/         experimento-exemplo.json (pêndulo)
tools/           make_assets.py (logo, print e demo.gif com PIL)
```

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
