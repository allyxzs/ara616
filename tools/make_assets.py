#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) do ARA 616 com PIL.

Cena: arquivo de gavetas de aço à esquerda, fitas de conversa etiquetadas
à direita, com dados reais da demo fictícia. GIF anima a gaveta da Marina
abrindo e uma fita deslizando para o varal.
"""
from PIL import Image, ImageDraw, ImageFont

W, H = 820, 460
PAREDE = (74, 59, 42)
ACO = (102, 117, 111)
ACO_CLARO = (139, 154, 148)
ACO_ESCURO = (57, 66, 62)
PAPEL = (243, 234, 216)
FITA = (255, 253, 244)
TINTA = (58, 46, 34)
MUDO = (107, 90, 68)
VERMELHO = (181, 83, 60)
VERDE = (46, 111, 106)
OURO = (201, 154, 46)


def fonte(tamanho, negrito=False, mono=False):
    candidatos = []
    if mono:
        candidatos = ["/usr/share/fonts/truetype/dejavu/DejaVuSansMono-Bold.ttf" if negrito
                      else "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"]
    elif negrito:
        candidatos = ["/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf",
                      "/usr/share/fonts/truetype/lato/Lato-Bold.ttf"]
    else:
        candidatos = ["/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf",
                      "/usr/share/fonts/truetype/lato/Lato-Regular.ttf"]
    for caminho in candidatos:
        try:
            return ImageFont.truetype(caminho, tamanho)
        except OSError:
            continue
    return ImageFont.load_default()


GAVETAS = [("TODAS AS FITAS", "17"), ("Marina", "6"), ("Lúcia", "5"),
           ("Rafael", "5"), ("Sistema", "1")]
FITAS = [
    ("Marina · 14/12 09:03", "Bom dia! Alguém guardou a ata da reunião?", VERDE, ""),
    ("Lúcia · 14/12 09:10", "Vou arquivar a ata e o orçamento na gaveta.", VERMELHO, "ATA"),
    ("Rafael · 14/12 18:20", "Link do mapa: https://exemplo.invalid/mapa", VERDE, ""),
    ("Marina · 14/12 09:07", "<Mídia oculta>", OURO, "MÍDIA"),
    ("Lúcia · 15/12 08:15", "Café da manhã da equipe confirmado p/ sexta.", VERDE, ""),
]


def cena(abertura=0.0, destaque=0):
    """abertura 0..1: gaveta da Marina desliza; destaque: fita realçada."""
    img = Image.new("RGB", (W, H), PAREDE)
    d = ImageDraw.Draw(img)
    for y in range(0, H, 46):  # lambris da parede
        d.line([(0, y), (W, y)], fill=(69, 54, 38), width=2)
    # placa
    d.rounded_rectangle([28, 18, 470, 72], 5, fill=(231, 220, 195), outline=(138, 117, 84), width=2)
    d.text((44, 26), "ARA 616 · Arquivador de Chats", font=fonte(23, True), fill=TINTA)
    d.text((44, 52), "conversas salvas e pesquisáveis — só local", font=fonte(12, mono=True), fill=MUDO)
    d.text((560, 30), "127.0.0.1:6160", font=fonte(14, mono=True), fill=(216, 201, 168))
    # arquivo de aço
    d.rounded_rectangle([28, 92, 268, 436], 8, fill=ACO, outline=ACO_ESCURO, width=3)
    d.text((62, 100), "ARQUIVO · POR AUTOR", font=fonte(11, mono=True), fill=(232, 226, 207))
    y = 122
    for i, (nome, qtd) in enumerate(GAVETAS):
        dx = int(abertura * 26) if nome == "Marina" else 0
        cor = (167, 184, 177) if nome == "Marina" and abertura > 0 else ACO_CLARO
        d.rounded_rectangle([42 + dx, y, 254 + dx, y + 52], 5, fill=cor, outline=ACO_ESCURO, width=2)
        d.rectangle([58 + dx, y + 8, 238 + dx, y + 28], fill=(246, 239, 220), outline=(138, 117, 84))
        d.text((66 + dx, y + 11), nome, font=fonte(12, mono=True), fill=TINTA)
        d.text((222 + dx, y + 11), qtd, font=fonte(12, True, mono=True), fill=TINTA)
        d.arc([112 + dx, y + 26, 184 + dx, y + 52], 0, 180, fill=(47, 56, 52), width=3)
        y += 62
    # varal de fitas
    d.rounded_rectangle([296, 92, 792, 436], 6, fill=PAPEL, outline=(138, 117, 84), width=2)
    # rotuladora
    d.rounded_rectangle([314, 106, 774, 146], 10, fill=VERMELHO, outline=(124, 53, 36), width=2)
    d.text((328, 117), "ETIQUETA", font=fonte(11, mono=True), fill=(251, 233, 221))
    d.rounded_rectangle([404, 113, 660, 139], 3, fill=FITA)
    d.text((414, 118), "ata orcamento", font=fonte(14, mono=True), fill=TINTA)
    d.rounded_rectangle([670, 113, 762, 139], 6, fill=(246, 239, 220), outline=(124, 53, 36), width=2)
    d.text((682, 118), "Puxar fitas", font=fonte(12, mono=True), fill=TINTA)
    d.text((314, 154), "busca “ata orcamento”: 2 fitas · 17 msgs · 16 únicas",
           font=fonte(12, mono=True), fill=MUDO)
    y = 178
    for i, (cab, texto, cor, selo) in enumerate(FITAS):
        deslize = int(abertura * 14) if i == destaque else 0
        fundo = (255, 248, 220) if i == destaque and abertura > 0.4 else FITA
        d.rounded_rectangle([314 + deslize, y, 774, y + 42], 3, fill=fundo, outline=(203, 189, 151))
        d.rectangle([314 + deslize, y, 322 + deslize, y + 42], fill=cor)
        d.text((332 + deslize, y + 4), cab, font=fonte(11, True, mono=True), fill=VERMELHO)
        d.text((332 + deslize, y + 20), texto, font=fonte(13), fill=TINTA)
        if selo:
            d.rounded_rectangle([706, y + 6, 762, y + 24], 3, outline=VERMELHO, width=2)
            d.text((714, y + 8), selo, font=fonte(11, True, mono=True), fill=VERMELHO)
        y += 50
    return img


def main():
    cena(abertura=1.0, destaque=1).save("assets/print.png")
    quadros = []
    for i in range(12):
        t = i / 11
        abertura = t * 2 if t < 0.5 else 1 - (t - 0.5) * 1.6
        quadros.append(cena(abertura=abertura, destaque=1))
    quadros[0].save("assets/demo.gif", save_all=True, append_images=quadros[1:],
                    duration=130, loop=0)
    print("assets/print.png e assets/demo.gif gerados (820x460, 12 quadros)")


if __name__ == "__main__":
    main()
