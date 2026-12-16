package main

import "fmt"

// Demonstração determinística e offline: feijão na luz, 7 dias de
// observações fictícias fixas.
func projetoDemo() Projeto {
	return Projeto{
		Titulo:       "Feijão na janela (grupo luz)",
		Pergunta:     "Plantas de feijão crescem mais rápido com luz do Sol ou na sombra?",
		Hipotese:     "Se o feijão receber luz direta, então crescerá mais alto em 7 dias.",
		Independente: "quantidade de luz (Sol direto × sombra)",
		Dependente:   "altura da planta em cm",
		Controles:    []string{"mesma quantidade de água", "mesmo copo e algodão", "feijões do mesmo pacote"},
		EsperadoSobe: true,
		Observacoes: []Observacao{
			{Dia: 1, Valor: 0.5, Nota: "primeira raiz"},
			{Dia: 2, Valor: 1.2},
			{Dia: 3, Valor: 2.4, Nota: "caule apareceu"},
			{Dia: 4, Valor: 3.9},
			{Dia: 5, Valor: 5.6, Nota: "primeiras folhas"},
			{Dia: 6, Valor: 7.1},
			{Dia: 7, Valor: 8.8, Nota: "folhas abertas"},
		},
	}
}

func textoDemo() string {
	p := projetoDemo()
	a, err := Analisar(p)
	if err != nil {
		return "erro na demo: " + err.Error()
	}
	return fmt.Sprintf(`ARA 136 Ciência para Curiosos — demonstração offline (referência %s)
Catálogo: %d experimentos caseiros seguros

== %s ==
Pergunta: %s
Hipótese: %s
Observações: %d dias · altura %.1f cm → %.1f cm (variação %+.1f%%)
Média: %.2f cm · tendência %+.3f cm/dia · desenho %d/100
Veredito: %s`,
		dataReferencia, len(catalogo), p.Titulo, p.Pergunta, p.Hipotese,
		a.Total, a.Primeiro, a.Ultimo, a.VariacaoPct,
		a.Media, a.TendenciaDia, a.QualidadeDesenho, a.Veredito)
}
