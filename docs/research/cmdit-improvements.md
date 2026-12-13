# Pesquisa — melhorias do cmdit (2026-12)

Perguntas que mudam decisão antes do spec de melhorias. Status: `aberta` até o
achado estar registrado abaixo com evidência. Tier 2 (bibliotecas já presentes
no grafo de módulos + decisões de arquitetura internas).

| ID | Pergunta | Muda qual decisão | Status |
|----|----------|-------------------|--------|
| Q1 | `charmbracelet/x/ansi v0.11.6` expõe largura/truncamento/wrap ANSI-aware e qual licença? | Pipeline de render sobre a lib vs. hand-roll | fechada |
| Q2 | `aymanbagabas/go-osc52/v2 v2.0.1` tem API de cópia OSC52 e qual licença? | Clipboard do sistema via OSC52 vs. dependência nativa | fechada |
| Q3 | OSC52 é suportado por terminais relevantes e quais os limites? | OSC52 padrão ligado vs. opt-in; cap de payload | fechada |
| Q4 | LSP `didChange`: full sync com debounce vs. incremental | Forma de sincronização do LSP | fechada por escopo (sem fonte externa) |
| Q5 | Renomear module path para `github.com/alexlivre/cmdit` | WS6 (module path unificado ao repo publicado) | fechada por verificação local |

## Ciclos fechados

### R1 — `charmbracelet/x/ansi` serve de base para render ANSI-aware

- **Afirmação:** o pacote já presente no grafo (`go.mod:12`, v0.11.6) expõe
  `StringWidth`, `Truncate`, `TruncateLeft`, `Cut`, `Strip`, `Hardwrap`,
  `Wordwrap` e `Wrap`; largura e corte ignoram códigos ANSI e contam caracteres
  largos (CJK/emoji) como 2 células. `StringWidth` trata o texto como grafemas;
  as variantes `*Wc` tratam runas/caracteres largos. Licença MIT.
- **Evidência:**
  - https://pkg.go.dev/github.com/charmbracelet/x/ansi@v0.11.6 — publicado em
    Feb 4, 2026; License: MIT; índice de funções (aberto em 2026-12-13).
  - https://raw.githubusercontent.com/charmbracelet/x/ansi/v0.11.6/ansi/width.go
    — doc de `StringWidth`/`StringWidthWc` e `Strip` (aberto em 2026-12-13).
  - https://raw.githubusercontent.com/charmbracelet/x/ansi/v0.11.6/ansi/truncate.go
    — `Cut`, `Truncate`, `TruncateLeft` “aware of ANSI escape codes … accounts
    for wide-characters” (aberto em 2026-12-13).
  - https://raw.githubusercontent.com/charmbracelet/x/ansi/v0.11.6/LICENSE —
    MIT (aberto em 2026-12-13).
- **Aplicabilidade:** a pipeline de render pode medir largura, cortar janela
  horizontal e truncar linha sem quebrar sequências de estilo, em vez de fatiar
  bytes de strings já coloridas. Entra como dependência direta (já está no grafo
  via Bubble Tea/Lip Gloss).
- **Ressalva:** `Truncate` e `Cut` esperam texto **com** ANSI; a pipeline ainda
  precisa compor overlays (seleção, busca) em nível de runa antes de estilizar,
  para não depender de posições de byte. A lib não resolve tokenização.

### R2 — `go-osc52/v2` cobre o lado “copiar para o sistema”

- **Afirmação:** `osc52.New(text)` produz a sequência `OSC 52 ; c ; <base64> BEL`;
  `Sequence` implementa `io.WriterTo` e tem modos `Tmux()`, `Screen()` e
  `Limit(n)`; `Limit` **descarta** a cópia inteira quando o texto excede o
  limite. Licença MIT.
- **Evidência:**
  - https://raw.githubusercontent.com/aymanbagabas/go-osc52/v2.0.1/osc52.go —
    doc do pacote, `New`, `Limit`, `WriteTo` (aberto em 2026-12-13).
  - https://raw.githubusercontent.com/aymanbagabas/go-osc52/v2.0.1/LICENSE —
    MIT (aberto em 2026-12-13).
  - Versão no grafo: `go.mod:7` (`v2.0.1`, indireta via Bubbles).
- **Aplicabilidade:** `Ctrl+C`/`Ctrl+X` podem publicar no clipboard do terminal
  via OSC52 sem dependência nativa/CGo, mantendo o clipboard interno como fonte
  do `Ctrl+V`. Emitir em `stderr` quando `stderr` for terminal.
- **Ressalva:** `Limit` falha silenciosamente (retorna string vazia) — o editor
  deve checar o tamanho antes de emitir e avisar na status bar. A lib não lê o
  clipboard.

### R3 — OSC52: suporte amplo, leitura bloqueada, limite de payload

- **Afirmação:** OSC52 é suportado por alacritty, contour, foot, hterm, iTerm2,
  kitty, rxvt, st, tmux, wezterm, Windows Terminal e zellij; tmux atua como
  emulador e trata OSC52 (cópia propaga, leitura devolve o buffer do tmux);
  sequências muito grandes são descartadas por limite de implementação (no caso
  clássico do tmux, teto de 100.000 bytes de sequência ≈ 74.994 bytes de texto).
- **Evidência:**
  - https://kalnytskyi.com/posts/on-tmux-osc52-support/ (14 Nov 2023; lista de
    terminais e comportamento do tmux; aberto em 2026-12-13).
  - https://sunaku.github.io/tmux-yank-osc52.html (19 Apr 2014, atualizado 4 Jul
    2023; cálculo 100.000 bytes de sequência / 74.994 de texto e
    `allow-passthrough` no tmux 3.3+; aberto em 2026-12-13).
- **Aplicabilidade:** OSC52 ligado por padrão para escrita, com cap conservador
  de payload e mensagem quando o texto excede; **não** implementar leitura via
  OSC52 (terminais bloqueiam; tmux devolveria o buffer dele).
- **Ressalva:** o teto de 74.994 bytes é observação de 2014 sobre tmux, não regra
  universal; outros terminais variam. Por isso o cap é configurável
  (`osc52_max_bytes`), conservador por padrão, e a cópia interna nunca é
  afetada.

### R4 — LSP: manter full sync com debounce (decisão de escopo)

- **Afirmação:** o cliente atual envia o documento inteiro em cada edição
  (`internal/editor/lsp_integration.go:78-86`), síncrono na chamada. A
  alternativa incremental exigiria converter posições de runas para offsets
  UTF-16 (`internal/lsp/lsp.go:53`) e fatiar mudanças a cada tecla.
- **Evidência:** código local citado acima (verificado em 2026-12-13). Não há
  fonte externa necessária para a decisão: a troca é custo/risco interno.
- **Aplicabilidade:** manter full sync, coalescer em janela de 120 ms e enviar
  somente o último texto; versão monotônica. Incremental fica como non-goal.
- **Ressalva:** em arquivos muito grandes o payload por envio continua O(n);
  aceitável porque é limitado a um envio por rajada, não por tecla.

### R5 — Module path: alinhar ao repositório publicado

- **Afirmação:** o repositório canônico é público em
  `https://github.com/alexlivre/cmdit` (branch `main`), enquanto `go.mod:1`
  declara `module github.com/alexb/cmdit` e README/installers usam `alexlivre`.
- **Evidência:** `gh repo view alexlivre/cmdit --json name,url,defaultBranchRef,isPrivate`
  → `cmdit`, `main`, público (2026-12-13); `go.mod:1`; `README.md:99`;
  `install.sh:7`; `install.ps1:8`.
- **Aplicabilidade:** renomear o module path e todos os imports para
  `github.com/alexlivre/cmdit`, tornando `go install ...@latest` coerente com o
  repositório. Verificação executável: `go build ./...`, `go vet ./...`,
  `go test ./...`.
- **Ressalva:** é mudança mecânica e reversível (um commit). Consumidores externos
  não existem: todos os pacotes são `internal`.

## Fontes consultadas (abertas)

| Fonte | Versão/data | Uso |
|---|---|---|
| pkg.go.dev/github.com/charmbracelet/x/ansi@v0.11.6 | v0.11.6, 2026-02-04 | API e licença (R1) |
| raw …/x/ansi/v0.11.6/ansi/width.go | v0.11.6 | semântica de `StringWidth` (R1) |
| raw …/x/ansi/v0.11.6/ansi/truncate.go | v0.11.6 | `Cut`/`Truncate` ANSI-aware (R1) |
| raw …/x/ansi/v0.11.6/LICENSE | v0.11.6 | MIT (R1) |
| raw …/go-osc52/v2.0.1/osc52.go | v2.0.1 | API e `Limit` (R2) |
| raw …/go-osc52/v2.0.1/LICENSE | v2.0.1 | MIT (R2) |
| kalnytskyi.com/posts/on-tmux-osc52-support | 2023-11-14 | suporte e leitura via tmux (R3) |
| sunaku.github.io/tmux-yank-osc52.html | 2014-04-19, rev. 2023-07-04 | limite de payload (R3) |

## Lacunas declaradas

- Não foi medido o custo real de render/tokenização no hardware alvo; o spec fixa
  a **estrutura** (sem cópias do buffer por frame) e benchmarks informativos, não
  um gate numérico de CI.
- Não foi verificado o comportamento de OSC52 em todos os terminais listados; o
  desenho tolera terminais que ignoram a sequência (cópia interna permanece).
- Contagem de testes/cobertura do README não foi reproduzida nesta sessão
  (`go test` não é executável no ambiente do arquiteto); o spec exige regenerar a
  evidência na execução.
