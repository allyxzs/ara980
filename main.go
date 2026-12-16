package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

const versao = "1.0.0"

const ajuda = `ARA 980 — Hidrogênio Verde (planta de eletrólise)
Produção, transporte e uso do hidrogênio limpo numa cadeia simulada
e rotulada: eletrólise, eficiência, armazenamento, perdas e custo
fictício. Custos e fatores são de brinquedo — não é estudo de
viabilidade. Local e privado: nada sai da máquina.

Uso:
  ./bin/ara980 demo                  planta fictícia fixa da demo
  ./bin/ara980 simular arquivo.json  simula a planta do arquivo (JSON)
  ./bin/ara980 grafico [arquivo]     cascata de energia SVG (padrão: stdout)
  ./bin/ara980 serve [--porta N]     planta web em 127.0.0.1:9800
  ./bin/ara980 --version             versão
  ./bin/ara980 --help                esta ajuda

Formato da planta (veja exemplo/planta.json):
  {"nome":"...","energia_renovavel_kwh":10000,"eficiencia_eletrolise":0.70,
   "perda_compressao_pct":8,"perda_armazenamento_pct":3,"distancia_km":120,
   "perda_transporte_pct_por_100km":1.5,"eficiencia_celula_combustivel":0.55,
   "preco_energia_ficticio_por_kwh":0.30,"custo_fixo_ficticio":500,
   "fator_co2_fossil_ficticio_kg_por_kg_h2":10}
`

func main() {
	if err := executar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func executar(args []string) error {
	if len(args) == 0 {
		fmt.Print(ajuda)
		return nil
	}
	switch args[0] {
	case "--version", "-version", "version":
		fmt.Println("ara980", versao)
		return nil
	case "--help", "-h", "help", "ajuda":
		fmt.Print(ajuda)
		return nil
	case "demo":
		return rodarDemo()
	case "simular":
		if len(args) < 2 {
			return fmt.Errorf("uso: simular arquivo.json")
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			return err
		}
		var entrada Entrada
		if err := json.Unmarshal(dados, &entrada); err != nil {
			return fmt.Errorf("JSON inválido em %s: %w", args[1], err)
		}
		resultado, err := Simular(entrada)
		if err != nil {
			return err
		}
		imprimirResultado(resultado)
		return nil
	case "grafico":
		svg := GraficoSVG()
		if len(args) >= 2 {
			return os.WriteFile(args[1], []byte(svg), 0o644)
		}
		fmt.Print(svg)
		return nil
	case "serve":
		porta := portaPadrao
		for i := 1; i < len(args); i++ {
			if args[i] == "--porta" && i+1 < len(args) {
				p, err := strconv.Atoi(args[i+1])
				if err != nil {
					return fmt.Errorf("porta inválida: %s", args[i+1])
				}
				porta = p
				i++
			}
		}
		return servir(porta)
	default:
		return fmt.Errorf("comando desconhecido: %s (veja --help)", args[0])
	}
}
