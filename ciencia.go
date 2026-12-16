// ARA 136 — Ciência para Curiosos: núcleo local.
//
// Método científico aplicado a experimentos caseiros SEGUROS: montar
// o desenho (pergunta, hipótese, variáveis e controles), registrar
// observações e analisar os dados (média, tendência, veredito).
// Nenhum experimento perigoso entra no catálogo.
package main

import (
	"fmt"
	"math"
	"strings"
)

const dataReferencia = "2026-12-16"

type Experimento struct {
	ID               string   `json:"id"`
	Nome             string   `json:"nome"`
	Area             string   `json:"area"`
	Pergunta         string   `json:"pergunta"`
	HipoteseSugerida string   `json:"hipotese_sugerida"`
	Independente     string   `json:"variavel_independente"`
	Dependente       string   `json:"variavel_dependente"`
	Controles        []string `json:"controles"`
	Materiais        []string `json:"materiais"`
	Passos           []string `json:"passos"`
	Seguranca        string   `json:"seguranca"`
	Dias             int      `json:"dias"`
}

var catalogo = []Experimento{
	{
		ID: "feijao-e-luz", Nome: "Feijão e luz", Area: "Biologia",
		Pergunta:         "Plantas de feijão crescem mais rápido com luz do Sol ou na sombra?",
		HipoteseSugerida: "Se o feijão receber luz direta, então crescerá mais alto em 7 dias.",
		Independente:     "quantidade de luz (Sol direto × sombra)",
		Dependente:       "altura da planta em cm",
		Controles:        []string{"mesma quantidade de água", "mesmo tipo de copo e algodão", "feijões do mesmo pacote"},
		Materiais:        []string{"2 copos transparentes", "algodão", "6 feijões", "água", "régua"},
		Passos: []string{
			"Coloque algodão úmido e 3 feijões em cada copo.",
			"Deixe um copo na janela com Sol e outro num armário escuro.",
			"Regue os dois com a mesma quantidade de água, todo dia.",
			"Meça a altura da maior planta de cada copo por 7 dias e registre.",
		},
		Seguranca: "Totalmente seguro. Lave as mãos depois de mexer com os feijões.",
		Dias:      7,
	},
	{
		ID: "gelo-e-sal", Nome: "Gelo, sal e açúcar", Area: "Química",
		Pergunta:         "O que derrete o gelo mais rápido: sal, açúcar ou nada?",
		HipoteseSugerida: "Se colocarmos sal no gelo, então ele derreterá mais rápido que com açúcar.",
		Independente:     "substância sobre o gelo (sal × açúcar × nada)",
		Dependente:       "tempo até derreter por completo, em minutos",
		Controles:        []string{"cubos de gelo do mesmo tamanho", "mesma temperatura do ambiente", "mesma quantidade de sal e açúcar"},
		Materiais:        []string{"3 cubos de gelo iguais", "sal", "açúcar", "3 pratinhos", "cronômetro"},
		Passos: []string{
			"Coloque um cubo em cada pratinho, lado a lado.",
			"Cubra um com uma colher de sal, outro com uma de açúcar e deixe o terceiro puro.",
			"Anote o tempo em que cada cubo derreter por completo.",
			"Repita mais duas vezes para confirmar o resultado.",
		},
		Seguranca: "Seguro. Não coma o gelo do experimento depois.",
		Dias:      1,
	},
	{
		ID: "pendulo", Nome: "Pêndulo caseiro", Area: "Física",
		Pergunta:         "O comprimento do fio muda o ritmo de balanço de um pêndulo?",
		HipoteseSugerida: "Se o fio for mais longo, então o pêndulo balançará mais devagar.",
		Independente:     "comprimento do fio em cm",
		Dependente:       "tempo de 10 balanços, em segundos",
		Controles:        []string{"mesma porca como peso", "mesmo ângulo de partida", "mesmo ponto de apoio"},
		Materiais:        []string{"barbante", "porca ou chave pesada", "fita métrica", "cronômetro", "apoio firme (maçaneta ou galho)"},
		Passos: []string{
			"Amarre a porca num barbante de 20 cm e pendure no apoio.",
			"Solte sempre do mesmo ângulo e cronometre 10 balanços completos.",
			"Repita com fios de 40 cm e 80 cm, mantendo o mesmo peso.",
			"Compare os tempos e registre tudo na tabela.",
		},
		Seguranca: "Seguro. Mantenha distância do balanço e use apoio firme.",
		Dias:      1,
	},
	{
		ID: "evaporacao", Nome: "Evaporação e vento", Area: "Terra",
		Pergunta:         "A água evapora mais rápido com vento ou em ar parado?",
		HipoteseSugerida: "Se houver vento, então o nível da água baixará mais em 3 dias.",
		Independente:     "presença de vento (ventilador × ar parado)",
		Dependente:       "nível da água em mm",
		Controles:        []string{"copos iguais com a mesma água", "mesmo cômodo e temperatura", "longe do Sol direto"},
		Materiais:        []string{"2 copos iguais", "água", "ventilador", "régua ou fita para marcar o nível"},
		Passos: []string{
			"Encha os dois copos até a mesma marca e anote o nível.",
			"Deixe um diante do ventilador ligado algumas horas por dia.",
			"Meça o nível dos dois copos uma vez por dia, por 3 dias.",
			"Compare quanto cada um baixou.",
		},
		Seguranca: "Seguro. Ventilador longe da água para não respingar no motor.",
		Dias:      3,
	},
	{
		ID: "cristais-de-sal", Nome: "Cristais de sal", Area: "Química",
		Pergunta:         "Cristais crescem maiores em água quente ou em água fria saturada de sal?",
		HipoteseSugerida: "Se a água estiver quente ao dissolver o sal, então os cristais serão maiores.",
		Independente:     "temperatura da água ao preparar a solução",
		Dependente:       "tamanho do maior cristal em mm",
		Controles:        []string{"mesma quantidade de sal", "mesmo tipo de barbante", "mesmo local de descanso"},
		Materiais:        []string{"sal", "2 potes de vidro", "água quente e fria", "barbante", "lápis", "régua"},
		Passos: []string{
			"Dissolva sal em água quente até não dissolver mais; faça o mesmo com água fria.",
			"Pendure um barbante em cada pote, preso a um lápis sobre a boca.",
			"Deixe descansar sem mexer por 5 dias.",
			"Meça o maior cristal de cada barbante.",
		},
		Seguranca: "Água quente pede um adulto para ajudar. Não beba a solução.",
		Dias:      5,
	},
	{
		ID: "som-e-distancia", Nome: "Som e distância", Area: "Física",
		Pergunta:         "A que distância ainda conseguimos ouvir um relógio tiquetaqueando?",
		HipoteseSugerida: "Se o ambiente estiver silencioso, então ouviremos o tique-taque de mais longe.",
		Independente:     "ambiente (silencioso × com ruído de fundo)",
		Dependente:       "distância máxima audível em metros",
		Controles:        []string{"mesmo relógio", "mesma pessoa ouvindo", "mesma posição do relógio"},
		Materiais:        []string{"relógio de ponteiros com tique-taque", "fita métrica ou passos contados", "cômodo comprido ou corredor"},
		Passos: []string{
			"Coloque o relógio numa ponta do corredor silencioso.",
			"Afaste-se devagar até não ouvir mais e meça a distância.",
			"Repita com uma TV ou rádio ligados baixinho ao fundo.",
			"Compare as distâncias dos dois ambientes.",
		},
		Seguranca: "Totalmente seguro e silencioso.",
		Dias:      1,
	},
}

type Observacao struct {
	Dia   int     `json:"dia"`
	Valor float64 `json:"valor"`
	Nota  string  `json:"nota,omitempty"`
}

type Projeto struct {
	Titulo       string       `json:"titulo"`
	Pergunta     string       `json:"pergunta"`
	Hipotese     string       `json:"hipotese"`
	Independente string       `json:"variavel_independente"`
	Dependente   string       `json:"variavel_dependente"`
	Controles    []string     `json:"controles"`
	Observacoes  []Observacao `json:"observacoes"`
	EsperadoSobe bool         `json:"esperado_sobe"` // a hipótese prevê aumento?
}

type Analise struct {
	Titulo           string   `json:"titulo"`
	Total            int      `json:"total_observacoes"`
	Media            float64  `json:"media"`
	Minimo           float64  `json:"minimo"`
	Maximo           float64  `json:"maximo"`
	Primeiro         float64  `json:"primeiro_valor"`
	Ultimo           float64  `json:"ultimo_valor"`
	VariacaoPct      float64  `json:"variacao_percentual"`
	TendenciaDia     float64  `json:"tendencia_por_dia"`
	QualidadeDesenho int      `json:"qualidade_desenho"`
	Avisos           []string `json:"avisos"`
	Veredito         string   `json:"veredito"`
	ProximosPassos   []string `json:"proximos_passos"`
}

func arredonda(v float64, casas int) float64 {
	p := math.Pow(10, float64(casas))
	return math.Round(v*p) / p
}

// AvaliarDesenho pontua o desenho experimental (0–100) e lista avisos.
func AvaliarDesenho(p Projeto) (int, []string) {
	pontos := 0
	var avisos []string
	if strings.HasSuffix(strings.TrimSpace(p.Pergunta), "?") && len(p.Pergunta) >= 15 {
		pontos += 20
	} else {
		avisos = append(avisos, "formule a pergunta de pesquisa terminando com '?'")
	}
	h := strings.ToLower(p.Hipotese)
	if strings.Contains(h, "se ") && strings.Contains(h, "então") {
		pontos += 25
	} else if len(p.Hipotese) >= 20 {
		pontos += 12
		avisos = append(avisos, "hipótese mais forte no formato 'se…, então…'")
	} else {
		avisos = append(avisos, "escreva uma hipótese testável ('se…, então…')")
	}
	if strings.TrimSpace(p.Independente) != "" {
		pontos += 15
	} else {
		avisos = append(avisos, "defina a variável independente (o que você muda)")
	}
	if strings.TrimSpace(p.Dependente) != "" {
		pontos += 15
	} else {
		avisos = append(avisos, "defina a variável dependente (o que você mede)")
	}
	switch {
	case len(p.Controles) >= 2:
		pontos += 15
	case len(p.Controles) == 1:
		pontos += 8
		avisos = append(avisos, "adicione mais um controle para isolar a causa")
	default:
		avisos = append(avisos, "liste o que fica igual nos dois grupos (controles)")
	}
	switch {
	case len(p.Observacoes) >= 5:
		pontos += 10
	case len(p.Observacoes) >= 3:
		pontos += 6
		avisos = append(avisos, "mais observações deixam a tendência mais confiável")
	default:
		avisos = append(avisos, "registre pelo menos 3 observações para analisar")
	}
	return pontos, avisos
}

// Analisar calcula estatísticas e o veredito em relação à hipótese.
func Analisar(p Projeto) (Analise, error) {
	if strings.TrimSpace(p.Titulo) == "" {
		return Analise{}, fmt.Errorf("informe o título do experimento")
	}
	if len(p.Observacoes) == 0 {
		return Analise{}, fmt.Errorf("registre pelo menos uma observação")
	}
	obs := make([]Observacao, len(p.Observacoes))
	copy(obs, p.Observacoes)
	for i := 0; i < len(obs); i++ {
		for j := i + 1; j < len(obs); j++ {
			if obs[j].Dia < obs[i].Dia {
				obs[i], obs[j] = obs[j], obs[i]
			}
		}
	}
	soma, minimo, maximo := 0.0, obs[0].Valor, obs[0].Valor
	var sx, sy, sxx, sxy float64
	for _, o := range obs {
		soma += o.Valor
		minimo = math.Min(minimo, o.Valor)
		maximo = math.Max(maximo, o.Valor)
		x, y := float64(o.Dia), o.Valor
		sx, sy, sxx, sxy = sx+x, sy+y, sxx+x*x, sxy+x*y
	}
	n := float64(len(obs))
	media := soma / n
	tendencia := 0.0
	if denominador := n*sxx - sx*sx; denominador != 0 {
		tendencia = (n*sxy - sx*sy) / denominador
	}
	primeiro, ultimo := obs[0].Valor, obs[len(obs)-1].Valor
	variacao := 0.0
	if primeiro != 0 {
		variacao = (ultimo - primeiro) / math.Abs(primeiro) * 100
	}
	qualidade, avisos := AvaliarDesenho(p)
	veredito := ""
	switch {
	case len(obs) < 3:
		veredito = "Ainda é cedo: com menos de 3 observações não dá para concluir. Continue registrando."
	case math.Abs(tendencia) < 0.01:
		veredito = "Os dados ficaram praticamente estáveis: a hipótese de mudança não se confirmou neste desenho."
	case (tendencia > 0) == p.EsperadoSobe:
		veredito = fmt.Sprintf("Os dados apoiam a hipótese: tendência de %+.2f por dia, na direção prevista. Repita o experimento para confirmar.", tendencia)
	default:
		veredito = fmt.Sprintf("Os dados vão contra a hipótese: tendência de %+.2f por dia, oposta à prevista. Isso também é ciência — revise a hipótese ou os controles.", tendencia)
	}
	return Analise{
		Titulo:           p.Titulo,
		Total:            len(obs),
		Media:            arredonda(media, 2),
		Minimo:           minimo,
		Maximo:           maximo,
		Primeiro:         primeiro,
		Ultimo:           ultimo,
		VariacaoPct:      arredonda(variacao, 1),
		TendenciaDia:     arredonda(tendencia, 3),
		QualidadeDesenho: qualidade,
		Avisos:           avisos,
		Veredito:         veredito,
		ProximosPassos: []string{
			"Repita o experimento mais uma vez para ver se o resultado se mantém.",
			"Mude uma única variável por vez na próxima rodada.",
			"Anote tudo no caderno: data, medidas e qualquer imprevisto.",
		},
	}, nil
}

func BuscarExperimento(id string) (Experimento, bool) {
	for _, e := range catalogo {
		if e.ID == strings.ToLower(strings.TrimSpace(id)) {
			return e, true
		}
	}
	return Experimento{}, false
}

func Areas() [][2]interface{} {
	ordem := []string{}
	conta := map[string]int{}
	for _, e := range catalogo {
		if conta[e.Area] == 0 {
			ordem = append(ordem, e.Area)
		}
		conta[e.Area]++
	}
	saida := make([][2]interface{}, 0, len(ordem))
	for _, area := range ordem {
		saida = append(saida, [2]interface{}{area, conta[area]})
	}
	return saida
}
