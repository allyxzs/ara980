package main

import "fmt"

// EntradaDemo é a planta fictícia fixa da demo (determinística, offline).
func EntradaDemo() Entrada {
	return Entrada{
		Nome:                            "Planta fictícia Vale do Sol (demo)",
		EnergiaRenovavelKWh:             10000,
		EficienciaEletrolise:            0.70,
		PerdaCompressaoPct:              8,
		PerdaArmazenamentoPct:           3,
		DistanciaKm:                     120,
		PerdaTransportePctPor100Km:      1.5,
		EficienciaCelulaCombustivel:     0.55,
		PrecoEnergiaFicticioPorKWh:      0.30,
		CustoFixoFicticio:               500,
		FatorCO2FossilFicticioKgPorKgH2: 10,
	}
}

func ResultadoDemo() Resultado {
	r, err := Simular(EntradaDemo())
	if err != nil {
		panic(err) // demo fixa e válida por construção
	}
	return r
}

func imprimirResultado(r Resultado) {
	fmt.Printf("ARA 980 — Hidrogênio Verde · %s\n", r.Nome)
	fmt.Printf("SIMULAÇÃO ROTULADA: %s.\n\n", r.Simulacao)
	fmt.Printf("energia_entrada_kwh: %.1f\n", r.EnergiaEntradaKWh)
	fmt.Printf("eficiencia_eletrolise: %.2f (base LHV %.2f kWh/kg)\n", r.EficienciaEletrolise, LHVkWhPorKg)
	fmt.Printf("kwh_por_kg_produzido: %.2f\n", r.KWhPorKgProduzido)
	fmt.Printf("h2_produzido_kg: %.2f\n", r.H2ProduzidoKg)
	fmt.Printf("agua_consumida_litros: %.1f (9,0 L/kg estequiométrico simplificado)\n", r.AguaConsumidaLitros)
	fmt.Printf("h2_apos_compressao_kg: %.2f\n", r.H2AposCompressaoKg)
	fmt.Printf("h2_apos_armazenamento_kg: %.2f\n", r.H2AposArmazenamentoKg)
	fmt.Printf("perda_transporte_pct: %.2f\n", r.PerdaTransportePct)
	fmt.Printf("h2_entregue_kg: %.2f\n", r.H2EntregueKg)
	fmt.Printf("energia_quimica_entregue_kwh: %.1f\n", r.EnergiaQuimicaEntregueKWh)
	fmt.Printf("energia_eletrica_final_kwh: %.1f\n", r.EnergiaEletricaFinalKWh)
	fmt.Printf("eficiencia_ponta_a_ponta: %.3f\n", r.EficienciaPontaAPonta)
	fmt.Printf("custo_total_ficticio: %.2f (moeda de brinquedo)\n", r.CustoTotalFicticio)
	fmt.Printf("custo_ficticio_por_kg_entregue: %.2f\n", r.CustoFicticioPorKgEntregue)
	fmt.Printf("custo_ficticio_por_kwh_final: %.2f\n", r.CustoFicticioPorKWhFinal)
	fmt.Printf("co2_evitado_ficticio_kg: %.1f (vs. rota fóssil fictícia rotulada)\n", r.CO2EvitadoFicticioKg)
	fmt.Println("\ncascata de energia (kWh equivalentes):")
	for _, e := range r.Etapas {
		fmt.Printf("  %-42s %9.1f  perda %8.1f\n", e.Nome, e.EnergiaKWh, e.PerdaKWh)
	}
}

func rodarDemo() error {
	imprimirResultado(ResultadoDemo())
	return nil
}
