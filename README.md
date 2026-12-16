# ARA 980 — Hidrogênio Verde

![demo](assets/demo.gif)

<p align="center"><img src="assets/logo.svg" width="150" alt="Logo do ARA 980: eletrolisador, válvula e tanque esférico de H2"></p>

> **Da eletricidade renovável ao uso final, perda por perda.**

Produção, transporte e uso do hidrogênio limpo numa **cadeia simulada e
rotulada**: energia renovável de entrada → eletrólise → compressão →
armazenamento em tanques esféricos → transporte por distância → célula a
combustível no uso final. Cada degrau mostra quanta energia sobra e quanta
se perde, com eficiência ponta a ponta, água consumida e custo por kg
entregue.

> ⚠ **Simulação rotulada:** custos, preços e fatores (inclusive o CO₂
> evitado vs. rota fóssil) são **fictícios de brinquedo**, declarados por
> quem simula. Isto **não é estudo de viabilidade**, não dimensiona planta
> real e não prevê preços. É uma régua simples e auditável para enxergar
> onde a energia se perde na cadeia.

## A planta

![print da planta de eletrólise](assets/print.png)

A interface é a própria planta: eletrolisador com células e bolhas de H₂
subindo, tubulações com fluxo animado e válvulas de volante vermelhas,
dois tanques esféricos sobre pernas de aço cujo nível acompanha o
armazenamento simulado, e a casa da célula a combustível com a lâmpada
acesa no fim da linha. Embaixo, o painel de controle (rebitado, como deve
ser) ajusta as válvulas — os números da simulação — e a placa de leitura
responde com manômetros e a cascata etapa por etapa.

## Como a conta funciona

Base única em toda a cadeia: **LHV de 33,33 kWh/kg** de H₂.

| Etapa | Conta |
|---|---|
| Eletrólise | `kg produzidos = kWh de entrada × eficiência ÷ 33,33` (logo, `kWh/kg = 33,33 ÷ eficiência`) |
| Água | `9,0 L por kg` produzido (estequiometria simplificada, sem purificação) |
| Compressão | perde `perda_compressao_pct` dos kg |
| Armazenamento | perde `perda_armazenamento_pct` dos kg restantes |
| Transporte | perde `distância ÷ 100 × perda_transporte_pct_por_100km` |
| Uso final | `kWh elétricos = kg entregues × 33,33 × eficiência da célula` |
| Ponta a ponta | `kWh elétricos finais ÷ kWh de entrada` |
| Custo fictício | `(kWh × preço fictício + custo fixo fictício) ÷ kg entregues` |
| CO₂ evitado fictício | `kg entregues × fator fóssil fictício declarado` |

## Demo (saída real)

```console
$ ./bin/ara980 demo
ARA 980 — Hidrogênio Verde · Planta fictícia Vale do Sol (demo)
SIMULAÇÃO ROTULADA: custos e fatores fictícios de brinquedo; não é estudo de viabilidade (simulação rotulada).

energia_entrada_kwh: 10000.0
eficiencia_eletrolise: 0.70 (base LHV 33.33 kWh/kg)
kwh_por_kg_produzido: 47.61
h2_produzido_kg: 210.02
agua_consumida_litros: 1890.2 (9,0 L/kg estequiométrico simplificado)
h2_apos_compressao_kg: 193.22
h2_apos_armazenamento_kg: 187.42
perda_transporte_pct: 1.80
h2_entregue_kg: 184.05
energia_quimica_entregue_kwh: 6134.4
energia_eletrica_final_kwh: 3373.9
eficiencia_ponta_a_ponta: 0.337
custo_total_ficticio: 3500.00 (moeda de brinquedo)
custo_ficticio_por_kg_entregue: 19.02
custo_ficticio_por_kwh_final: 1.04
co2_evitado_ficticio_kg: 1840.5 (vs. rota fóssil fictícia rotulada)

cascata de energia (kWh equivalentes):
  Eletricidade renovável de entrada            10000.0  perda      0.0
  H2 após eletrólise                            7000.0  perda   3000.0
  Após compressão                               6440.0  perda    560.0
  Após armazenamento                            6246.8  perda    193.2
  H2 entregue após transporte                   6134.4  perda    112.4
  Eletricidade no uso final (célula)            3373.9  perda   2760.5
```

Ou seja: dos 10 000 kWh renováveis da planta fictícia, só 3 373,9 kWh
voltam como eletricidade no uso final (33,7% ponta a ponta) — a lição
clássica da cadeia do hidrogênio, visível degrau por degrau.

![cascata de energia](assets/grafico.svg)

## Como rodar

Requer Go 1.22+ (só biblioteca padrão, zero dependências). O lançador
compila na primeira chamada:

```bash
./bin/ara980 demo                          # planta fictícia fixa
./bin/ara980 simular exemplo/planta.json   # sua planta (JSON)
./bin/ara980 grafico assets/grafico.svg    # cascata SVG determinística
./bin/ara980 serve                         # planta web em 127.0.0.1:9800
./bin/ara980 --version
```

Formato da planta (veja `exemplo/planta.json`): eficiências em fração
(0–1], perdas em por cento, e preço/custo/fator de CO₂ sempre fictícios e
declarados no arquivo.

```json
{"nome": "Planta fictícia Serra do Vento (exemplo)", "energia_renovavel_kwh": 25000,
 "eficiencia_eletrolise": 0.68, "perda_compressao_pct": 10,
 "perda_armazenamento_pct": 4, "distancia_km": 300,
 "perda_transporte_pct_por_100km": 2.0, "eficiencia_celula_combustivel": 0.52,
 "preco_energia_ficticio_por_kwh": 0.25, "custo_fixo_ficticio": 1200,
 "fator_co2_fossil_ficticio_kg_por_kg_h2": 10}
```

## API (local)

| Rota | O que devolve |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara980","porta":9800,...}` |
| `GET /api/demo` | resultado completo da planta fictícia da demo (JSON) |
| `POST /api/simular` | recebe a planta em JSON, devolve a cadeia completa com `etapas` |

## Testes

```bash
make check   # go vet + testes + grafico (diff byte a byte) + demo + exemplo
make test    # só vet + testes
make assets  # regenera print.png e demo.gif (PIL, a partir da demo real)
```

Os testes cobrem a cadeia completa da demo com valores conferidos à mão,
o caso ideal sem perdas, o efeito da distância, validações de entrada,
determinismo de demo/gráfico e o servidor (health/demo/POST/página).

## Privacidade

Local e privado por construção: o servidor escuta **só em
127.0.0.1:9800**, sem rede externa, sem CDN, sem telemetria e sem
dependências. Nenhum dado sai da sua máquina.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja `LICENSE`.
