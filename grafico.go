package main

import (
	"fmt"
	"html"
	"strings"
)

// graficoSVG desenha, de forma determinística, as fitas por autor e por hora
// da conversa fictícia da demo. Gerado pelo próprio código (comando grafico).
func graficoSVG() string {
	msgs := mensagensDemo()
	e := CalcularEstatisticas(msgs)
	autores := AutoresOrdenados(e)
	cores := []string{"#b5533c", "#2e6f6a", "#c99a2e", "#5b5ea6", "#7a4a6b"}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="820" height="360" viewBox="0 0 820 360" role="img">` + "\n")
	b.WriteString(`<rect width="820" height="360" fill="#f3ead8"/>` + "\n")
	b.WriteString(`<text x="36" y="44" font-family="Georgia,serif" font-size="24" fill="#3a2e22">ARA 616 — fitas por gaveta (demo fictícia)</text>` + "\n")
	fmt.Fprintf(&b, `<text x="36" y="70" font-family="monospace" font-size="13" fill="#6b5a44">%d mensagens · %d únicas · %d duplicada(s) · %d mídia · %d link(s)</text>`+"\n",
		e.Total, e.Unicas, e.Duplicadas, e.Midia, e.Links)
	// Barras por autor, como etiquetas de gaveta.
	maximo := 1
	for _, nome := range autores {
		if e.Autores[nome] > maximo {
			maximo = e.Autores[nome]
		}
	}
	for i, nome := range autores {
		y := 96 + i*44
		largura := e.Autores[nome] * 420 / maximo
		fmt.Fprintf(&b, `<rect x="36" y="%d" width="150" height="30" rx="4" fill="#e7dcc3" stroke="#8a7554"/>`+"\n", y)
		fmt.Fprintf(&b, `<text x="48" y="%d" font-family="monospace" font-size="14" fill="#3a2e22">%s</text>`+"\n", y+20, html.EscapeString(nome))
		fmt.Fprintf(&b, `<rect x="200" y="%d" width="%d" height="30" rx="4" fill="%s"/>`+"\n", y, largura, cores[i%len(cores)])
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="15" fill="#3a2e22">%d</text>`+"\n", 210+largura, y+20, e.Autores[nome])
	}
	// Fitas por hora do dia, na base.
	base := 330
	b.WriteString(`<text x="36" y="300" font-family="monospace" font-size="12" fill="#6b5a44">por hora:</text>` + "\n")
	for h := 0; h < 24; h++ {
		n := e.PorHora[h]
		altura := n * 12
		x := 120 + h*28
		if n > 0 {
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="18" height="%d" fill="#2e6f6a"/>`+"\n", x, base-altura, altura)
			fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="10" fill="#3a2e22">%02d</text>`+"\n", x, base+14, h)
		}
	}
	b.WriteString("</svg>\n")
	return b.String()
}
