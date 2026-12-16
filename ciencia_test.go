package main

import (
	"strings"
	"testing"
)

func TestCatalogoSeguroECompleto(t *testing.T) {
	if len(catalogo) != 6 {
		t.Fatalf("catálogo com %d experimentos, esperado 6", len(catalogo))
	}
	for _, e := range catalogo {
		if e.Pergunta == "" || e.HipoteseSugerida == "" || e.Seguranca == "" {
			t.Errorf("%s incompleto", e.ID)
		}
		if len(e.Controles) < 2 || len(e.Materiais) < 3 || len(e.Passos) < 3 {
			t.Errorf("%s sem controles/materiais/passos suficientes", e.ID)
		}
		if !strings.Contains(e.HipoteseSugerida, "então") {
			t.Errorf("%s: hipótese fora do formato se/então", e.ID)
		}
	}
}

func TestBuscarExperimento(t *testing.T) {
	if _, ok := BuscarExperimento("pendulo"); !ok {
		t.Error("pêndulo deveria existir")
	}
	if _, ok := BuscarExperimento("explosao"); ok {
		t.Error("experimento perigoso não pode existir no catálogo")
	}
}

func TestAnaliseDemo(t *testing.T) {
	a, err := Analisar(projetoDemo())
	if err != nil {
		t.Fatal(err)
	}
	if a.Total != 7 || a.Primeiro != 0.5 || a.Ultimo != 8.8 {
		t.Errorf("demo inesperada: %+v", a)
	}
	if a.TendenciaDia <= 1.3 || a.TendenciaDia >= 1.5 {
		t.Errorf("tendência %.3f fora do esperado (~1.39)", a.TendenciaDia)
	}
	if a.QualidadeDesenho != 100 {
		t.Errorf("desenho da demo deveria ser 100, foi %d (avisos %v)",
			a.QualidadeDesenho, a.Avisos)
	}
	if !strings.Contains(a.Veredito, "apoiam a hipótese") {
		t.Errorf("veredito inesperado: %s", a.Veredito)
	}
}

func TestVereditoContraHipotese(t *testing.T) {
	p := projetoDemo()
	p.EsperadoSobe = false
	a, err := Analisar(p)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(a.Veredito, "contra a hipótese") {
		t.Errorf("veredito inesperado: %s", a.Veredito)
	}
}

func TestPoucasObservacoesNaoConclui(t *testing.T) {
	p := projetoDemo()
	p.Observacoes = p.Observacoes[:2]
	a, err := Analisar(p)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(a.Veredito, "cedo") {
		t.Errorf("veredito inesperado: %s", a.Veredito)
	}
}

func TestDesenhoFracoGeraAvisos(t *testing.T) {
	pontos, avisos := AvaliarDesenho(Projeto{Titulo: "x"})
	if pontos > 20 {
		t.Errorf("desenho vazio com %d pontos", pontos)
	}
	if len(avisos) < 4 {
		t.Errorf("avisos insuficientes: %v", avisos)
	}
}

func TestAnalisarErros(t *testing.T) {
	if _, err := Analisar(Projeto{}); err == nil {
		t.Error("sem título deveria falhar")
	}
	if _, err := Analisar(Projeto{Titulo: "x"}); err == nil {
		t.Error("sem observações deveria falhar")
	}
}

func TestObservacoesForaDeOrdem(t *testing.T) {
	p := projetoDemo()
	p.Observacoes[0], p.Observacoes[6] = p.Observacoes[6], p.Observacoes[0]
	a, err := Analisar(p)
	if err != nil {
		t.Fatal(err)
	}
	if a.Primeiro != 0.5 || a.Ultimo != 8.8 {
		t.Errorf("ordenação falhou: %+v", a)
	}
}

func TestDemoEGraficoDeterministicos(t *testing.T) {
	if textoDemo() != textoDemo() {
		t.Error("demo não determinística")
	}
	svg := graficoSVG()
	if svg != graficoSVG() {
		t.Error("grafico não determinístico")
	}
	if !strings.HasPrefix(svg, "<svg ") || !strings.Contains(svg, "feijão") {
		t.Error("grafico inesperado")
	}
}
