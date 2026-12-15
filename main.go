package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

const versao = "1.0.0"

const ajuda = `ARA 616 — Arquivador de Chats
Conversas salvas e pesquisáveis, em gavetas locais. Nada sai da máquina.

Uso:
  ara616 demo                          demonstração offline com conversa fictícia
  ara616 analisar <arquivo.txt>        estatísticas da exportação de chat
  ara616 buscar <arquivo.txt> <termos> busca AND sem acento (ex.: ata orcamento)
  ara616 exportar <arquivo.txt> [--formato md|json] [--termo x] [--autor Nome]
  ara616 grafico [arquivo.svg]         gráfico SVG gerado pelo próprio código
  ara616 serve                         interface web em http://127.0.0.1:6160
  ara616 --version | --help

Formatos lidos: "[dd/mm/aaaa hh:mm] Autor: msg" e "dd/mm/aaaa hh:mm - Autor: msg",
com mensagens multilinha, avisos de sistema e marcadores de mídia.
Integração externa: nenhuma por padrão. Só entra arquivo que você indicar;
segredos são mascarados (••••1234) em toda saída.`

func main() {
	if err := executar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func executar(args []string) error {
	if len(args) == 0 {
		fmt.Println(ajuda)
		return nil
	}
	switch args[0] {
	case "--version", "-version", "version":
		fmt.Println("ara616", versao)
		return nil
	case "--help", "-help", "-h", "help":
		fmt.Println(ajuda)
		return nil
	case "demo":
		fmt.Print(textoDemo())
		return nil
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			return err
		}
		fmt.Println("gráfico escrito em", destino)
		return nil
	case "serve":
		return servir()
	case "analisar":
		msgs, err := lerArquivo(args)
		if err != nil {
			return err
		}
		fmt.Print(resumoTexto(msgs))
		return nil
	case "buscar":
		if len(args) < 3 {
			return fmt.Errorf("uso: ara616 buscar <arquivo.txt> <termos...>")
		}
		msgs, err := lerArquivo(args)
		if err != nil {
			return err
		}
		achadas := Buscar(msgs, strings.Join(args[2:], " "), "", false)
		fmt.Printf("%d fita(s) encontrada(s):\n", len(achadas))
		for _, m := range achadas {
			texto, _ := MascararSegredos(m.Texto)
			fmt.Printf("- %s %s: %s\n", m.Quando.Format("02/01/2006 15:04"), m.Autor, strings.ReplaceAll(texto, "\n", " "))
		}
		return nil
	case "exportar":
		return exportar(args[1:])
	default:
		return fmt.Errorf("comando desconhecido %q (veja --help)", args[0])
	}
}

func lerArquivo(args []string) ([]Mensagem, error) {
	if len(args) < 2 {
		return nil, fmt.Errorf("uso: ara616 %s <arquivo.txt>", args[0])
	}
	dados, err := os.ReadFile(args[1])
	if err != nil {
		return nil, err
	}
	msgs := ParseConversa(string(dados))
	if len(msgs) == 0 {
		return nil, fmt.Errorf("nenhuma mensagem reconhecida em %s", args[1])
	}
	return msgs, nil
}

func exportar(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("uso: ara616 exportar <arquivo.txt> [--formato md|json] [--termo x] [--autor Nome]")
	}
	fs := flag.NewFlagSet("exportar", flag.ContinueOnError)
	formato := fs.String("formato", "md", "md ou json")
	termo := fs.String("termo", "", "filtrar por termos (AND, sem acento)")
	autor := fs.String("autor", "", "filtrar por autor")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	dados, err := os.ReadFile(args[0])
	if err != nil {
		return err
	}
	msgs := Buscar(ParseConversa(string(dados)), *termo, *autor, false)
	switch *formato {
	case "md", "markdown":
		fmt.Print(ExportarMarkdown(msgs, "Conversa arquivada — ARA 616"))
		return nil
	case "json":
		saida, err := ExportarJSON(msgs)
		if err != nil {
			return err
		}
		fmt.Print(saida)
		return nil
	default:
		return fmt.Errorf("formato %q desconhecido (use md ou json)", *formato)
	}
}
