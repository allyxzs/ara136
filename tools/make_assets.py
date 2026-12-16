#!/usr/bin/env python3
"""Gera assets/logo.svg, assets/print.png e assets/demo.gif com PIL.

Cena: teal escuro, vidro fosco, neon lima — frasco de laboratório
borbulhando com a hipótese, curva de crescimento do feijão ao lado.
Dados reais da demo (7 dias, 0,5 → 8,8 cm).
"""
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(__file__), "..")
L, A = 1100, 640
FUNDO = (8, 28, 26)
VIDRO = (19, 48, 44)
BORDA = (64, 110, 100)
TEXTO = (236, 253, 245)
MUTED = (159, 198, 186)
LIMA = (163, 230, 53)
VERDE = (22, 163, 74)

ALTURAS = [0.5, 1.2, 2.4, 3.9, 5.6, 7.1, 8.8]


def fonte(tamanho, negrito=False):
    nome = "DejaVuSans-Bold.ttf" if negrito else "DejaVuSans.ttf"
    for pasta in ("/usr/share/fonts/truetype/dejavu/", "/usr/share/fonts/"):
        caminho = pasta + nome
        if os.path.exists(caminho):
            return ImageFont.truetype(caminho, tamanho)
    return ImageFont.load_default()


def cena(dias=7):
    img = Image.new("RGB", (L, A), FUNDO)
    dr = ImageDraw.Draw(img, "RGBA")
    dr.ellipse([760, -260, 1280, 220], fill=(20, 83, 45, 110))
    dr.text((48, 32), "136", font=fonte(40, True), fill=LIMA)
    dr.text((148, 36), "Ciência para Curiosos", font=fonte(36, True), fill=TEXTO)
    dr.text((48, 88), "método científico e experimentos caseiros seguros",
            font=fonte(19), fill=MUTED)
    for i, pil in enumerate(["local 127.0.0.1:1360", "só seguros", "sem nuvem"]):
        x = 688 + i * 136
        dr.rounded_rectangle([x, 42, x + 126, 80], 19, outline=BORDA, width=2)
        dr.text((x + 12, 52), pil, font=fonte(13), fill=TEXTO)
    # Frasco
    dr.rounded_rectangle([48, 128, 368, 560], 24, fill=VIDRO,
                         outline=BORDA, width=2)
    dr.text((76, 148), "A HIPÓTESE NO FRASCO", font=fonte(14, True), fill=LIMA)
    cx = 208
    dr.polygon([(cx - 26, 196), (cx + 26, 196), (cx + 26, 252),
                (cx + 86, 380), (cx - 86, 380), (cx - 26, 252)],
               fill=(255, 255, 255, 14), outline=(159, 198, 186), width=3)
    nivel = 380 - int(70 * dias / 7)
    dr.polygon([(cx - 62, nivel + 42), (cx + 62, nivel + 42),
                (cx + 86, 380), (cx - 86, 380)], fill=LIMA + (215,))
    dr.rounded_rectangle([cx - 38, 182, cx + 38, 202], 9, fill=(47, 93, 85))
    for bx, by, r in [(cx - 24, 356, 8), (cx + 16, 342, 6), (cx - 4, 330, 5)]:
        dr.ellipse([bx - r, by - r, bx + r, by + r], fill=(236, 252, 203, 220))
    dr.text((76, 404), "Se o feijão receber luz", font=fonte(19, True), fill=TEXTO)
    dr.text((76, 432), "direta, então crescerá", font=fonte(19, True), fill=TEXTO)
    dr.text((76, 460), "mais alto em 7 dias.", font=fonte(19, True), fill=TEXTO)
    dr.text((76, 500), "Segurança: totalmente seguro.", font=fonte(15), fill=MUTED)
    # Curva de crescimento
    dr.rounded_rectangle([392, 128, 1052, 560], 24, fill=VIDRO,
                         outline=BORDA, width=2)
    dr.text((424, 148), "OBSERVAÇÕES · ALTURA DO FEIJÃO (CM)",
            font=fonte(14, True), fill=LIMA)
    x0, y0, larg, alt = 460, 470, 520, 250
    dr.line([(x0, y0 - alt - 16), (x0, y0)], fill=BORDA, width=2)
    dr.line([(x0, y0), (x0 + larg + 24, y0)], fill=BORDA, width=2)
    pontos = []
    for i, h in enumerate(ALTURAS[:dias]):
        x = x0 + i * larg // 6
        y = y0 - int(h / 8.8 * alt)
        pontos.append((x, y))
    if len(pontos) > 1:
        dr.line(pontos, fill=LIMA, width=5, joint="curve")
    for i, (x, y) in enumerate(pontos):
        dr.ellipse([x - 8, y - 8, x + 8, y + 8], fill=LIMA,
                   outline=FUNDO, width=2)
        dr.text((x - 14, y - 36), f"{ALTURAS[i]:.1f}".replace(".", ","),
                font=fonte(15, True), fill=(217, 249, 157))
        dr.text((x - 20, y0 + 12), f"dia {i + 1}", font=fonte(13), fill=MUTED)
    dr.text((424, 512), "tendência +1,42 cm/dia · desenho 100/100 · "
            "os dados apoiam a hipótese", font=fonte(17, True), fill=TEXTO)
    dr.text((48, 588), "ARA 136 · 6 experimentos seguros · nenhum dado sai da máquina",
            font=fonte(14), fill=MUTED)
    return img


LOGO = """<svg xmlns="http://www.w3.org/2000/svg" width="256" height="256" viewBox="0 0 256 256" role="img" aria-label="ARA 136 Ciência para Curiosos">
<defs><linearGradient id="g" x1="0" y1="0" x2="0" y2="1">
<stop offset="0" stop-color="#a3e635"/><stop offset="1" stop-color="#16a34a"/></linearGradient></defs>
<rect width="256" height="256" rx="56" fill="#081c1a"/>
<path d="M104 34h48v56l52 108a26 26 0 0 1-23 38H75a26 26 0 0 1-23-38l52-108z"
fill="#ffffff10" stroke="#9fc6ba" stroke-width="5"/>
<path d="M76 168l28-40h48l28 40a20 20 0 0 1-18 30H94a20 20 0 0 1-18-30z" fill="url(#g)"/>
<circle cx="112" cy="182" r="9" fill="#ecfccb"/><circle cx="142" cy="172" r="6" fill="#ecfccb"/>
<circle cx="128" cy="156" r="5" fill="#ecfccb"/>
<rect x="94" y="24" width="68" height="18" rx="9" fill="#2f5d55"/>
</svg>
"""


def main():
    os.makedirs(os.path.join(RAIZ, "assets"), exist_ok=True)
    cena(7).save(os.path.join(RAIZ, "assets", "print.png"))
    quadros = [cena(d) for d in range(1, 8)] + [cena(7)] * 5
    quadros[0].save(os.path.join(RAIZ, "assets", "demo.gif"),
                    save_all=True, append_images=quadros[1:],
                    duration=420, loop=0)
    with open(os.path.join(RAIZ, "assets", "logo.svg"), "w") as f:
        f.write(LOGO)
    print("assets gerados: logo.svg print.png demo.gif")


if __name__ == "__main__":
    main()
