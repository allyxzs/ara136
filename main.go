// ARA 136 — Ciência para Curiosos (CLI + servidor local 127.0.0.1:1360).
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

const versao = "1.0.0"

const ajuda = `ARA 136 Ciência para Curiosos — método científico e experimentos caseiros seguros.

Uso: ara136 <comando> [opções]

Comandos:
  demo                          demonstração offline determinística
  catalogo                      experimentos seguros do catálogo (JSON)
  experimento ARQUIVO.json      analisa um projeto {titulo, pergunta, hipotese,
                                variavel_independente, variavel_dependente,
                                controles, observacoes, esperado_sobe}
  grafico [ARQUIVO]             gera o grafico.svg (stdout se nenhum arquivo)
  serve [--porta N]             interface web em 127.0.0.1:1360
  --version / --help

Segurança: só experimentos caseiros seguros entram no catálogo. Água
quente, circuitos com pilha e qualquer material cortante pedem um
adulto por perto. Nada de fogo, produtos de limpeza ou tomada.
`

func opcao(args []string, nome string) string {
	for i := 0; i+1 < len(args); i++ {
		if args[i] == nome {
			return args[i+1]
		}
	}
	return ""
}

func executar(args []string) error {
	comando := "--help"
	if len(args) > 0 {
		comando = args[0]
	}
	switch comando {
	case "--help", "-h", "ajuda":
		fmt.Print(ajuda)
	case "--version", "-V":
		fmt.Println("ara136 " + versao)
	case "demo":
		fmt.Println(textoDemo())
	case "catalogo":
		saida, _ := json.MarshalIndent(map[string]interface{}{"catalogo": catalogo}, "", "  ")
		fmt.Println(string(saida))
	case "experimento":
		if len(args) < 2 {
			return fmt.Errorf("informe o arquivo JSON do projeto")
		}
		conteudo, err := os.ReadFile(args[1])
		if err != nil {
			return fmt.Errorf("não li %s: %w", args[1], err)
		}
		var p Projeto
		if err := json.Unmarshal(conteudo, &p); err != nil {
			return fmt.Errorf("JSON inválido: %w", err)
		}
		a, err := Analisar(p)
		if err != nil {
			return err
		}
		fmt.Printf("== %s ==\n", a.Titulo)
		fmt.Printf("Observações: %d · média %.2f · mínimo %.2f · máximo %.2f\n",
			a.Total, a.Media, a.Minimo, a.Maximo)
		fmt.Printf("Primeiro %.2f → último %.2f (variação %+.1f%%) · tendência %+.3f/dia\n",
			a.Primeiro, a.Ultimo, a.VariacaoPct, a.TendenciaDia)
		fmt.Printf("Qualidade do desenho: %d/100\n", a.QualidadeDesenho)
		for _, aviso := range a.Avisos {
			fmt.Println("  ⚠ " + aviso)
		}
		fmt.Println("Veredito: " + a.Veredito)
	case "grafico":
		svg := graficoSVG()
		if len(args) > 1 {
			return os.WriteFile(args[1], []byte(svg), 0o644)
		}
		fmt.Print(svg)
	case "serve":
		p := porta
		if v := opcao(args, "--porta"); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil {
				return fmt.Errorf("porta inválida: %s", v)
			}
			p = n
		}
		return servir(p)
	default:
		return fmt.Errorf("comando desconhecido: %s\n\n%s", comando, ajuda)
	}
	return nil
}

func main() {
	if err := executar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}
