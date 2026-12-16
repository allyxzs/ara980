package main

import (
	"math"
	"strings"
	"testing"
)

func perto(t *testing.T, nome string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s = %v, esperado %v (±%v)", nome, got, want, tol)
	}
}

func TestDemoCadeiaCompleta(t *testing.T) {
	r := ResultadoDemo()
	// 10000 kWh × 0,70 = 7000 kWh em H2 → 7000/33,33 = 210,021 kg
	perto(t, "h2_produzido_kg", r.H2ProduzidoKg, 210.021, 0.01)
	perto(t, "kwh_por_kg", r.KWhPorKgProduzido, 47.614, 0.01)
	perto(t, "agua_litros", r.AguaConsumidaLitros, 1890.189, 0.1)
	perto(t, "apos_compressao", r.H2AposCompressaoKg, 193.219, 0.01)
	perto(t, "apos_armazenamento", r.H2AposArmazenamentoKg, 187.423, 0.01)
	perto(t, "perda_transporte_pct", r.PerdaTransportePct, 1.8, 0.001)
	perto(t, "h2_entregue", r.H2EntregueKg, 184.049, 0.01)
	perto(t, "eletrica_final", r.EnergiaEletricaFinalKWh, 3373.6, 1)
	perto(t, "ponta_a_ponta", r.EficienciaPontaAPonta, 0.337, 0.001)
	perto(t, "custo_total", r.CustoTotalFicticio, 3500, 0.001)
	perto(t, "custo_por_kg", r.CustoFicticioPorKgEntregue, 19.017, 0.01)
	perto(t, "co2_evitado", r.CO2EvitadoFicticioKg, 1840.49, 0.1)
	if !strings.Contains(r.Simulacao, "fictícios") {
		t.Errorf("resultado sem rótulo de simulação fictícia: %q", r.Simulacao)
	}
	if len(r.Etapas) != 6 {
		t.Fatalf("etapas = %d, esperado 6", len(r.Etapas))
	}
	for i := 1; i < len(r.Etapas); i++ {
		if r.Etapas[i].EnergiaKWh >= r.Etapas[i-1].EnergiaKWh {
			t.Errorf("cascata não decresce no degrau %d: %v >= %v", i, r.Etapas[i].EnergiaKWh, r.Etapas[i-1].EnergiaKWh)
		}
		perto(t, "perda degrau", r.Etapas[i].PerdaKWh, r.Etapas[i-1].EnergiaKWh-r.Etapas[i].EnergiaKWh, 0.01)
	}
}

func TestSemPerdas(t *testing.T) {
	r, err := Simular(Entrada{
		Nome: "ideal", EnergiaRenovavelKWh: 3333, EficienciaEletrolise: 1,
		EficienciaCelulaCombustivel: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	perto(t, "kg", r.H2ProduzidoKg, 100, 0.01)
	perto(t, "entregue", r.H2EntregueKg, 100, 0.01)
	perto(t, "ponta", r.EficienciaPontaAPonta, 1, 0.001)
	perto(t, "agua", r.AguaConsumidaLitros, 900, 0.1)
}

func TestTransporteEscalaComDistancia(t *testing.T) {
	base := EntradaDemo()
	pertoDist := func(km float64) float64 {
		e := base
		e.DistanciaKm = km
		r, err := Simular(e)
		if err != nil {
			t.Fatal(err)
		}
		return r.H2EntregueKg
	}
	if !(pertoDist(0) > pertoDist(100) && pertoDist(100) > pertoDist(500)) {
		t.Error("entrega deveria cair com a distância")
	}
}

func TestValidacao(t *testing.T) {
	casos := []Entrada{
		{EnergiaRenovavelKWh: 0, EficienciaEletrolise: 0.7, EficienciaCelulaCombustivel: 0.5},
		{EnergiaRenovavelKWh: 100, EficienciaEletrolise: 1.2, EficienciaCelulaCombustivel: 0.5},
		{EnergiaRenovavelKWh: 100, EficienciaEletrolise: 0.7, EficienciaCelulaCombustivel: 0},
		{EnergiaRenovavelKWh: 100, EficienciaEletrolise: 0.7, EficienciaCelulaCombustivel: 0.5, PerdaCompressaoPct: 100},
		{EnergiaRenovavelKWh: 100, EficienciaEletrolise: 0.7, EficienciaCelulaCombustivel: 0.5, DistanciaKm: -1},
		{EnergiaRenovavelKWh: 100, EficienciaEletrolise: 0.7, EficienciaCelulaCombustivel: 0.5, DistanciaKm: 10000, PerdaTransportePctPor100Km: 2},
		{EnergiaRenovavelKWh: 100, EficienciaEletrolise: 0.7, EficienciaCelulaCombustivel: 0.5, PrecoEnergiaFicticioPorKWh: -1},
	}
	for i, e := range casos {
		if _, err := Simular(e); err == nil {
			t.Errorf("caso %d deveria falhar", i)
		}
	}
}

func TestDemoDeterministica(t *testing.T) {
	a, b := ResultadoDemo(), ResultadoDemo()
	if a.H2EntregueKg != b.H2EntregueKg || a.CustoFicticioPorKgEntregue != b.CustoFicticioPorKgEntregue {
		t.Error("demo não determinística")
	}
}

func TestGraficoDeterministico(t *testing.T) {
	a, b := GraficoSVG(), GraficoSVG()
	if a != b {
		t.Error("grafico não determinístico")
	}
	for _, trecho := range []string{"<svg", "Cascata de energia", "simulação rotulada", "ponta a ponta"} {
		if !strings.Contains(a, trecho) {
			t.Errorf("grafico sem %q", trecho)
		}
	}
}
