package main

import (
	"fmt"
	"strings"
)

// GraficoSVG desenha a cascata de energia da demo: barras decrescentes
// da eletricidade de entrada até a eletricidade do uso final, com a
// perda de cada degrau anotada. Determinístico byte a byte.
func GraficoSVG() string {
	r := ResultadoDemo()
	const largura, altura = 860, 470
	const x0, yBase, yTopo = 70.0, 390.0, 80.0
	maximo := r.EnergiaEntradaKWh
	n := len(r.Etapas)
	passo := float64(largura-110) / float64(n)
	largBarra := passo * 0.62
	cores := []string{"#e8a812", "#1f8a70", "#2a9d8f", "#57b8a2", "#7fc8b5", "#f2c14e"}
	rotulos := []string{"Entrada\nrenovável", "Após\neletrólise", "Após\ncompressão", "Após\narmazenamento", "Entregue\n(transporte)", "Eletricidade\nfinal"}

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", largura, altura, largura, altura)
	b.WriteString(`<rect width="860" height="470" fill="#f4f1e6"/>` + "\n")
	b.WriteString(`<text x="70" y="38" font-family="Georgia,serif" font-size="22" font-weight="bold" fill="#17352b">ARA 980 · Cascata de energia do hidrogênio verde</text>` + "\n")
	b.WriteString(`<text x="70" y="60" font-family="Georgia,serif" font-size="13" font-style="italic" fill="#5a6b60">simulação rotulada — planta fictícia da demo, custos e fatores de brinquedo</text>` + "\n")
	fmt.Fprintf(&b, `<line x1="%.0f" y1="%.0f" x2="830" y2="%.0f" stroke="#17352b" stroke-width="2"/>`+"\n", x0-10, yBase, yBase)
	for i, e := range r.Etapas {
		h := (yBase - yTopo) * e.EnergiaKWh / maximo
		x := x0 + float64(i)*passo
		y := yBase - h
		fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s" stroke="#17352b" stroke-width="1.5"/>`+"\n", x, y, largBarra, h, cores[i])
		if i > 0 {
			// linha tracejada ligando o topo anterior (a perda é o degrau)
			hAnt := (yBase - yTopo) * r.Etapas[i-1].EnergiaKWh / maximo
			fmt.Fprintf(&b, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#b3543f" stroke-width="1.5" stroke-dasharray="4 3"/>`+"\n",
				x-passo+largBarra, yBase-hAnt, x, y)
			fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" font-family="monospace" font-size="11" fill="#b3543f" text-anchor="middle">−%.0f</text>`+"\n",
				x-passo/2+largBarra/2, y-8, e.PerdaKWh)
		}
		fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" font-family="monospace" font-size="13" font-weight="bold" fill="#17352b" text-anchor="middle">%.0f kWh</text>`+"\n",
			x+largBarra/2, y-22, e.EnergiaKWh)
		for j, linha := range strings.Split(rotulos[i], "\n") {
			fmt.Fprintf(&b, `<text x="%.1f" y="%.0f" font-family="Georgia,serif" font-size="12" fill="#17352b" text-anchor="middle">%s</text>`+"\n",
				x+largBarra/2, yBase+20+float64(j)*15, linha)
		}
	}
	fmt.Fprintf(&b, `<text x="70" y="452" font-family="monospace" font-size="12" fill="#5a6b60">ponta a ponta: %.1f%% · H2 entregue: %.1f kg · custo fictício: %.2f/kg entregue</text>`+"\n",
		r.EficienciaPontaAPonta*100, r.H2EntregueKg, r.CustoFicticioPorKgEntregue)
	b.WriteString("</svg>\n")
	return b.String()
}
