package main

import (
	"fmt"
	"math"
)

// ARA 980 — Hidrogênio Verde.
// SIMULAÇÃO ROTULADA: cadeia de brinquedo com custos e fatores fictícios.
// Não é estudo de viabilidade, não dimensiona planta real e não prevê
// preços. Serve para enxergar, em números simples e auditáveis, onde a
// energia se perde entre a eletricidade renovável e o uso final.

const (
	// LHVkWhPorKg é o poder calorífico inferior do H2 usado como régua
	// única da simulação (base LHV em todas as eficiências).
	LHVkWhPorKg = 33.33
	// AguaLitrosPorKg é a água estequiométrica simplificada da eletrólise
	// (9 kg de água por kg de H2), sem perdas de purificação.
	AguaLitrosPorKg = 9.0
)

// Entrada descreve uma planta fictícia. Eficiências em fração (0–1],
// perdas em por cento. Preço, custo fixo e fator de CO2 são fictícios
// de brinquedo, declarados por quem simula.
type Entrada struct {
	Nome                            string  `json:"nome"`
	EnergiaRenovavelKWh             float64 `json:"energia_renovavel_kwh"`
	EficienciaEletrolise            float64 `json:"eficiencia_eletrolise"`
	PerdaCompressaoPct              float64 `json:"perda_compressao_pct"`
	PerdaArmazenamentoPct           float64 `json:"perda_armazenamento_pct"`
	DistanciaKm                     float64 `json:"distancia_km"`
	PerdaTransportePctPor100Km      float64 `json:"perda_transporte_pct_por_100km"`
	EficienciaCelulaCombustivel     float64 `json:"eficiencia_celula_combustivel"`
	PrecoEnergiaFicticioPorKWh      float64 `json:"preco_energia_ficticio_por_kwh"`
	CustoFixoFicticio               float64 `json:"custo_fixo_ficticio"`
	FatorCO2FossilFicticioKgPorKgH2 float64 `json:"fator_co2_fossil_ficticio_kg_por_kg_h2"`
}

// Etapa é um degrau da cascata de energia (tudo em kWh equivalentes).
type Etapa struct {
	Nome       string  `json:"nome"`
	EnergiaKWh float64 `json:"energia_kwh"`
	PerdaKWh   float64 `json:"perda_kwh"`
}

// Resultado é a cadeia completa, da tomada renovável ao uso final.
type Resultado struct {
	Nome                       string  `json:"nome"`
	Simulacao                  string  `json:"simulacao"`
	EnergiaEntradaKWh          float64 `json:"energia_entrada_kwh"`
	EficienciaEletrolise       float64 `json:"eficiencia_eletrolise"`
	KWhPorKgProduzido          float64 `json:"kwh_por_kg_produzido"`
	H2ProduzidoKg              float64 `json:"h2_produzido_kg"`
	AguaConsumidaLitros        float64 `json:"agua_consumida_litros"`
	H2AposCompressaoKg         float64 `json:"h2_apos_compressao_kg"`
	H2AposArmazenamentoKg      float64 `json:"h2_apos_armazenamento_kg"`
	PerdaTransportePct         float64 `json:"perda_transporte_pct"`
	H2EntregueKg               float64 `json:"h2_entregue_kg"`
	EnergiaQuimicaEntregueKWh  float64 `json:"energia_quimica_entregue_kwh"`
	EnergiaEletricaFinalKWh    float64 `json:"energia_eletrica_final_kwh"`
	EficienciaPontaAPonta      float64 `json:"eficiencia_ponta_a_ponta"`
	CustoTotalFicticio         float64 `json:"custo_total_ficticio"`
	CustoFicticioPorKgEntregue float64 `json:"custo_ficticio_por_kg_entregue"`
	CustoFicticioPorKWhFinal   float64 `json:"custo_ficticio_por_kwh_final"`
	CO2EvitadoFicticioKg       float64 `json:"co2_evitado_ficticio_kg"`
	Etapas                     []Etapa `json:"etapas"`
}

const rotuloSimulacao = "custos e fatores fictícios de brinquedo; não é estudo de viabilidade (simulação rotulada)"

func validar(e Entrada) error {
	if e.EnergiaRenovavelKWh <= 0 || math.IsNaN(e.EnergiaRenovavelKWh) || math.IsInf(e.EnergiaRenovavelKWh, 0) {
		return fmt.Errorf("energia_renovavel_kwh deve ser > 0")
	}
	for nome, v := range map[string]float64{
		"eficiencia_eletrolise":         e.EficienciaEletrolise,
		"eficiencia_celula_combustivel": e.EficienciaCelulaCombustivel,
	} {
		if v <= 0 || v > 1 || math.IsNaN(v) {
			return fmt.Errorf("%s deve estar em (0, 1] (fração, base LHV)", nome)
		}
	}
	for nome, v := range map[string]float64{
		"perda_compressao_pct":    e.PerdaCompressaoPct,
		"perda_armazenamento_pct": e.PerdaArmazenamentoPct,
	} {
		if v < 0 || v >= 100 || math.IsNaN(v) {
			return fmt.Errorf("%s deve estar em [0, 100)", nome)
		}
	}
	if e.DistanciaKm < 0 || math.IsNaN(e.DistanciaKm) {
		return fmt.Errorf("distancia_km deve ser >= 0")
	}
	if e.PerdaTransportePctPor100Km < 0 || e.PerdaTransportePctPor100Km >= 100 || math.IsNaN(e.PerdaTransportePctPor100Km) {
		return fmt.Errorf("perda_transporte_pct_por_100km deve estar em [0, 100)")
	}
	if e.PrecoEnergiaFicticioPorKWh < 0 || e.CustoFixoFicticio < 0 || e.FatorCO2FossilFicticioKgPorKgH2 < 0 {
		return fmt.Errorf("preço, custo fixo e fator de CO2 fictícios devem ser >= 0")
	}
	return nil
}

// Simular roda a cadeia: eletrólise → compressão → armazenamento →
// transporte → célula a combustível. Determinístico e offline.
func Simular(e Entrada) (Resultado, error) {
	if err := validar(e); err != nil {
		return Resultado{}, err
	}
	nome := e.Nome
	if nome == "" {
		nome = "planta sem nome"
	}
	energiaH2 := e.EnergiaRenovavelKWh * e.EficienciaEletrolise
	kgProduzido := energiaH2 / LHVkWhPorKg
	kgCompressao := kgProduzido * (1 - e.PerdaCompressaoPct/100)
	kgArmazenado := kgCompressao * (1 - e.PerdaArmazenamentoPct/100)
	perdaTransporte := e.DistanciaKm / 100 * e.PerdaTransportePctPor100Km
	if perdaTransporte >= 100 {
		return Resultado{}, fmt.Errorf("perda de transporte calculada (%.2f%%) consome tudo: reduza distância ou taxa", perdaTransporte)
	}
	kgEntregue := kgArmazenado * (1 - perdaTransporte/100)
	quimicaEntregue := kgEntregue * LHVkWhPorKg
	eletricaFinal := quimicaEntregue * e.EficienciaCelulaCombustivel
	custoTotal := e.EnergiaRenovavelKWh*e.PrecoEnergiaFicticioPorKWh + e.CustoFixoFicticio

	etapas := []Etapa{
		{"Eletricidade renovável de entrada", e.EnergiaRenovavelKWh, 0},
		{"H2 após eletrólise", energiaH2, e.EnergiaRenovavelKWh - energiaH2},
		{"Após compressão", kgCompressao * LHVkWhPorKg, (kgProduzido - kgCompressao) * LHVkWhPorKg},
		{"Após armazenamento", kgArmazenado * LHVkWhPorKg, (kgCompressao - kgArmazenado) * LHVkWhPorKg},
		{"H2 entregue após transporte", quimicaEntregue, (kgArmazenado - kgEntregue) * LHVkWhPorKg},
		{"Eletricidade no uso final (célula)", eletricaFinal, quimicaEntregue - eletricaFinal},
	}
	return Resultado{
		Nome:                       nome,
		Simulacao:                  rotuloSimulacao,
		EnergiaEntradaKWh:          arred(e.EnergiaRenovavelKWh),
		EficienciaEletrolise:       e.EficienciaEletrolise,
		KWhPorKgProduzido:          arred(LHVkWhPorKg / e.EficienciaEletrolise),
		H2ProduzidoKg:              arred(kgProduzido),
		AguaConsumidaLitros:        arred(kgProduzido * AguaLitrosPorKg),
		H2AposCompressaoKg:         arred(kgCompressao),
		H2AposArmazenamentoKg:      arred(kgArmazenado),
		PerdaTransportePct:         arred(perdaTransporte),
		H2EntregueKg:               arred(kgEntregue),
		EnergiaQuimicaEntregueKWh:  arred(quimicaEntregue),
		EnergiaEletricaFinalKWh:    arred(eletricaFinal),
		EficienciaPontaAPonta:      arred(eletricaFinal / e.EnergiaRenovavelKWh),
		CustoTotalFicticio:         arred(custoTotal),
		CustoFicticioPorKgEntregue: arred(custoTotal / kgEntregue),
		CustoFicticioPorKWhFinal:   arred(custoTotal / eletricaFinal),
		CO2EvitadoFicticioKg:       arred(kgEntregue * e.FatorCO2FossilFicticioKgPorKgH2),
		Etapas:                     arredEtapas(etapas),
	}, nil
}

func arred(v float64) float64 { return math.Round(v*1000) / 1000 }

func arredEtapas(in []Etapa) []Etapa {
	out := make([]Etapa, len(in))
	for i, e := range in {
		out[i] = Etapa{e.Nome, arred(e.EnergiaKWh), arred(e.PerdaKWh)}
	}
	return out
}
