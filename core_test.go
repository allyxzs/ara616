package main

import (
	"strings"
	"testing"
)

func TestParseDoisFormatosEMultilinha(t *testing.T) {
	msgs := ParseConversa("[14/12/2026 09:03] Marina: bom dia\ncontinuação da fita\n14/12/2026 09:05 - Lúcia: oi: tudo bem?\n")
	if len(msgs) != 2 {
		t.Fatalf("esperava 2, veio %d", len(msgs))
	}
	if msgs[0].Autor != "Marina" || !strings.Contains(msgs[0].Texto, "continuação") {
		t.Fatalf("multilinha falhou: %+v", msgs[0])
	}
	if msgs[1].Autor != "Lúcia" || msgs[1].Texto != "oi: tudo bem?" {
		t.Fatalf("formato traço falhou: %+v", msgs[1])
	}
}

func TestSistemaEMidia(t *testing.T) {
	msgs := ParseConversa("[14/12/2026 09:02] Mensagens protegidas com criptografia.\n[14/12/2026 09:07] Marina: <Mídia oculta>\n")
	if !msgs[0].Sistema || msgs[0].Autor != "Sistema" {
		t.Fatalf("sistema: %+v", msgs[0])
	}
	if !msgs[1].Midia {
		t.Fatalf("mídia: %+v", msgs[1])
	}
}

func TestBuscaSemAcentoAND(t *testing.T) {
	msgs := mensagensDemo()
	if got := len(Buscar(msgs, "orcamento", "", false)); got != 4 {
		t.Fatalf("orcamento sem acento: %d, esperava 4", got)
	}
	if got := len(Buscar(msgs, "ata orcamento", "", false)); got != 2 {
		t.Fatalf("AND ata+orcamento: %d, esperava 2", got)
	}
	if got := len(Buscar(msgs, "cafe", "Rafael", false)); got != 1 {
		t.Fatalf("cafe do Rafael: %d, esperava 1", got)
	}
	if got := len(Buscar(msgs, "", "", true)); got != 2 {
		t.Fatalf("só mídia: %d, esperava 2", got)
	}
}

func TestEstatisticasDemo(t *testing.T) {
	e := CalcularEstatisticas(mensagensDemo())
	if e.Total != 17 || e.Unicas != 16 || e.Duplicadas != 1 {
		t.Fatalf("totais: %+v", e)
	}
	if e.Sistema != 1 || e.Midia != 2 || e.Links != 1 {
		t.Fatalf("sistema/mídia/links: %+v", e)
	}
	if e.Autores["Marina"] != 6 || e.Autores["Rafael"] != 5 || e.Autores["Lúcia"] != 5 {
		t.Fatalf("autores: %v", e.Autores)
	}
	if e.PorDia["2026-12-14"] != 11 || e.PorDia["2026-12-15"] != 6 || e.PorHora[9] != 9 {
		t.Fatalf("dias/horas: %v %v", e.PorDia, e.PorHora)
	}
}

func TestDeduplicarPorHash(t *testing.T) {
	unicas, dup := Deduplicar(mensagensDemo())
	if len(unicas) != 16 || dup != 1 {
		t.Fatalf("unicas=%d dup=%d", len(unicas), dup)
	}
}

func TestMascararSegredos(t *testing.T) {
	saida, n := MascararSegredos("token: abcdef9876 e senha=minhasenha1234 fim")
	if n != 2 || strings.Contains(saida, "abcdef") || strings.Contains(saida, "minhasenha") {
		t.Fatalf("mascaramento falhou: %q n=%d", saida, n)
	}
	if !strings.Contains(saida, "••••9876") || !strings.Contains(saida, "••••1234") {
		t.Fatalf("últimos 4: %q", saida)
	}
	longo, n2 := MascararSegredos("chave AbC123xYz987QwErTy4567Zz9 aqui")
	if n2 != 1 || strings.Contains(longo, "AbC123") {
		t.Fatalf("segredo longo: %q n=%d", longo, n2)
	}
}

func TestExportarMarkdownEJSON(t *testing.T) {
	msgs := Buscar(mensagensDemo(), "ata", "", false)
	md := ExportarMarkdown(msgs, "Teste")
	if !strings.HasPrefix(md, "# Teste") || !strings.Contains(md, "Marina") {
		t.Fatalf("markdown: %q", md)
	}
	js, err := ExportarJSON(msgs)
	if err != nil || !strings.Contains(js, `"autor"`) {
		t.Fatalf("json: %v %q", err, js)
	}
}

func TestNormalizar(t *testing.T) {
	if Normalizar("  Orçamento   AÇÃO ") != "orcamento acao" {
		t.Fatalf("normalizar: %q", Normalizar("  Orçamento   AÇÃO "))
	}
}
