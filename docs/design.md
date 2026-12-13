# Design — cmdit

Contrato de funcionamento do **cmdit** (editor de texto TUI, Go + Bubble Tea) e
do programa de melhorias em curso. O *porquê* das escolhas está em
[`DECISIONS.md`](DECISIONS.md); a evidência externa, em
[`research/cmdit-improvements.md`](research/cmdit-improvements.md). Este
documento é a fonte canônica de “como funciona” e “o que precisa ser verdade”.

- Repositório canônico: `https://github.com/alexlivre/cmdit` (branch `main`).
- Estado analisado: árvore em `main` após `d6da238`, versão declarada `v0.4.3`
  (`internal/editor/editor.go:29`) — linha de base da análise.
- Data da análise: 2026-12-13.
- Status: contrato implementado na `v0.5.0`; os MUSTs de WS1–WS8 são
  verificados pela suíte (`go test ./... -race`) e pelos testes de aceite
  correspondentes. A árvore de referência citada nas seções seguintes é a da
  análise; os caminhos de linha podem ter mudado com a implementação.
- Escopo: oito workstreams (WS1–WS8).

## Contexto

### O que o produto é

Editor modeless, atalhos CUA, binário único, pensado para desktop e SSH.
Camadas: `cmd/cmdit` → `internal/tabs.SplitContainer` → `TabManager` →
`editor.Model` → `buffer`/`fileio`/`highlight`/`lsp`/`renderer`.

### O que foi verificado

- Código lido integralmente: `internal/editor` (todos os arquivos de produção),
  `internal/buffer`, `internal/fileio`, `internal/clipboard`, `internal/highlight`,
  `internal/lsp`, `internal/renderer`, `internal/tabs`, `internal/command`,
  `cmd/cmdit`, `Makefile`, workflows de CI/release, installers, README,
  CHANGELOG, BUG_REPORT, PLANO.
- Repositório publicado confirmado com `gh repo view alexlivre/cmdit` (público,
  `main`).
- Dependências e licenças conferidas nas fontes abertas: `x/ansi v0.11.6` (MIT) e
  `go-osc52/v2 v2.0.1` (MIT) — ver `research/cmdit-improvements.md` R1–R3.

### Limites da análise

- A análise arquitetural não executou o código do projeto. A implementação da
  `v0.5.0` executou `go build ./...`, `go vet ./...` e `go test ./... -race`;
  a cobertura real por pacote está registrada no `CHANGELOG.md` da release.
- Comportamento real de OSC52 nos terminais listados; o desenho tolera terminais
  que ignoram a sequência.

## Arquitetura

Composição em tempo de execução, de cima para baixo:

```text
SplitContainer
├── left:  TabManager
│          └── tabs: editor.Model   (1 por aba)
└── right: TabManager | nil         (nil = pane única)
           └── tabs: editor.Model
```

O mapa de pacotes e responsabilidades está na tabela de arquitetura do
[README](../README.md). O fluxo de uma tecla, do save, do clipboard e do LSP
está em “Fluxo de dados alvo”.

Regras estruturais:

- um `editor.Model` por aba; nenhum estado de documento é compartilhado entre
  abas;
- apenas o container conhece o tamanho do terminal e o distribui a cada nova aba
  ou painel;
- construção de modelo não inicia processo: o LSP é um comando assíncrono;
- o `buffer` é a única fonte do texto; a view não muta estado.

## Objetivo e escopo

O editor tem funcionalidades amplas, mas falha em três classes de problema que
afetam uso diário e confiança nos dados:

| # | Classe | Evidência |
|---|--------|-----------|
| 1 | Renderização compõe e fatia texto **já estilizado** com índices de byte/runa | `view.go:110-127`, `view.go:473-515`, `view.go:530-551` |
| 2 | Edição não trata seleção como substituível e perde a posição do cursor ao cruzar linhas | `keys.go:308-339`, `keys.go:344`, `keys.go:392-407`, `keys.go:443-453` |
| 3 | I/O não é durável nem preserva bytes (CRLF/BOM/atômico/binário) | `fileio.go:11-29`, `edge_test.go:11-27` |
| 4 | Custo por tecla é O(arquivo) | `buffer.go:135-178`, `editor.go:383-386`, `view.go:54` |
| 5 | Clipboard não conversa com o sistema | `clipboard.go:1-23`, `README.md:35` |
| 6 | LSP bloqueia a abertura, ignora URI, não para ao fechar aba e envia o arquivo a cada tecla | `lsp_integration.go:12-86`, `tabmanager.go:286-306` |
| 7 | Distribuição/documentação divergem do código (module path, CI, versão, código morto) | `go.mod:1`, `ci.yml:16`, `editor.go:29`, `state.go`, `interfaces.go`, `palette.go` |

### Fora de escopo

Itens explicitamente excluídos (non-goals):

- Rope/piece table, treesitter, autocomplete/definição via LSP.
- Sistema de plugins; clipboard nativo via CGo; leitura de clipboard por OSC52.
- LSP incremental (posições UTF-16) nesta fase; suporte a novos servidores LSP.
- Redesign visual, novos temas, internacionalização, múltiplas janelas.
- Reescrever o modelo Bubble Tea (permanece v1.3.10 nesta fase).
- Gestos de mouse além de clique, arraste e Shift+clique (duplo/triplo clique).
- Restauração de sessão/crash recovery e histórico de undo entre execuções.

## Contrato

Cada workstream é entregável de forma independente na ordem em que aparece.
`MUST` é obrigatório; violação = parar e escalar.

### WS1 — Renderização (prioridade 0)

**Objetivo:** toda composição visual (sintaxe, seleção, busca, indent guides,
tab, wrap, scroll horizontal, largura) é feita em dados estruturados e medida em
células; nenhum texto contendo ANSI é fatiado, medido por `len` ou indexado.

**MUST**

1. O pacote `internal/render` define o modelo de linha estilizada e é a única
   porta para montar/medir/cortar linhas na view.
2. Overlays de seleção e busca são aplicados em **índices de runa do buffer**,
   antes de qualquer sequência ANSI.
3. Janela horizontal, truncamento e preenchimento são cell-aware. Sobre texto já
   renderizado (com ANSI), só `charmbracelet/x/ansi` (`Cut`, `TruncateLeft`,
   `Truncate`, `StringWidth`); sobre spans, nenhuma sequência ANSI existe ainda.
   Em qualquer caminho é proibido `s[i:]`, `s[:n]`, `len(s)` ou `[]rune(s)[i:j]`
   sobre texto que possa conter ANSI.
4. Largura de célula considera caracteres largos (CJK/emoji): uma runa larga nunca
   é dividida entre duas colunas; se não couber, a coluna é preenchida com espaço.
5. Tabs são expandidos na renderização até o próximo múltiplo de 4 (tab stop 4);
   o texto no buffer não muda. Cursor, seleção e busca continuam em índices de
   runa; viewport e mouse usam colunas de exibição.
6. Indent guides **substituem** o espaço na coluna 4, 8, 12… dentro da indentação
   inicial (nunca inserem caractere, nunca deslocam o texto).
7. Word wrap opera em células, preservando a semântica atual de quebra após o
   espaço (`wrap_test.go:32-56`). Cada linha visual é um recorte ANSI-safe da
   linha estilizada.
8. Com wrap ligado, o cursor nunca fica fora da tela: o viewport mantém, além da
   linha inicial, o deslocamento de sub-linha (`scrollSubRow`) da primeira linha
   visível; ao mover o cursor em uma linha que quebra, o deslocamento é ajustado
   para a linha visual do cursor. Linhas mais altas que o viewport são recortadas
   no fim do conteúdo.
9. Runes de controle C0 no conteúdo (exceto `\n` e `\t`, tratados
   estruturalmente) são desenhados em notação caret: byte `0x00`–`0x1F` vira
   `^@`–`^_` (`ESC` = `^[`) e `0x7F` vira `^?`; `ESC` nunca chega ao terminal a
   partir do buffer.
10. A renderização de um frame é proporcional às linhas visíveis e à largura do
    viewport; `buf.String()` e `buf.Lines()` são proibidos no caminho de render.
11. Tokenização de sintaxe é memorizada por linha e invalidada quando o texto, a
    linguagem ou o tema muda; uma tecla não re-tokeniza linhas visíveis inalteradas.
12. Chrome da UI (tab bar e status bar) é medido e truncado em células com
    `x/ansi`; nenhuma composição usa `len` sobre texto estilizado. A tab bar
    trunca nomes com `…`, mantém a aba ativa sempre visível e indica abas
    excedentes com `+N`.
13. A status bar ocupa exatamente uma linha. Os campos seguem prioridade fixa
    (arquivo, modificado, posição, linguagem, cursores, diagnósticos, flags,
    dicas); quando falta largura, remove da direita para a esquerda. Mensagem de
    erro substitui o segmento de dicas na mesma linha, sem criar linha extra.

**Interfaces (assinaturas; corpo é do implementador)**

```go
package render

// Span é um trecho de texto plano com um estilo.
type Span struct {
    Text  string
    Style lipgloss.Style
}

// Line é uma linha estilizada; spans são contíguos, em ordem, sem ANSI.
// Os índices de runa de Build/Restyle são os do texto do buffer (antes de tabs).
type Line struct{ /* campos privados */ }

// Build compõe a linha a partir do texto do buffer (pode conter '\t') e dos
// segmentos de sintaxe, que devem cobrir o texto exatamente, em ordem. Se não
// cobrirem, Build usa um único span sem estilo com o texto inteiro.
func Build(raw string, segs []Span) Line

// Restyle aplica st às colunas de runa [start,end) do texto do buffer — usado
// por seleção e busca. Não altera o texto.
func (l *Line) Restyle(start, end int, st lipgloss.Style)

// Expand expande '\t' até o próximo múltiplo de tabWidth e, quando guides for
// verdadeiro, substitui por '│' o espaço nas colunas 4, 8, 12… dentro da
// indentação inicial. Preserva estilos e não desloca o texto.
func (l *Line) Expand(tabWidth int, guides bool)

// Width devolve a largura em células da linha já expandida.
func (l Line) Width() int

// RenderWindow devolve uma string com ANSI válido cobrindo exatamente
// (right-left) células: pula [0,left), emite [left,right) e preenche o resto
// com espaços. left/right estão em células.
func (l Line) RenderWindow(left, right int) string

// DisplayCell converte um índice de runa do texto do buffer em coluna de
// exibição, considerando tab stop — usado pelo cursor.
func DisplayCell(raw string, runeIndex, tabWidth int) int

// RuneIndexAt devolve o índice de runa (no texto do buffer) cuja coluna de
// exibição contém cell — usado pelo mouse.
func RuneIndexAt(raw string, cell, tabWidth int) int

// Wrap devolve os intervalos de células de cada linha visual para a largura,
// sem quebrar runa larga e preservando a semântica de quebra após o espaço.
func Wrap(expanded string, width int) [][2]int

// renderer.Viewport (adições)
func (v *Viewport) ScrollSubRow() int
func (v *Viewport) SetScrollSubRow(n int) // 0 <= n < linhas visuais da linha atual
```

**Regras de composição (ordem fixa)**

1. Segmentos de sintaxe sobre o texto do buffer (com tabs), com `Build`.
2. `Restyle` da seleção, depois dos matches de busca (índices de runa do
   buffer); o match atual usa estilo distinto e tem precedência sobre os demais.
3. `Expand` (tab stop 4 + indent guides), preservando a largura em células.
4. Cálculo de linhas visuais (`Wrap` quando ligado; senão uma única faixa).
5. `RenderWindow` por linha visual, com `left/right` deslocados por `scrollX`.
6. Preenchimento até a largura do conteúdo e composição com número de linha.

**Aceite**

- Busca sobre linha com sintaxe: o intervalo destacado corresponde exatamente ao
  texto procurado (comparável por `ansi.Strip` do recorte e por estilo).
- Seleção + sintaxe + busca coexistem; `ansi.StringWidth` do resultado é igual à
  largura pedida; nenhuma sequência ANSI truncada.
- Linha com CJK/emoji e `scrollX` > 0 mantém alinhamento e não parte runa.
- `WordWrap` ligado mantém a largura de cada linha visual e o texto total.
- Com wrap ligado, levar o cursor ao fim de uma linha que ocupa mais que o
  viewport mantém o cursor visível (`scrollSubRow` ajustado); o excedente é
  recortado no fim do conteúdo.
- Arquivo contendo `\x1b[31m` renderiza sem emitir `ESC` (verificável por
  `ansi.Strip`/inspeção) e sem panic.
- Uma tecla em arquivo de 100k linhas não reconstrói o arquivo nem re-tokeniza
  linhas inalteradas (revisão de código + benchmark registrado).
- Tab bar com 6 abas em 80 células: aba ativa visível, nomes truncados com `…`,
  excedente indicado por `+N`; a barra tem exatamente 80 células.
- Status bar em 40 células: mantém arquivo e posição, remove dicas e flags;
  erro aparece na mesma linha (altura total não muda).

### WS2 — Semântica de edição (prioridade 0)

**Objetivo:** seleção, quebra/ junção de linha, paste multi-cursor e undo
obedecem ao comportamento de um editor CUA, com invariantes testáveis.

**MUST**

1. Com seleção ativa, qualquer ação que produza texto (runa, `Enter`, `Tab`,
   auto-close, paste) **substitui** a seleção; a substituição inteira é uma única
   unidade de undo.
2. `Backspace` e `Delete` com seleção apagam a seleção (uma unidade de undo) e
   não o caractere vizinho; o intervalo usado é sempre o início normalizado
   (menor índice), qualquer que seja a direção da seleção.
3. `Copiar` não altera a seleção; `Recortar` apaga a seleção e a limpa.
4. `Backspace` no início da linha (coluna 0, posição > 0) remove o `\n` anterior
   e posiciona o cursor no fim da linha anterior.
5. `Delete` no fim da linha remove o `\n` seguinte e mantém o cursor na mesma
   coluna da linha atual.
6. Paste insere em todos os cursores ativos (primário + extras), em uma única
   unidade de undo; a ordem relativa dos cursores é preservada.
7. Undo/redo restauram o texto e colocam o cursor na posição da operação
   desfeita/refeita; em operação composta, o cursor vai para o menor `Pos` do
   bloco. Seleção e cursores extras são limpos. A operação composta é atômica: um
   `Ctrl+Z` desfaz todas as partes.
8. Format-on-save aplica o texto formatado como **uma operação desfazível** e
   grava o arquivo uma única vez; o histórico anterior é preservado. O formatador
   externo tem timeout de 2 s; timeout ou erro mantém o texto atual e grava o
   original (nenhuma escrita parcial).
9. Após qualquer `Update`, vale o invariante
   `buf.GapPosition() == buf.Index(cursor.Line, cursor.Col)`,
   `0 <= cursor.Line < buf.LineCount()` e
   `0 <= cursor.Col <= len(buf.Line(cursor.Line))` (runas).
10. `modified` reflete “conteúdo difere do último save”, não “houve alguma
    operação”: desfazer até o ponto salvo limpa a flag; refazer além dele suja de
    novo. Save com sucesso marca o ponto; falha de save mantém verdadeiro e mostra
    erro na status bar.
11. Operações que não alteram texto (navegação, abrir paleta) não alteram
    `modified` nem o histórico de undo.
12. Digitação e backspace consecutivos coalescem em uma única unidade de undo:
    inserts de uma runa em posições contíguas formam um bloco de até 200 runas;
    backspaces consecutivos idem, parando ao cruzar `\n`. Enter, Tab, paste,
    auto-close, multi-cursor, navegação, save ou qualquer outra ação fecham o
    bloco atual.
13. `Shift`+setas, `Shift`+`Home`/`End` e `Shift`+clique estendem a seleção a
    partir de uma âncora (o ponto onde a seleção começou). Iniciar seleção por
    teclado limpa cursores extras; a seleção continua sendo uma única faixa.

**Interfaces**

```go
// buffer.Buffer (adições; ver WS3 para o índice de linhas)
func (b *Buffer) Index(line, col int) int
func (b *Buffer) Line(i int) string
func (b *Buffer) LineStart(i int) int
func (b *Buffer) LineCount() int

// editor: helpers de edição (assinaturas; sem corpo neste documento)
func (m *Model) replaceSelection(text string) // usado por runa/Enter/Tab/paste
func (m *Model) deleteSelection()             // já existe; passa a ser única unidade
func (m *Model) insertAtAllCursors(text string)
func (m *Model) joinWithPreviousLine()
func (m *Model) joinWithNextLine()
```

**Aceite**

- Teste aleatório (≥ 5.000 sequências de runas, Enter, Tab, Backspace, Delete,
  paste, undo, redo) mantém os invariantes do item 9 após cada passo e termina com
  `undo` até o início igual ao texto original.
- Digitar sobre seleção de 3 linhas substitui exatamente o intervalo e um único
  `Ctrl+Z` restaura texto e cursor.
- Seleção feita de baixo para cima, apagada e desfeita, restaura o mesmo texto e a
  mesma posição (início normalizado).
- `Ctrl+C` mantém a seleção ativa; `Ctrl+X` a remove.
- Editar, salvar, editar e desfazer a última edição deixa `modified == false`
  (ponto de save); refazer volta a `true`.
- Digitar `hello` e um único `Ctrl+Z` remove as cinco letras; três backspaces
  consecutivos desfazem em um único `Ctrl+Z`; navegar no meio fecha o bloco.
- `Shift+Right` três vezes seleciona três runas; digitar substitui a seleção;
  `Shift+Left` reduz a seleção sem apagar; `Shift+clique` estende até o clique.
- Formatador que não responde em 2 s não bloqueia o save: o original é gravado e
  o texto permanece desformatado.
- `Backspace`/`Delete` cruzando linha ajustam cursor conforme itens 3–4 em texto
  multibyte.
- Paste com 3 cursores insere 3 vezes e um `Ctrl+Z` remove as 3 inserções.
- Arquivo `gofmt`-formável + format-on-save: um `Ctrl+S` grava uma vez, o
  resultado é formatado e `Ctrl+Z` volta ao texto anterior (buffer sujo).

### WS3 — Buffer, I/O e persistência (prioridade 1)

**Objetivo:** abrir/editar/salvar é seguro e previsível, com custo por tecla
independente do tamanho do arquivo.

**MUST**

1. `Buffer` mantém um índice de inícios de linha atualizado em toda mutação.
   `LineStart` e `LineCount` são O(1); `Line(i)` é O(linha); `LineCol(index)` e
   `Index(line,col)` não varrem o arquivo inteiro.
2. Invariantes do índice, válidos após qualquer sequência de `Insert`,
   `Backspace`, `DeleteForward`, `InsertString`:
   `starts[0] == 0`;
   `starts[i+1] == starts[i] + runeCount(Line(i)) + 1` para `i+1 < LineCount`;
   `LineCount == len(starts)`; `LineStart(0) == 0`;
   `LineStart(LineCount()) == Len()`.
3. `Lines()` e `String()` continuam existindo para compatibilidade, mas são
   documentados como O(arquivo) e proibidos no caminho de render.
4. `fileio` lê metadados e devolve buffer em LF: BOM UTF-8 é removido e
   memorizado; EOL detectado (CRLF se o primeiro `\n` for precedido por `\r`;
   LF caso contrário); `\r` nunca entra no buffer. Arquivo com EOL misto é
   normalizado para o detectado e salvo com ele (documentado em `Meta`).
5. Arquivo com byte NUL nos primeiros 8.000 bytes ou UTF-8 inválido em qualquer
   ponto do arquivo é recusado com `fileio.ErrBinary`; nada é aberto e a UI mostra
   erro. Falha de leitura por qualquer outro motivo (permissão, caminho) mantém o
   buffer atual e mostra erro na status bar; nada é aberto silenciosamente.
6. Save grava em arquivo temporário no mesmo diretório, aplica a permissão do
   arquivo original (ou `0644` se novo), sincroniza, fecha e renomeia sobre o
   destino; em erro antes do rename, o temporário é removido e o original fica
   intacto. Presença/ausência de `\n` final é preservada.
7. Save reconstrói EOL e BOM memorizados; arquivo CRLF continua CRLF, LF continua
   LF, BOM continua BOM (ou ausente).
8. Antes de sobrescrever, `os.Stat` é comparado aos campos `ModTime`/`Size` do
   `Meta` gravados na última leitura/escrita. Divergência retorna
   `fileio.ErrFileChangedExternally` e a UI pede confirmação de sobrescrita
   (`[Y] Overwrite / [N] Cancel`); sem confirmação, nada é escrito e o buffer
   continua sujo. Arquivo inexistente desde a leitura conta como mudança externa.
   A resolução do timestamp é a do sistema de arquivos; mudança externa no mesmo
   instante e com o mesmo tamanho pode não ser detectada (risco aceito).
9. Autosave nunca sobrescreve arquivo alterado externamente: ele pula a escrita,
   mantém o buffer sujo e avisa na status bar (sem diálogo).
10. `~/.cmdit/recent.json` passa a ser JSON `{"version":1,"files":[…]}` com no
    máximo 10 entradas; leitura aceita o formato legado (linhas), descarta entradas
    vazias ou inválidas e grava com permissão `0600` de forma atômica.
11. `~/.cmdit` é criado com `0700`; `config.json`, `recent.json` e `cmdit.log` com
    `0600`.
12. Save As: erro de escrita mantém o prompt aberto, mostra a mensagem e não
    altera o `filename` atual até o sucesso.
13. Save As para um caminho que já existe pede confirmação
    (`[Y] Overwrite / [N] Cancel`); sem confirmação, mantém o prompt e não toca
    no arquivo existente.

**Interfaces**

```go
package fileio

type EOL string

const (
    LF   EOL = "\n"
    CRLF EOL = "\r\n"
)

type Meta struct {
    EOL     EOL
    BOM     bool
    Mode    os.FileMode
    ModTime time.Time
    Size    int64
}

type Document struct {
    Buffer *buffer.Buffer
    Meta   Meta
}

type SaveOptions struct {
    OverwriteExternal bool
}

var ErrBinary                = errors.New("fileio: binary or invalid UTF-8 content")
var ErrFileChangedExternally = errors.New("fileio: file changed on disk")

func LoadDocument(path string) (*Document, error)
func SaveDocument(path string, buf *buffer.Buffer, meta Meta, opts SaveOptions) (Meta, error)
```

**Aceite**

- Round-trip CRLF, LF e BOM: bytes lidos == bytes gravados quando não há edição.
- Arquivo sem `\n` final continua sem; arquivo com continua com.
- Arquivo com NUL retorna `ErrBinary` e não é carregado.
- Arquivo inexistente ou sem permissão: erro na status bar, buffer atual intacto.
- Escrita em diretório somente-leitura devolve erro visível na status bar e o
  arquivo original permanece.
- Save As com caminho inválido mantém o prompt e o `filename` anterior.
- Save As para arquivo existente: `N` mantém prompt e arquivo intacto; `Y`
  sobrescreve com o conteúdo do buffer.
- Alterar o arquivo fora do editor e salvar devolve `ErrFileChangedExternally`;
  confirmar sobrescreve; cancelar mantém o buffer sujo; autosave pula e avisa.
- Permissões: arquivo existente mantém modo; novo arquivo `0644`; `~/.cmdit/*`
  conforme item 11.
- `TestBinaryFileDetection` (`edge_test.go:11`) passa a afirmar o erro, não apenas
  registrar log.
- Benchmarks: `LineStart` e `LineCount` com 1k e 100k linhas na mesma ordem de
  grandeza; `BenchmarkRenderLargeFile` sem alocar o arquivo por frame.

### WS4 — Clipboard com OSC52 (prioridade 1)

**Objetivo:** `Ctrl+C`/`Ctrl+X` publicam no clipboard do sistema quando o
terminal suporta; `Ctrl+V` continua usando o clipboard interno.

**MUST**

1. O clipboard interno permanece a fonte do paste.
2. Após `copy`/`cut`, o editor publica o texto copiado via OSC52 em `stderr`,
   somente se `stderr` for terminal e `osc52_enabled` for verdadeiro (padrão:
   verdadeiro).
3. Texto acima de `osc52_max_bytes` (padrão `65536`) não é publicado; a status bar
   informa “copied internally (exceeds OSC52 limit)”. O clipboard interno recebe
   o texto integral.
4. Nenhuma leitura/consulta de clipboard é feita via OSC52.
5. A sequência não deve alterar o frame renderizado nem mover o cursor; falha de
   escrita é ignorada após registrar no log (cópia interna continua).
6. `config.json` aceita `osc52_enabled` (bool) e `osc52_max_bytes` (int); valores
   ausentes usam os padrões.
7. Copiar/recortar usam a seleção única ou, sem seleção, a linha do cursor
   primário; cursores extras não participam da cópia.

**Interfaces**

```go
package clipboard

// Publisher publica texto no clipboard do terminal.
type Publisher interface {
    Publish(text string) error
}

type OSC52Publisher struct{ /* MaxBytes int; W io.Writer */ }
func (p OSC52Publisher) Publish(text string) error
```

**Aceite**

- Copiar "olá" emite sequência OSC52 válida (base64 de `olá`) e o clipboard
  interno contém `olá`.
- Texto acima do cap: nenhuma sequência, mensagem na status bar, clipboard
  interno completo.
- `osc52_enabled=false`: nenhuma sequência.
- `stderr` não-terminal (redirecionado): nenhuma sequência, sem erro.

### WS5 — LSP: ciclo de vida, foco e custo (prioridade 2)

**Objetivo:** diagnóstico correto por arquivo, abertura sem bloqueio e nenhum
processo/goroutine órfão.

**MUST**

1. A abertura de arquivo não bloqueia na inicialização do servidor: o start é um
   `tea.Cmd`; a UI aparece imediatamente.
2. Diagnósticos só são aceitos quando o URI notificado corresponde ao arquivo do
   editor (comparação normalizada; case-insensitive no Windows). Diagnósticos de
   outro arquivo são ignorados.
3. `didChange` é coalescido: no máximo um envio por janela de 120 ms, sempre com
   o texto final e versão crescente; texto idêntico ao último enviado não gera
   envio.
4. Fechar a aba/encerrar o programa chama `Shutdown` do cliente: `didClose`,
   shutdown, fechamento de pipes, kill do processo e espera do `readLoop` (limite
   de 2 s). Nenhuma goroutine ou processo do servidor sobrevive ao fechamento.
5. Se o servidor morrer, diagnósticos são limpos e a status bar deixa de exibir
   contagens obsoletas.
6. `config.json` aceita `lsp_enabled` (padrão verdadeiro); falso desliga o start e
   o envio.

**Interfaces**

```go
// editor
func (m *Model) StartLSPCmd() tea.Cmd   // assíncrono; nil quando desligado/sem servidor
func (m *Model) Shutdown()              // fecha LSP; idempotente

// tabs.TabManager
func (tm *TabManager) Shutdown()        // chama Shutdown em todas as abas
```

**Aceite**

- Abrir `.go` com `gopls` instalado não atrasa o primeiro frame.
- Duas abas `.go`: diagnósticos de uma não aparecem na outra.
- Fechar aba `.go` não deixa processo `gopls` filho (verificável por contagem de
  processos/saída do teste com servidor falso).
- Rajada de 50 teclas gera no máximo 1 envio por 120 ms.
- `lsp_enabled=false` não inicia processo.

### WS6 — CLI, versão, containers e CI (prioridade 1)

**Objetivo:** o binário se identifica, abre vários arquivos, novas abas/painéis
nascem com o tamanho correto e o pipeline volta a ser sinal confiável.

**MUST**

1. `cmdit --version` imprime `cmdit <version>` e sai 0; `cmdit -h|--help` imprime
   uso (flags, exemplos, atalhos essenciais) e sai 0; flag desconhecida imprime
   uso em `stderr` e sai 2.
2. `cmdit arq1 arq2 …` abre uma aba por arquivo, na ordem, com a primeira ativa;
   argumentos repetidos abrem abas independentes. Arquivo inexistente abre um
   buffer vazio com aquele caminho (salvar cria o arquivo). Zero argumentos abre
   a welcome screen.
3. A versão vem do build (`main.version`, padrão `"dev"`) e é injetada no release
   com `-ldflags "-X main.version=<tag>"`; `editor.Version` deixa de existir.
4. Nova aba recebe o `WindowSizeMsg` corrente; novo painel de split também.
   Após `Ctrl+T` ou `Ctrl+\`, a área de conteúdo tem exatamente a altura/largura
   corretas sem precisar redimensionar o terminal.
5. Autosave é agendado **uma vez** pelo `SplitContainer`, que chama
   `AutoSaveAll()` em cada `TabManager`; cada um salva suas abas sujas (ver D4),
   respeitando `auto_save_enabled`, `filename != ""`, modo normal e `modified`.
6. Sair (`Ctrl+Q`) com qualquer aba suja pede confirmação global:
   `[S] Save All / [D] Discard / [C] Cancel`. Save All salva todas; se qualquer
   save falhar, não sai. Sair ou fechar a última aba chama `Shutdown()` de todas
   as abas (LSP) e grava `recent.json` uma vez.
7. Welcome screen: `1`–`5` abrem o recente correspondente; `Enter` cria buffer
   vazio em `ModeNormal`; digitar continua criando buffer novo.
8. CI: todos os jobs usam `go-version-file: go.mod`; `-race` em Ubuntu; gates de
   `gofmt -l` (vazio), `go vet ./...` e `go build ./...`. Release injeta a versão
   do tag e publica os 6 binários + checksums.
9. Código morto removido: `internal/editor/state.go`,
   `internal/editor/interfaces.go`, `PaletteModel`/`Execute`, `safeRun`; o editor
   usa `command.Registry` para registrar e filtrar ações (sem lista duplicada), e
   `Registry.Filter` passa a comparar com `strings.ToLower`/`strings.Contains`
   (Unicode), preservando o comportamento atual do filtro do editor.
10. `main` instala recuperação de panic: registra stack em `~/.cmdit/cmdit.log`,
    imprime mensagem amigável com `https://github.com/alexlivre/cmdit/issues` e
    sai 1.
11. File picker inclui `../` como primeira entrada quando o diretório atual não é
    a raiz do volume; `Enter` sobe um nível. Diretórios continuam listados antes
    dos arquivos, ambos em ordem alfabética.
12. O module path é `github.com/alexlivre/cmdit` em `go.mod` e em todos os
    imports; README e installers usam exatamente esse path (D8).
13. Keybindings customizados só se aplicam a combinações com `ctrl`, `alt` ou
    teclas de função; entrada com runa simples é ignorada e logada, para não
    interceptar a digitação.
14. `install.ps1` detecta a arquitetura (`PROCESSOR_ARCHITECTURE`:
    `ARM64`/`AMD64`/`x86`) e baixa o binário correspondente; arquitetura sem
    release falha com mensagem clara. `install.sh` cobre `amd64` e `arm64`.

**Interfaces**

```go
// cmd/cmdit
var version = "dev" // -ldflags -X main.version=...

// editor
func SetBuildVersion(v string)
func LogPanic(r any)

// tabs
func NewWithOptions(files []string) *SplitContainer
func (tm *TabManager) AutoSaveAll()
```

**Aceite**

- `go run ./cmd/cmdit --version` imprime `cmdit dev`; build com
  `-ldflags "-X main.version=v0.5.0"` imprime `cmdit v0.5.0`.
- `--help` lista flags e exemplos; `--bogus` sai 2 com uso em stderr.
- Abrir 3 arquivos cria 3 abas; `Ctrl+T` em terminal 100×30 mostra conteúdo com
  28 linhas (30 − tab bar − status) e largura 100.
- `Ctrl+\` divide e ambos os painéis respeitam o tamanho.
- Abrir o picker em `C:\code\proj` mostra `../` primeiro; `Enter` sobe para
  `C:\code`; na raiz do volume a entrada não aparece.
- Três abas sujas e um tick de autosave salvam as três.
- Três abas sujas + `Ctrl+Q`: `C` não sai; `S` salva as três e sai; falha de uma
  mantém o editor aberto com erro.
- `keybindings` com `"s": "file.save"` não intercepta a digitação; `"alt+s"`
  executa a ação.
- `install.ps1` com `PROCESSOR_ARCHITECTURE=ARM64` monta a URL
  `cmdit-windows-arm64.exe`; arquitetura desconhecida termina com erro.
- Fechar aba `.go` encerra o LSP (WS5.4).
- Uma busca pelo module path antigo (`alexb`) não retorna nada; `go build ./...`
  passa.
- CI verde em Ubuntu, Windows e macOS com a versão do `go.mod`.

### WS7 — Documentação verdadeira (prioridade 1)

**MUST**

1. `README.md` é entrada: instalação (`go install` com o path correto), uso,
   tabela de atalhos conferida contra o código, features que existem, non-goals,
   links para `docs/design.md`, `docs/DECISIONS.md` e
   `docs/research/cmdit-improvements.md`.
2. README não afirma contagem de testes, cobertura ou “line cache” sem comando que
   reproduza; a seção de testes mostra o comando e como ler o resultado.
3. `docs/design.md` é canônico para “como funciona”; a seção de arquitetura do
   README passa a resumir e linkar, sem duplicar. `CHEATSHEET.md` é canônico para
   a lista completa de atalhos; o README mantém apenas os essenciais e linka o
   cheatsheet.
4. `AGENTS.md` não existe neste repositório; se for criado, o conteúdo pertence ao
   `Build` (este spec não o escreve).
5. Arquivos históricos na raiz (`PLANO.md`, `PLANO_RENAME.md`, `BUG_REPORT.md`)
   são movidos para `docs/history/` (não apagados) e deixam de ser fonte de
   verdade; `docs/superpowers/` permanece como arquivo. A movimentação é feita
   pelo `Build` (fora do allowlist do arquiteto).
6. `docs/README.md` é o índice de documentação: lista canônicos, entrada e
   histórico (marcado como não normativo), e é linkado pelo README raiz.

**Aceite**

- Nenhuma instrução do README falha por caminho/atalho inexistente.
- Todo link relativo dos docs resolve.
- `docs/README.md` linka todos os docs; históricos aparecem sob “Histórico” e
  não são citados como contrato.
- `docs_health`/`validate_doc` sem `error` (avisos revisados).

### WS8 — Busca e navegação (prioridade 1)

**Objetivo:** busca previsível (sem efeito colateral ao digitar), navegação de
matches e margem de scroll confortável.

**MUST**

1. `ModeSearch`/`ModeReplace` têm foco explícito no campo (`find` ou `replace`);
   `Tab` alterna o foco e a barra indica visualmente o campo focado.
2. A busca é ao vivo a cada edição do campo, case-insensitive, sobre um índice de
   runas em cache (`searchIndex`), invalidado em toda mutação. Nenhuma cópia do
   buffer por tecla. Em buffers acima de 1.000.000 de runas, a busca ao vivo é
   desligada: ela roda em `Enter`/`Tab`/`Up`/`Down` e a barra mostra
   “Enter to search”.
3. `Up`/`Down` navegam para o match anterior/seguinte com wrap-around e rolam até
   ele; `Enter` no campo `find` vai para o próximo match.
4. `Enter` no campo `replace` substitui o match atual (uma unidade de undo) e
   avança para o próximo. `Esc` fecha a busca e limpa matches e foco.
5. “Replace All” é a ação de palette `search.replace-all`; substitui todas as
   ocorrências em uma única unidade composta de undo. Sem atalho de teclado nesta
   fase.
6. Scrolloff de 2 linhas (ou `altura/4`, o menor) ao mover o cursor na vertical,
   navegar matches, usar Go to Line e `PageUp`/`PageDown`; não se aplica quando o
   arquivo cabe na viewport.
7. Busca não altera `modified`; substituições alteram. Após substituir, os
   matches são recalculados e o match atual é preservado quando possível.
8. Sem regex nesta fase.

**Interfaces**

```go
type SearchFocus int

const (
    SearchFocusFind SearchFocus = iota
    SearchFocusReplace
)

// editor
func (m *Model) invalidateSearchIndex() // chamado em toda mutação do buffer
func (m *Model) ensureSearchIndex()     // constrói o cache sob demanda
func (m *Model) searchNext(dir int)     // +1 / -1, com wrap-around
func (m *Model) replaceAll()            // uma unidade composta de undo
```

**Aceite**

- Digitar `func` em arquivo de 100k linhas atualiza matches sem copiar o buffer
  por tecla (revisão de código + benchmark registrado).
- `Up`/`Down` percorrem matches e dão wrap; `Enter` no replace troca um match e
  um `Ctrl+Z` restaura.
- “Replace All” com 3 ocorrências é desfeito por um único `Ctrl+Z`.
- Arquivo acima de 1M de runas: digitar não busca; `Enter` busca e mostra o
  aviso antes.
- Cursor mantém 2 linhas de margem quando o arquivo é maior que a viewport.

## Formatos persistidos

### `~/.cmdit/config.json`

```json
{
  "auto_close_enabled": true,
  "vim_mode": false,
  "format_on_save": false,
  "word_wrap": false,
  "auto_save_enabled": true,
  "theme": "dark",
  "keybindings": {},
  "osc52_enabled": true,
  "osc52_max_bytes": 65536,
  "lsp_enabled": true
}
```

- Campos desconhecidos são ignorados; ausentes usam o padrão de
  `DefaultConfig()`.
- JSON inválido → `DefaultConfig()` e erro logado; o editor continua.

### `~/.cmdit/recent.json`

```json
{
  "version": 1,
  "files": [
    {"path": "C:\\code\\proj\\main.go", "opened_at": "2026-12-13T12:00:00Z"}
  ]
}
```

- Máximo 10 entradas, mais recente primeiro, caminhos absolutos.
- Formato legado (linhas) é aceito na leitura; a próxima escrita usa o JSON.

### `~/.cmdit/cmdit.log`

- Append, `0600`, linhas com timestamp, contexto e stack em caso de panic.

## Fluxo de dados alvo

**Tecla → tela:** `SplitContainer` → `TabManager` (tamanho/abas) → `editor.Update`
→ mutação no `buffer` (índice de linhas atualizado) → `editor.View` monta, por
linha visível: segmentos de sintaxe (cache) sobre o texto do buffer → seleção e
busca em índices de runa → `render.Line.Expand` (tabs e guias) → faixas de wrap →
`RenderWindow` → composição com números de linha e status.

**Save:** `editor.save()` → se `FormatOnSave`, formata em memória como operação
desfazível → `fileio.SaveDocument` (temp + rename, EOL/BOM/modo, checagem de
stamp) → `modified=false` ou erro na status bar.

**Clipboard:** `copy/cut` → clipboard interno → `OSC52Publisher.Publish` (cap,
terminal) → `stderr`.

**LSP:** abertura → `StartLSPCmd` (assíncrono) → initialize + didOpen →
mudanças → debounce 120 ms → didChange(full) → diagnósticos filtrados por URI →
status bar. Fechamento → `Shutdown`.

## Alternativas e trade-offs

As alternativas completas, com motivo de rejeição e consequências, estão em
[`DECISIONS.md`](DECISIONS.md). Resumo:

| Tema | Escolhida | Rejeitadas |
|---|---|---|
| Render | spans + `x/ansi` | corrigir índices sobre string ANSI; buffer de células por runa |
| Texto | gap buffer + índice de linhas | rope/piece table; cache de linhas no editor |
| Save | temporário + rename | escrita direta; normalizar sempre para LF |
| Clipboard | interno + OSC52 de escrita | dependência nativa; leitura via OSC52 |
| LSP | full sync com debounce | incremental com posições UTF-16 |

## Segurança

- Conteúdo do buffer é dado, não instrução: C0/ESC nunca são emitidos como
  controle (WS1.9); binário com NUL não abre (WS3.5).
- Path de abertura é limpo (`filepath.Clean`) e o file picker navega apenas o que
  o usuário escolhe — não há sandbox; documentar no README.
- Rename permanece no mesmo diretório; validação atual de nome é mantida.
- Formatters são executados por `exec.Command` com argumentos fixos e stdin; sem
  shell.
- LSP usa binário do `PATH` (documentado como confiança no ambiente do usuário).
- OSC52 tem cap para não emitir sequência gigante; leitura nunca é usada.
- Arquivos de configuração/log com `0700`/`0600`.

## Compatibilidade, migração e rollback

| Mudança | Compatibilidade | Migração | Rollback |
|---|---|---|---|
| Render por spans | Interna | Nenhuma | Reverter commit |
| Índice de linhas | Interna | Nenhuma | Reverter commit |
| EOL/BOM/atômico | Arquivos de texto comuns | Automática na leitura | Reverter commit |
| Recusa de binário | Arquivos binários deixam de abrir | Mensagem de erro | Config não prevista; reverter |
| `recent.json` JSON | Lê formato legado | Reescreve no próximo save | Reverter commit |
| OSC52 ligado | Terminais sem suporte ignoram | Nenhuma | `osc52_enabled=false` |
| LSP assíncrono/debounce | Interna | Nenhuma | `lsp_enabled=false` |
| Module path | Nenhum import externo (`internal`) | Atualizar imports | Reverter commit |
| Versão por ldflags | Documentação | Build/release novos | Reverter commit |

Sem migração de dados do usuário além de `recent.json`, que é retrocompatível.

## Limites de implementação

Guardrails (violar = parar e escalar):

- Toolchain: a versão de `go.mod` (1.24.2); build com `CGO_ENABLED=0` em
  Windows, Linux e macOS.
- Dependências: nenhum módulo novo. Tornar diretas `charmbracelet/x/ansi v0.11.6`
  e `aymanbagabas/go-osc52/v2 v2.0.1` (já no grafo) é permitido; qualquer outra
  adição exige decisão registrada em `DECISIONS.md`.
- Sem rede em runtime: LSP e formatadores são processos locais.
- Formatos persistidos (`config.json`, `recent.json`) são contrato; mudança exige
  decisão.
- Sem telemetria, sem segredos, sem atribuição de IA em código/commit.
- Windows: testar rename/sobrescrita e caminhos com `\`; não depender de
  semântica POSIX.

Prontidão para execução:

- este documento não tem pergunta aberta que bloqueie a implementação;
- cada `MUST` tem critério de aceite verificável;
- o executor escolhe o **como** dentro das tecnologias decididas; mudança de
  contrato exige entrada em `DECISIONS.md` antes do código.

## Critérios de aceite globais

1. `gofmt -l .` vazio; `go vet ./...` limpo; `go build ./...` e
   `go test ./...` passando em Ubuntu, Windows e macOS, com `-race` no Ubuntu
   (mesma configuração do CI, WS6.8).
2. `go test ./... -cover` executado e o número real registrado no CHANGELOG da
   release (não no README como promessa).
3. Smoke manual: abrir arquivo UTF-8 com acentos, CJK e tabs; selecionar com
   mouse e Shift; buscar termo dentro de string; rolar na horizontal; ligar wrap;
   salvar CRLF; reabrir e comparar bytes; copiar e colar em outro aplicativo
   (OSC52); abrir 3 abas e fechar todas; abrir `.go` e fechar a aba (sem `gopls`
   órfão).
4. Nenhum requisito deste documento depende de código não descrito aqui; desvios
   exigem decisão registrada em `DECISIONS.md`.

## Riscos e foco de revisão

- **Render (alto):** toca todas as telas; revisar ordem de composição e um caso
  por overlay. Erro típico: medir string estilizada.
- **Índice de linhas (alto):** corrupção silenciosa se a invalidação falhar;
  revisar cada mutação de `buffer` e rodar os invariantes em teste aleatório.
- **Save atômico (médio):** comportamento de `rename` no Windows e preservação de
  modo; testar sobrescrita de arquivo existente e diretório somente-leitura.
- **OSC52 (baixo):** nunca deve afetar o frame; testar com `stderr` redirecionado.
- **LSP (médio):** concorrência entre debounce, shutdown e handlers; revisar
  fechamento de canais e `done`.
- **Escopo (médio):** oito workstreams; entregar em PRs independentes, WS1/WS2
  primeiro, sem misturar refatoração de render com mudança de I/O.

## Premissas e decisões fechadas

- A próxima release é `v0.5.0` (minor; não há API externa). O número final é o tag
  do release; o build injeta a versão por `-ldflags`.
- Bubble Tea v1.3.10 é mantido; migração para v2 é não-goal.
- Medição de largura usa `ansi.StringWidth` e a família de grafemas
  (`Cut`/`Truncate`/`TruncateLeft`); as variantes `*Wc` não são usadas.
- Vim mode não muda nesta fase: não há defeito verificado no código lido.
- Servidor LSP compartilhado por raiz de projeto é não-goal.
- Publicar `docs/` como site é não-goal.
- Nenhuma pergunta aberta bloqueia a implementação. Achado novo que contrarie
  este documento para a execução e exige decisão registrada antes de codar.

## Referências

- [`README.md`](README.md) — índice da documentação e ordem de leitura.
- [`DECISIONS.md`](DECISIONS.md) — decisões, alternativas e consequências.
- [`research/cmdit-improvements.md`](research/cmdit-improvements.md) — evidência
  externa (R1–R5), fontes abertas e lacunas.
