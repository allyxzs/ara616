package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"
)

// Mensagem é uma fita arquivada: uma entrada da conversa exportada.
type Mensagem struct {
	Quando  time.Time `json:"quando"`
	Autor   string    `json:"autor"`
	Texto   string    `json:"texto"`
	Sistema bool      `json:"sistema"`
	Midia   bool      `json:"midia"`
	Links   []string  `json:"links,omitempty"`
	Hash    string    `json:"hash"`
}

// Estatisticas resume uma conversa arquivada.
type Estatisticas struct {
	Total        int            `json:"total"`
	Unicas       int            `json:"unicas"`
	Duplicadas   int            `json:"duplicadas"`
	Sistema      int            `json:"sistema"`
	Midia        int            `json:"midia"`
	Links        int            `json:"links"`
	Palavras     int            `json:"palavras"`
	Autores      map[string]int `json:"autores"`
	PorDia       map[string]int `json:"por_dia"`
	PorHora      map[int]int    `json:"por_hora"`
	Primeira     string         `json:"primeira,omitempty"`
	Ultima       string         `json:"ultima,omitempty"`
	MediaPalavra float64        `json:"media_palavras_por_mensagem"`
}

var (
	// [14/12/2026 09:03] Marina: texto  (também aceita segundos e ano de 2 dígitos)
	reColchete = regexp.MustCompile(`^\[(\d{1,2})/(\d{1,2})/(\d{2,4})[ ,]+(\d{1,2}):(\d{2})(?::(\d{2}))?(?:\s*[AP]M)?\]\s?(.*)$`)
	// 14/12/2026 09:05 - Lúcia: texto
	reTraco   = regexp.MustCompile(`^(\d{1,2})/(\d{1,2})/(\d{2,4})[ ,]+(\d{1,2}):(\d{2})(?::(\d{2}))?(?:\s*[AP]M)?\s+-\s+(.*)$`)
	reLink    = regexp.MustCompile(`https?://[^\s<>"')]+`)
	reEspacos = regexp.MustCompile(`\s+`)
)

var marcadoresMidia = []string{
	"<mídia oculta>", "<media omitted>", "mídia oculta", "media omitted",
	"imagem omitida", "image omitted", "áudio omitido", "audio omitted",
	"vídeo omitido", "video omitted", "documento omitido", "document omitted",
	"figurinha omitida", "sticker omitted", "<arquivo anexado>", "(arquivo anexado)",
}

// ParseConversa lê uma exportação de chat (formatos com colchetes ou com
// traço), juntando linhas de continuação à mensagem anterior. Linhas sem
// "Autor:" viram mensagens de sistema. Nada sai da máquina.
func ParseConversa(texto string) []Mensagem {
	texto = strings.ReplaceAll(texto, "\r\n", "\n")
	texto = strings.ReplaceAll(texto, "\u200e", "") // marca LTR de algumas exportações
	var msgs []Mensagem
	for _, linha := range strings.Split(texto, "\n") {
		quando, resto, ok := cabecalho(linha)
		if !ok {
			// continuação multilinha da fita anterior
			if len(msgs) > 0 && strings.TrimSpace(linha) != "" {
				msgs[len(msgs)-1].Texto += "\n" + linha
			}
			continue
		}
		m := Mensagem{Quando: quando}
		if autor, corpo, achou := strings.Cut(resto, ": "); achou && autorValido(autor) {
			m.Autor = strings.TrimSpace(autor)
			m.Texto = corpo
		} else if autor, corpo, achou := strings.Cut(resto, ":"); achou && autorValido(autor) && !strings.Contains(autor, " ") {
			m.Autor = strings.TrimSpace(autor)
			m.Texto = strings.TrimSpace(corpo)
		} else {
			m.Autor = "Sistema"
			m.Sistema = true
			m.Texto = resto
		}
		msgs = append(msgs, m)
	}
	for i := range msgs {
		finalizar(&msgs[i])
	}
	return msgs
}

func cabecalho(linha string) (time.Time, string, bool) {
	for _, re := range []*regexp.Regexp{reColchete, reTraco} {
		g := re.FindStringSubmatch(linha)
		if g == nil {
			continue
		}
		dia, mes, ano := atoi(g[1]), atoi(g[2]), atoi(g[3])
		if ano < 100 {
			ano += 2000
		}
		hora, min, seg := atoi(g[4]), atoi(g[5]), atoi(g[6])
		if dia < 1 || dia > 31 || mes < 1 || mes > 12 || hora > 23 || min > 59 || seg > 59 {
			return time.Time{}, "", false
		}
		return time.Date(ano, time.Month(mes), dia, hora, min, seg, 0, time.Local), g[7], true
	}
	return time.Time{}, "", false
}

func atoi(s string) int {
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0
		}
		n = n*10 + int(r-'0')
	}
	return n
}

// autorValido evita confundir "https://..." ou frases longas com nome de autor.
func autorValido(a string) bool {
	a = strings.TrimSpace(a)
	if a == "" || len([]rune(a)) > 40 {
		return false
	}
	if strings.ContainsAny(a, "/\\[]{}<>") {
		return false
	}
	return len(strings.Fields(a)) <= 4
}

func finalizar(m *Mensagem) {
	m.Texto = strings.TrimSpace(m.Texto)
	baixo := strings.ToLower(m.Texto)
	for _, marcador := range marcadoresMidia {
		if strings.Contains(baixo, marcador) {
			m.Midia = true
			break
		}
	}
	m.Links = reLink.FindAllString(m.Texto, -1)
	soma := sha256.Sum256([]byte(m.Quando.Format("2006-01-02 15:04:05") + "|" + m.Autor + "|" + m.Texto))
	m.Hash = hex.EncodeToString(soma[:])[:12]
}

// Normalizar remove acentos e baixa a caixa, para busca sem tropeçar em "ata"/"atá".
func Normalizar(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if limpo := semAcento(r); limpo >= 0 {
			b.WriteRune(limpo)
		}
	}
	return reEspacos.ReplaceAllString(strings.TrimSpace(b.String()), " ")
}

func semAcento(r rune) rune {
	switch r {
	case 'á', 'à', 'â', 'ã', 'ä', 'å':
		return 'a'
	case 'é', 'è', 'ê', 'ë':
		return 'e'
	case 'í', 'ì', 'î', 'ï':
		return 'i'
	case 'ó', 'ò', 'ô', 'õ', 'ö':
		return 'o'
	case 'ú', 'ù', 'û', 'ü':
		return 'u'
	case 'ç':
		return 'c'
	case 'ñ':
		return 'n'
	case 'ý', 'ÿ':
		return 'y'
	}
	if unicode.Is(unicode.Mn, r) { // acento combinante solto
		return -1
	}
	return r
}

// Buscar filtra por termos (AND, sem acento), autor opcional e só-mídia opcional.
func Buscar(msgs []Mensagem, consulta, autor string, soMidia bool) []Mensagem {
	termos := strings.Fields(Normalizar(consulta))
	autorNorm := Normalizar(autor)
	var achadas []Mensagem
	for _, m := range msgs {
		if soMidia && !m.Midia {
			continue
		}
		if autorNorm != "" && Normalizar(m.Autor) != autorNorm {
			continue
		}
		alvo := Normalizar(m.Autor + " " + m.Texto)
		ok := true
		for _, t := range termos {
			if !strings.Contains(alvo, t) {
				ok = false
				break
			}
		}
		if ok {
			achadas = append(achadas, m)
		}
	}
	return achadas
}

// Deduplicar mantém a primeira ocorrência de cada hash e conta as repetidas.
func Deduplicar(msgs []Mensagem) (unicas []Mensagem, duplicadas int) {
	vistos := map[string]bool{}
	for _, m := range msgs {
		if vistos[m.Hash] {
			duplicadas++
			continue
		}
		vistos[m.Hash] = true
		unicas = append(unicas, m)
	}
	return unicas, duplicadas
}

// CalcularEstatisticas resume autores, dias, horas, mídia, links e palavras.
func CalcularEstatisticas(msgs []Mensagem) Estatisticas {
	e := Estatisticas{
		Total:   len(msgs),
		Autores: map[string]int{},
		PorDia:  map[string]int{},
		PorHora: map[int]int{},
	}
	_, e.Duplicadas = Deduplicar(msgs)
	e.Unicas = e.Total - e.Duplicadas
	for _, m := range msgs {
		e.Autores[m.Autor]++
		e.PorDia[m.Quando.Format("2006-01-02")]++
		e.PorHora[m.Quando.Hour()]++
		e.Links += len(m.Links)
		e.Palavras += len(strings.Fields(m.Texto))
		if m.Sistema {
			e.Sistema++
		}
		if m.Midia {
			e.Midia++
		}
	}
	if len(msgs) > 0 {
		e.Primeira = msgs[0].Quando.Format("02/01/2006 15:04")
		e.Ultima = msgs[len(msgs)-1].Quando.Format("02/01/2006 15:04")
		e.MediaPalavra = float64(e.Palavras) / float64(len(msgs))
	}
	return e
}

// AutoresOrdenados devolve autores por contagem desc, nome asc (determinístico).
func AutoresOrdenados(e Estatisticas) []string {
	nomes := make([]string, 0, len(e.Autores))
	for n := range e.Autores {
		nomes = append(nomes, n)
	}
	sort.Slice(nomes, func(i, j int) bool {
		if e.Autores[nomes[i]] != e.Autores[nomes[j]] {
			return e.Autores[nomes[i]] > e.Autores[nomes[j]]
		}
		return nomes[i] < nomes[j]
	})
	return nomes
}

var (
	// senha: valor | token=valor | api_key valor | Bearer valor
	reSegredoRotulado = regexp.MustCompile(`(?i)\b(senha|password|passwd|token|api[_-]?key|secret|segredo|bearer)\b(\s*[:=]?\s*)(\S+)`)
	// sequências longas com cara de chave (hex/base64), 24+ caracteres
	reSegredoLongo = regexp.MustCompile(`\b[A-Za-z0-9_\-]{24,}\b`)
)

// MascararSegredos troca segredos por •••• + últimos 4 caracteres.
// Devolve o texto mascarado e quantos segredos foram escondidos.
func MascararSegredos(s string) (string, int) {
	n := 0
	mascara := func(v string) string {
		n++
		r := []rune(v)
		if len(r) <= 4 {
			return "••••"
		}
		return "••••" + string(r[len(r)-4:])
	}
	s = reSegredoRotulado.ReplaceAllStringFunc(s, func(trecho string) string {
		g := reSegredoRotulado.FindStringSubmatch(trecho)
		return g[1] + g[2] + mascara(g[3])
	})
	s = reSegredoLongo.ReplaceAllStringFunc(s, func(trecho string) string {
		// não mascarar palavras longas comuns sem dígito nem mistura de caixa
		temDigito, temMaiuscula := false, false
		for _, r := range trecho {
			temDigito = temDigito || unicode.IsDigit(r)
			temMaiuscula = temMaiuscula || unicode.IsUpper(r)
		}
		if !temDigito || !temMaiuscula {
			return trecho
		}
		return mascara(trecho)
	})
	return s, n
}

// ExportarMarkdown gera a fita filtrada em Markdown, com segredos mascarados.
func ExportarMarkdown(msgs []Mensagem, titulo string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n%d mensagem(ns) arquivada(s). Segredos mascarados.\n\n", titulo, len(msgs))
	for _, m := range msgs {
		texto, _ := MascararSegredos(m.Texto)
		texto = strings.ReplaceAll(texto, "\n", "\n> ")
		fmt.Fprintf(&b, "- **%s — %s:** %s\n", m.Quando.Format("02/01/2006 15:04"), m.Autor, texto)
	}
	return b.String()
}

// ExportarJSON gera a fita filtrada em JSON, com segredos mascarados.
func ExportarJSON(msgs []Mensagem) (string, error) {
	type item struct {
		Quando  string   `json:"quando"`
		Autor   string   `json:"autor"`
		Texto   string   `json:"texto"`
		Sistema bool     `json:"sistema"`
		Midia   bool     `json:"midia"`
		Links   []string `json:"links,omitempty"`
		Hash    string   `json:"hash"`
	}
	itens := make([]item, 0, len(msgs))
	for _, m := range msgs {
		texto, _ := MascararSegredos(m.Texto)
		itens = append(itens, item{m.Quando.Format("2006-01-02T15:04:05"), m.Autor, texto, m.Sistema, m.Midia, m.Links, m.Hash})
	}
	dados, err := json.MarshalIndent(itens, "", "  ")
	if err != nil {
		return "", err
	}
	return string(dados) + "\n", nil
}
