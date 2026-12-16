#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (900x500) a partir da saída
REAL de `./bin/ara980 demo` — kg produzidos/entregues, eficiência ponta
a ponta e custo fictício parseados na hora. Cena: planta de eletrólise
com eletrolisador, tubulações, válvulas de volante e tanques esféricos."""
import math
import re
import subprocess
import sys
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

RAIZ = Path(__file__).resolve().parent.parent
L, A = 900, 500
FD = "/usr/share/fonts/truetype/dejavu/"


def fonte(nome, tam):
    return ImageFont.truetype(FD + nome, tam)


SERIF_B = lambda t: fonte("DejaVuSerif-Bold.ttf", t)  # noqa: E731
SERIF_I = lambda t: fonte("DejaVuSerif.ttf", t)  # noqa: E731
MONO_B = lambda t: fonte("DejaVuSansMono-Bold.ttf", t)  # noqa: E731

VERDE_ESC = (23, 53, 43)
VERDE = (31, 138, 112)
VERDE_CL = (127, 200, 181)
CREME = (244, 241, 230)
AMARELO = (242, 193, 78)
LARANJA = (232, 168, 18)
TERRA = (179, 84, 63)
ACO = (90, 107, 96)


def ler_demo():
    saida = subprocess.run([str(RAIZ / "bin" / "ara980"), "demo"],
                           capture_output=True, text=True, check=True, cwd=RAIZ).stdout

    def num(campo):
        m = re.search(rf"^{campo}: ([\d.]+)", saida, re.M)
        if not m:
            sys.exit(f"demo inesperada: campo {campo} ausente")
        return float(m.group(1))

    return {
        "produzido": num("h2_produzido_kg"),
        "entregue": num("h2_entregue_kg"),
        "ponta": num("eficiencia_ponta_a_ponta"),
        "custo_kg": num("custo_ficticio_por_kg_entregue"),
        "agua": num("agua_consumida_litros"),
        "final_kwh": num("energia_eletrica_final_kwh"),
    }


def valvula(d, cx, cy, r=17):
    d.ellipse([cx - r, cy - r, cx + r, cy + r], outline=TERRA, width=6)
    d.line([cx - r, cy, cx + r, cy], fill=TERRA, width=5)
    d.line([cx, cy - r, cx, cy + r], fill=TERRA, width=5)
    d.ellipse([cx - 5, cy - 5, cx + 5, cy + 5], fill=TERRA)


def tanque(d, cx, cy, r, nivel):
    # pernas
    d.line([cx - r * 0.55, cy + r * 0.8, cx - r * 0.75, cy + r + 46], fill=ACO, width=9)
    d.line([cx + r * 0.55, cy + r * 0.8, cx + r * 0.75, cy + r + 46], fill=ACO, width=9)
    # esfera com nível de H2 (recorte circular via máscara)
    masc = Image.new("L", (2 * r, 2 * r), 0)
    ImageDraw.Draw(masc).ellipse([0, 0, 2 * r - 1, 2 * r - 1], fill=255)
    esfera = Image.new("RGB", (2 * r, 2 * r), (238, 242, 236))
    de = ImageDraw.Draw(esfera)
    y_nivel = int(2 * r * (1 - nivel))
    de.rectangle([0, y_nivel, 2 * r, 2 * r], fill=(87, 184, 162))
    de.ellipse([-r, y_nivel - 7, 3 * r, y_nivel + 7], fill=VERDE)
    return esfera, masc, (cx - r, cy - r)


def cena(dados, fase=0.0, revelado=1.0):
    img = Image.new("RGB", (L, A), (188, 214, 232))
    d = ImageDraw.Draw(img, "RGBA")
    # cabeçalho placa
    d.rectangle([0, 0, L, 74], fill=VERDE_ESC)
    d.rectangle([0, 74, L, 80], fill=LARANJA)
    d.text((26, 14), "ARA 980 · Hidrogênio Verde", font=SERIF_B(27), fill=CREME)
    d.text((26, 47), "planta de eletrólise — simulação rotulada, custo fictício",
           font=SERIF_I(15), fill=VERDE_CL)
    # sol
    d.ellipse([806, 96, 862, 152], fill=AMARELO, outline=LARANJA, width=4)
    for ang in range(0, 360, 45):
        x1 = 834 + 36 * math.cos(math.radians(ang + fase * 20))
        y1 = 124 + 36 * math.sin(math.radians(ang + fase * 20))
        x2 = 834 + 46 * math.cos(math.radians(ang + fase * 20))
        y2 = 124 + 46 * math.sin(math.radians(ang + fase * 20))
        d.line([x1, y1, x2, y2], fill=LARANJA, width=4)
    chao_y = 428
    # chão com faixa de segurança
    d.rectangle([0, chao_y, L, A], fill=(154, 160, 138))
    d.line([0, chao_y, L, chao_y], fill=(124, 130, 104), width=4)
    for x in range(0, L, 58):
        d.rectangle([x, chao_y + 46, x + 34, chao_y + 52], fill=AMARELO)
    # eletrolisador com células e bolhas subindo
    ex, ey, ew, eh = 56, 196, 168, 232
    d.rounded_rectangle([ex, ey, ex + ew, chao_y], 10, fill=(42, 111, 98), outline=VERDE_ESC, width=4)
    d.text((ex + ew / 2, ey + 12), "ELETROLISADOR", font=MONO_B(14), fill=CREME, anchor="ma")
    for i in range(5):
        cx0 = ex + 16 + i * 29
        d.rectangle([cx0, ey + 44, cx0 + 22, chao_y - 16], fill=(207, 233, 226), outline=VERDE_ESC, width=2)
        for j in range(3):
            prog = (fase * 0.9 + i * 0.17 + j * 0.33) % 1.0
            by = chao_y - 28 - prog * (eh - 92)
            d.ellipse([cx0 + 6, by, cx0 + 16, by + 10], fill=(255, 255, 255))
    d.text((ex + ew / 2, chao_y + 10), f"{dados['produzido']:.0f} kg H₂ produzidos",
           font=MONO_B(14), fill=VERDE_ESC, anchor="ma")
    # tubo 1 + válvula + compressor
    d.rectangle([224, 252, 356, 268], fill=(200, 207, 201), outline=ACO, width=3)
    for k in range(6):
        fx = 232 + ((k * 24 + int(fase * 90)) % 118)
        d.rectangle([fx, 256, fx + 12, 264], fill=VERDE)
    d.line([290, 252, 290, 226], fill=ACO, width=7)
    valvula(d, 290, 208)
    d.rounded_rectangle([238, 292, 342, 352], 8, fill=CREME, outline=VERDE_ESC, width=3)
    d.text((290, 306), "compressor", font=SERIF_B(15), fill=VERDE_ESC, anchor="ma")
    d.text((290, 328), "perda 8%", font=MONO_B(13), fill=TERRA, anchor="ma")
    # tanques esféricos (nível cresce com o revelado)
    nivel = 0.15 + 0.5 * revelado
    for cx, cy, r, rot in [(452, 262, 84, "armazenamento"), (612, 282, 64, "")]:
        esfera, masc, pos = tanque(d, cx, cy, r, nivel if r == 84 else nivel * 0.8)
        img.paste(esfera, pos, masc)
        d = ImageDraw.Draw(img, "RGBA")
        d.ellipse([cx - r, cy - r, cx + r, cy + r], outline=VERDE_ESC, width=4)
        d.text((cx, cy - 16), "H₂", font=SERIF_B(28), fill=VERDE_ESC, anchor="ma")
        if rot:
            d.text((cx, cy - r - 26), rot, font=SERIF_B(15), fill=VERDE_ESC, anchor="ma")
    # tubo 2 + válvula até a casa
    d.rectangle([676, 306, 748, 320], fill=(200, 207, 201), outline=ACO, width=3)
    for k in range(3):
        fx = 682 + ((k * 24 + int(fase * 90)) % 58)
        d.rectangle([fx, 310, fx + 11, 317], fill=VERDE)
    d.line([712, 306, 712, 284], fill=ACO, width=6)
    valvula(d, 712, 268, 15)
    d.text((712, 232), "120 km", font=MONO_B(13), fill=VERDE_ESC, anchor="ma")
    # casa da célula a combustível com lâmpada acesa
    hx, hy = 748, 300
    d.polygon([(hx - 10, hy), (hx + 66, hy - 48), (hx + 142, hy)], fill=TERRA, outline=VERDE_ESC)
    d.rectangle([hx, hy, hx + 132, chao_y], fill=CREME, outline=VERDE_ESC, width=4)
    brilho = int(90 + 60 * revelado)
    d.ellipse([hx + 38, hy + 18, hx + 94, hy + 74], fill=(242, 193, 78, brilho))
    d.ellipse([hx + 50, hy + 30, hx + 82, hy + 62], fill=AMARELO, outline=LARANJA, width=3)
    d.rectangle([hx + 14, hy + 84, hx + 42, hy + 116], fill=(188, 214, 232), outline=VERDE_ESC, width=3)
    d.rectangle([hx + 90, hy + 84, hx + 118, hy + 116], fill=(188, 214, 232), outline=VERDE_ESC, width=3)
    d.text((hx + 66, chao_y + 10), f"{dados['final_kwh']:.0f} kWh finais",
           font=MONO_B(14), fill=VERDE_ESC, anchor="ma")
    # placa de leitura
    placa = (f"entregue {dados['entregue']:.1f} kg · ponta a ponta {dados['ponta'] * 100:.1f}% · "
             f"custo fictício {dados['custo_kg']:.2f}/kg · água {dados['agua']:.0f} L")
    d.rounded_rectangle([26, 452, 26 + d.textlength(placa, font=MONO_B(15)) + 24, 484], 6,
                        fill=VERDE_ESC)
    d.text((38, 460), placa, font=MONO_B(15), fill=CREME)
    return img


def main():
    dados = ler_demo()
    assets = RAIZ / "assets"
    assets.mkdir(exist_ok=True)
    cena(dados, fase=0.35, revelado=1.0).save(assets / "print.png")
    quadros = [cena(dados, fase=i / 14, revelado=min(1.0, i / 9)) for i in range(15)]
    quadros += [cena(dados, fase=1.0 + i / 14, revelado=1.0) for i in range(5)]
    quadros[0].save(assets / "demo.gif", save_all=True, append_images=quadros[1:],
                    duration=110, loop=0)
    print("assets gerados: print.png, demo.gif", dados)


if __name__ == "__main__":
    main()
