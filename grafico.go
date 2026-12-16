package main

import (
	"fmt"
	"strings"
)

// graficoSVG desenha a curva de crescimento da demo (determinístico).
func graficoSVG() string {
	p := projetoDemo()
	a, _ := Analisar(p)
	const L, A = 860, 460
	const x0, y0, largura, altura = 90, 360, 680, 240
	maximo := a.Maximo
	if maximo <= 0 {
		maximo = 1
	}
	pontos := make([]string, 0, len(p.Observacoes))
	circulos := strings.Builder{}
	for _, o := range p.Observacoes {
		x := x0 + (o.Dia-1)*largura/6
		y := y0 - int(o.Valor/maximo*altura)
		pontos = append(pontos, fmt.Sprintf("%d,%d", x, y))
		fmt.Fprintf(&circulos,
			"<circle cx=\"%d\" cy=\"%d\" r=\"7\" fill=\"#a3e635\" stroke=\"#0b2422\" stroke-width=\"2\"/>"+
				"<text x=\"%d\" y=\"%d\" font-family=\"sans-serif\" font-size=\"14\" fill=\"#d9f99d\" text-anchor=\"middle\">%.1f</text>"+
				"<text x=\"%d\" y=\"%d\" font-family=\"sans-serif\" font-size=\"13\" fill=\"#8fb8ad\" text-anchor=\"middle\">dia %d</text>",
			x, y, x, y-16, o.Valor, x, y0+26, o.Dia)
	}
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="Crescimento do feijão na demonstração">
<rect width="%d" height="%d" fill="#0b2422"/>
<text x="48" y="56" font-family="sans-serif" font-size="27" font-weight="bold" fill="#ecfdf5">Ciência para Curiosos — o feijão da demo</text>
<text x="48" y="86" font-family="sans-serif" font-size="16" fill="#8fb8ad">ARA 136 · altura em cm por dia · tendência %+.2f cm/dia · variação %+.1f%%</text>
<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#2f5d55" stroke-width="2"/>
<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#2f5d55" stroke-width="2"/>
<polyline points="%s" fill="none" stroke="#a3e635" stroke-width="4" stroke-linejoin="round" stroke-linecap="round"/>
%s
<text x="48" y="438" font-family="sans-serif" font-size="13" fill="#6f9a8e">Gerado localmente pelo comando grafico · experimento seguro, dados fictícios da demo</text>
</svg>
`, L, A, L, A, L, A, a.TendenciaDia, a.VariacaoPct,
		x0, y0-altura-20, x0, y0, x0, y0, x0+largura+20, y0,
		strings.Join(pontos, " "), circulos.String())
}
