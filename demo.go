package main

import (
	_ "embed"
	"fmt"
	"sort"
	"strings"
)

// Conversa fictícia embutida: a demo é 100% offline e determinística.
//
//go:embed exemplo/conversa-ficticia.txt
var conversaDemo string

func mensagensDemo() []Mensagem { return ParseConversa(conversaDemo) }

func resumoTexto(msgs []Mensagem) string {
	e := CalcularEstatisticas(msgs)
	var b strings.Builder
	fmt.Fprintf(&b, "mensagens: %d (únicas %d, duplicadas %d)\n", e.Total, e.Unicas, e.Duplicadas)
	fmt.Fprintf(&b, "período: %s → %s\n", e.Primeira, e.Ultima)
	fmt.Fprintf(&b, "sistema: %d · mídia: %d · links: %d · palavras: %d (média %.1f/msg)\n",
		e.Sistema, e.Midia, e.Links, e.Palavras, e.MediaPalavra)
	b.WriteString("autores:")
	for _, nome := range AutoresOrdenados(e) {
		fmt.Fprintf(&b, " %s=%d", nome, e.Autores[nome])
	}
	b.WriteString("\ndias:")
	dias := make([]string, 0, len(e.PorDia))
	for d := range e.PorDia {
		dias = append(dias, d)
	}
	sort.Strings(dias)
	for _, d := range dias {
		fmt.Fprintf(&b, " %s=%d", d, e.PorDia[d])
	}
	b.WriteString("\nhoras:")
	horas := make([]int, 0, len(e.PorHora))
	for h := range e.PorHora {
		horas = append(horas, h)
	}
	sort.Ints(horas)
	for _, h := range horas {
		fmt.Fprintf(&b, " %02dh=%d", h, e.PorHora[h])
	}
	b.WriteString("\n")
	return b.String()
}

func textoDemo() string {
	msgs := mensagensDemo()
	var b strings.Builder
	b.WriteString("ARA 616 — Arquivador de Chats · demo offline (conversa fictícia local)\n")
	b.WriteString(resumoTexto(msgs))
	for _, consulta := range []string{"ata", "ata orcamento", "cafe"} {
		achadas := Buscar(msgs, consulta, "", false)
		fmt.Fprintf(&b, "busca %q: %d fita(s)", consulta, len(achadas))
		if len(achadas) > 0 {
			texto, _ := MascararSegredos(achadas[0].Texto)
			fmt.Fprintf(&b, " · 1ª: %s: %s", achadas[0].Autor, strings.ReplaceAll(texto, "\n", " "))
		}
		b.WriteString("\n")
	}
	// Exemplo sintético de mascaramento (valor fictício, só aparece mascarado).
	mascarado, n := MascararSegredos("token: ficticio-demo-9876")
	fmt.Fprintf(&b, "mascaramento (%d segredo fictício): %s\n", n, mascarado)
	unicas, dup := Deduplicar(msgs)
	fmt.Fprintf(&b, "deduplicação por hash: %d únicas, %d duplicada(s) fora da gaveta\n", len(unicas), dup)
	return b.String()
}
