<p align="center"><img src="assets/demo.gif" alt="ARA 616 em ação: gaveta abrindo e fita de conversa deslizando" width="820"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo do ARA 616" width="96"></p>

# ARA 616 — Arquivador de Chats

> **Cada conversa na sua gaveta, cada fita com etiqueta — e a busca acha sem tropeçar no acento.**

Ferramenta **local e privada** (Go, só biblioteca padrão) que arquiva
exportações de chat e as torna pesquisáveis: lê os formatos
`[dd/mm/aaaa hh:mm] Autor: msg` e `dd/mm/aaaa hh:mm - Autor: msg`, junta
mensagens multilinha, reconhece avisos de sistema e marcadores de mídia,
indexa sem acento, deduplica por hash e exporta o recorte filtrado em
Markdown ou JSON — com segredos sempre mascarados (`••••1234`).
Nada sai da máquina: sem nuvem, sem CDN, sem conta, sem conexão viva fingida.

## O que faz

- **Parser de exportação de chat** — os dois formatos acima (com segundos
  opcionais), continuação multilinha colada na fita anterior, mensagens de
  sistema (sem autor), mídia (`<Mídia oculta>`, `documento omitido`…) e links.
- **Busca AND sem acento** — `ata orcamento` acha “ata e o orçamento”;
  filtro opcional por autor e por só-mídia.
- **Estatísticas** — total, únicas/duplicadas, sistema, mídia, links,
  palavras (com média), contagem por autor, por dia e por hora.
- **Deduplicação por hash** — SHA-256 de data+autor+texto; a repetida sai da gaveta.
- **Exportação filtrada** — Markdown ou JSON, com mascaramento de segredos
  rotulados (`senha:`, `token=`, `Bearer …`) e de chaves longas.
- **Interface-objeto** — um arquivo de gavetas de aço: cada autor é uma
  gaveta etiquetada que desliza ao abrir; as conversas são fitas de papel
  penduradas, com selo de MÍDIA/SISTEMA e uma rotuladora vermelha de busca.

## Exemplo real (demo fictícia, valores conferidos)

A demo usa a conversa fictícia local de
[`exemplo/conversa-ficticia.txt`](exemplo/conversa-ficticia.txt) — dados
inventados, rotulados como tal, 100% offline e determinística:

```console
$ ./bin/ara616 demo
ARA 616 — Arquivador de Chats · demo offline (conversa fictícia local)
mensagens: 17 (únicas 16, duplicadas 1)
período: 14/12/2026 09:02 → 15/12/2026 12:32
sistema: 1 · mídia: 2 · links: 1 · palavras: 146 (média 8.6/msg)
autores: Marina=6 Lúcia=5 Rafael=5 Sistema=1
dias: 2026-12-14=11 2026-12-15=6
horas: 08h=3 09h=9 12h=3 18h=2
busca "ata": 5 fita(s) · 1ª: Marina: Bom dia! Alguém guardou a ata da reunião de ontem?
busca "ata orcamento": 2 fita(s) · 1ª: Lúcia: Vou arquivar a ata e o orçamento na gaveta de dezembro.
busca "cafe": 2 fita(s) · 1ª: Lúcia: Café da manhã da equipe confirmado para sexta.
mascaramento (1 segredo fictício): token: ••••9876
deduplicação por hash: 16 únicas, 1 duplicada(s) fora da gaveta
```

Ou seja: das **17 mensagens**, 1 é duplicada (a Lúcia arquivou duas vezes),
2 são mídia, 1 é aviso de sistema e 1 traz link. A busca `orcamento` (sem
acento) encontra **4** fitas; `ata orcamento` (AND) estreita para **2**.

<p align="center"><img src="assets/print.png" alt="Arquivo de gavetas com fitas etiquetadas" width="820"></p>

<p align="center"><img src="assets/grafico.svg" alt="Gráfico de fitas por autor e por hora, gerado pelo próprio código" width="820"></p>

## Como rodar

Requer Go 1.22+ (só stdlib; nenhum download de dependência).

```bash
./bin/ara616 demo                                   # demonstração offline
./bin/ara616 analisar exemplo/conversa-ficticia.txt # estatísticas de um arquivo seu
./bin/ara616 buscar exemplo/conversa-ficticia.txt ata orcamento
./bin/ara616 exportar exemplo/conversa-ficticia.txt --formato md --termo ata
./bin/ara616 exportar exemplo/conversa-ficticia.txt --formato json --autor Marina
./bin/ara616 grafico assets/grafico.svg             # gráfico SVG do próprio código
./bin/ara616 serve                                  # interface web local
./bin/ara616 --version
./bin/ara616 --help
```

Ou via Makefile: `make build`, `make test`, `make demo`, `make grafico`,
`make serve`, `make assets`, `make check`, `make clean`.

## Interface web

`./bin/ara616 serve` sobe **só em `http://127.0.0.1:6160`** (localhost).
À esquerda, o arquivo de aço com uma gaveta por autor (clique e ela desliza
aberta); à direita, as fitas penduradas e a rotuladora de busca sem acento.
Embaixo, dá para colar outra exportação de chat e arquivá-la na hora —
processada localmente, com segredos mascarados na exibição.

## API JSON (local)

| Rota | O que devolve |
|---|---|
| `GET /` | a interface de gavetas e fitas |
| `GET /api/health` | `{"ok":true,"agente":"ara616","versao":"1.0.0"}` |
| `GET /api/demo` | estatísticas + fitas da conversa fictícia (rotulada) |
| `POST /api/buscar` | `{"texto":"…","consulta":"ata orcamento","autor":"Lúcia","so_midia":false}` → fitas que casam (sem `texto`, usa a demo) |
| `POST /api/analisar` | `{"texto":"…"}` → estatísticas + fitas da conversa colada |

## Testes

```bash
go vet ./...
go test ./... -count=1 -v   # 13 testes: parser, busca, estatísticas,
                            # deduplicação, mascaramento, exportação,
                            # demo determinística, gráfico e servidor
make check                  # testes + gráfico byte a byte + demo
```

## Privacidade e integração externa

- **Local/privado por construção:** o servidor escuta apenas em
  `127.0.0.1:6160`; a CLI lê somente o arquivo que você indicar.
- **Nenhuma integração externa por padrão.** Não há URL, credencial nem
  sincronização escondida: demo, testes e CI são 100% offline, com dados
  fictícios locais rotulados. Se um dia você quiser ligar algo externo,
  será por arquivo/flag explicitamente indicados por você — nunca automático.
- **Segredos mascarados** em toda saída (CLI, API, exportação, UI):
  `token: ••••9876`. Nenhum segredo mora em exemplo, README ou log.
- Sem fingir conexão viva: a demo é simulação local e diz isso na cara.

## Estrutura

```
main.go        CLI (demo/analisar/buscar/exportar/grafico/serve)
core.go        parser, normalização, busca, estatísticas, máscara, exportação
demo.go        demo offline determinística (conversa fictícia embutida)
grafico.go     grafico.svg gerado pelo próprio código
web.go         servidor 127.0.0.1:6160 + API JSON
pagina.go      UI-objeto: arquivo de gavetas com fitas etiquetadas
exemplo/       conversa fictícia usada pela demo e pelos testes
tools/         make_assets.py (print.png + demo.gif com PIL)
assets/        logo.svg, print.png, demo.gif, grafico.svg
```

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
