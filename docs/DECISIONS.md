# Decisões de arquitetura — cmdit

Registro do **porquê** das decisões do programa de melhorias, implementado na
`v0.5.0`. Como o editor funciona e qual é o contrato ficam em
[`design.md`](design.md); evidência externa fica em
[`research/cmdit-improvements.md`](research/cmdit-improvements.md).

## Produto

### D0 — Corrigir a base antes de crescer

**Contexto:** o editor já promete CUA, abas, splits, LSP e format-on-save
(`README.md`), mas as três classes de falha mais visíveis (render com sintaxe,
seleção/line-join e persistência) atingem a promessa central de “abrir, digitar,
sair sem perder trabalho”. Novas features (autocomplete, treesitter) aumentariam
a superfície sobre uma base instável.

**Alternativas:**

1. Priorizar features novas (autocomplete, treesitter). Aumenta o valor percebido
   e multiplica os caminhos quebrados.
2. Congelar features e só corrigir bugs pontuais. Não resolve a classe de bug de
   render/edição, que é estrutural.
3. **Escolhida:** um programa de oito workstreams com prioridade explícita —
   render (WS1) e edição (WS2) antes de I/O (WS3), clipboard (WS4), LSP (WS5),
   CLI/CI (WS6), documentação (WS7) e busca/navegação/chrome (WS8); non-goals
   declarados no design.

**Rationale:** entrega confiança primeiro, em PRs independentes, sem reescrever a
arquitetura (Bubble Tea + gap buffer permanecem).

**Consequências:** a próxima release é minor (`v0.5.0`), sem API externa
quebrada; a ordem vira dependência de planejamento.

**Fonte:** `docs/design.md` (Objetivo e escopo) e
`docs/research/cmdit-improvements.md`.

## Técnico

### D1 — Renderização por spans com medição em células; nunca fatiar ANSI

**Contexto:** a renderização atual monta texto estilizado e depois aplica
overlays sobre a string **já colorida** (`internal/editor/view.go:113-127`,
`internal/editor/view.go:473-515`), indexando bytes de sequências ANSI e
truncando por `len`. Busca, seleção, indent guides, scroll horizontal e wrap
produzem saída corrompida em qualquer linha com sintaxe destacada.

**Alternativas:**

1. Corrigir os índices mantendo strings ANSI. Não resolve: qualquer `len`,
   `s[i:]` ou `s[:n]` sobre texto estilizado volta a quebrar; é a mesma classe de
   bug.
2. Adotar um buffer de células por caractere (`[]Cell`). Simples de compor, mas
   caro em memória e lento para linhas longas.
3. **Escolhida:** modelo de spans (`Texto` + estilo) composto em nível de runa,
   com largura/corte/truncamento em células via `charmbracelet/x/ansi`, usando
   `StringWidth` e as variantes de grafema (`Cut`, `Truncate`, `TruncateLeft`).

**Rationale:** os overlays passam a operar em colunas de runa (unidade do
buffer), e a conversão para células acontece uma única vez, com funções que
ignoram ANSI e contam caracteres largos. `x/ansi v0.11.6` já está no grafo de
módulos (MIT; `StringWidth`, `Truncate`, `TruncateLeft`, `Cut`). Ver R1.

**Consequências:** novo pacote interno de render; `view.go` deixa de concatenar
estilos; testes passam a poder afirmar conteúdo/largura sem comparar ANSI; wrap
ganha deslocamento de sub-linha para manter o cursor visível. Custo: uma nova
camada e a migração de `applyIndentGuides`, `applySelectionToLine` e
`applySearchHighlight`.

**Fonte:** R1 (pkg.go.dev e código em `ansi/v0.11.6`).

### D2 — Índice de linhas dentro do buffer; sem rope nesta fase

**Contexto:** `Buffer.Lines()` monta o arquivo inteiro e o divide a cada frame
(`internal/buffer/buffer.go:135-150`, chamado em `view.go:54`); `LineStart` e
`LineCount` varrem todas as runas (`buffer.go:153-178`), e `syncGapToCursor`
(`editor.go:383-386`) chama `LineStart` a cada tecla. O custo por tecla é O(n) no
tamanho do arquivo.

**Alternativas:**

1. Rope/piece table. Resolve tudo, mas reescreve buffer, cursor, undo e seleção;
   risco alto para o ganho nesta fase.
2. Cache de linhas no editor. Duplica estado e exige invalidação em toda edição.
3. **Escolhida:** slice de inícios de linha mantido pelo próprio buffer, com
   atualização incremental nas mutações; `Lines()` continua existindo para
   compatibilidade, mas é proibido no caminho de render.

**Rationale:** entrega O(1) para `LineStart`/`LineCount` e O(tamanho da linha)
para `Line(i)`, cobrindo render, cursor e seleção. O custo de deslocar os
inícios seguintes em uma edição no meio da linha é uma cópia de inteiros,
comparável ao deslocamento que o gap buffer já faz.

**Consequências:** `buffer` ganha API de linha; `editor` e `renderer` passam a
usar colunas de exibição. Rope continua planejado (v5) e não é pré-requisito.

**Fonte:** código local (`internal/buffer/buffer.go`, `internal/editor/view.go`,
`internal/editor/editor.go`).

### D3 — Tab stop visual 4, cursor em runas, viewport em células

**Contexto:** `\t` é renderizado como um caractere (`view.go:113-115`), enquanto
`Tab` insere quatro espaços (`keys.go:213-218`); indent guides são **inseridos**
na linha estilizada (`view.go:87,113`), deslocando o texto. Colunas de cursor e
de scroll misturam runas e bytes (`view.go:122-124`).

**Alternativas:**

1. Expandir tabs no carregamento. Muda o conteúdo salvo — inaceitável.
2. Ignorar tabs e documentar a limitação. Mantém desalinhamento e guias errados.
3. **Escolhida:** expandir tabs apenas na renderização (até o próximo múltiplo de
   4), mantendo cursor/seleção em índices de runa e viewport em células.

**Rationale:** preserva bytes no disco e torna alinhamento, seleção e clique
consistentes. As funções de conversão (runa ↔ célula) ficam em um único lugar.

**Consequências:** `EnsureVisible` recebe coluna de exibição; clique de mouse
converte célula para runa; indent guides passam a **substituir** o espaço na
coluna múltipla de 4, nunca inserir.

**Fonte:** código local (`internal/editor/view.go`, `internal/editor/keys.go`,
`internal/renderer/viewport.go`).

### D4 — Autosave dirigido pelo container, não por editor

**Contexto:** cada `editor.Model` agenda seu próprio tick em `Init()`
(`editor.go:262-264,527-533`), mas o `TabManager` só entrega mensagens ao editor
ativo (`tabmanager.go:94-100,119-124`). Resultado: apenas a primeira aba recebe
ticks; abas abertas depois nunca fazem autosave.

**Alternativas:**

1. Fazer o `TabManager` repassar `autoSaveMsg` a todas as abas. Funciona, mas
   multiplica ticks e exige que cada editor saiba distinguir “meu tick”.
2. Desligar autosave para abas inativas. Quebra a promessa de “salva a cada 30s”.
3. **Escolhida:** o container (`SplitContainer`/`TabManager`) agenda **um** tick e
   comanda o save de todos os editores sujos.

**Rationale:** um único agendador, comportamento previsível, testável via
mensagem injetada.

**Consequências:** `editor.Init()` deixa de agendar autosave; `editor` expõe
`ShouldAutoSave()`/`Save()`; o tick vira mensagem do container.

**Fonte:** código local (`internal/editor/editor.go`,
`internal/tabs/tabmanager.go`).

## Dados e persistência

### D5 — Save atômico com EOL/BOM preservados e recusa de binário

**Contexto:** `fileio.Save` usa `os.WriteFile` direto (`fileio.go:20-22`), sem
temporário: falha no meio deixa arquivo truncado. CRLF e BOM não são tratados
(`fileio.go:11-17`): `\r` vira runa no buffer e aparece na tela. Não há detecção
de binário, apesar de o teste `TestBinaryFileDetection`
(`internal/editor/edge_test.go:11`) só registrar log.

**Alternativas:**

1. Manter escrita direta e só documentar. Mantém risco de perda de dados.
2. Normalizar para LF e salvar sempre LF. Corrompe arquivos Windows.
3. **Escolhida:** detectar EOL/BOM na leitura, manter o buffer em LF, reconstruir
   no save, gravar em temporário no mesmo diretório e renomear; recusar arquivo
   com NUL ou UTF-8 inválido antes de abrir.

**Rationale:** durabilidade e round-trip byte-a-byte para arquivos de texto
comuns, sem reescrever o modelo de buffer.

**Consequências:** `fileio` ganha metadados (`EOL`, `BOM`, `Stamp`); o save pode
falhar com `ErrFileChangedExternally`, tratado por diálogo de confirmação;
arquivos binários passam a mostrar erro em vez de abrir.

**Fonte:** código local (`internal/fileio/fileio.go`).

### D6 — `recent.json` é JSON; formato legado é lido e migrado

**Contexto:** o arquivo se chama `recent.json`, mas o conteúdo é uma lista
separada por `\n` (`editor.go:550-575`); nenhuma rotação nem validação.

**Alternativas:**

1. Renomear para `recent.txt`. Quebra usuários existentes por nada.
2. Continuar newline. Mantém o nome mentiroso e impede metadados.
3. **Escolhida:** JSON versionado `{"version":1,"files":[…]}`; na leitura, aceitar
   o formato legado, descartar entradas inválidas e reescrever no próximo save.

**Rationale:** metadados futuros (timestamp) sem quebrar instalações.

**Consequências:** `recent.json` inválido é ignorado (lista vazia), não derruba o
editor. Escrita atômica e permissão `0600` preservadas.

**Fonte:** código local (`internal/editor/editor.go`).

### D7 — Clipboard: interno é a fonte do paste; OSC52 é só escrita

**Contexto:** o clipboard é interno (`internal/clipboard/clipboard.go:1-23`):
copiar no cmdit não chega ao sistema, e colar de fora não funciona — a promessa
de atalhos familiares (`README.md:35`) fica pela metade.

**Alternativas:**

1. Dependência nativa por plataforma (`golang.design/x/clipboard`). Adiciona CGo
   em alguns alvos e quebra “single binary, zero deps” na prática.
2. Implementar leitura via OSC52. Terminais bloqueiam; no tmux a leitura devolve
   o buffer do tmux, não o clipboard do sistema (R3).
3. **Escolhida:** manter o clipboard interno para `Ctrl+V` e publicar cópias no
   sistema via OSC52 (escrita), com cap configurável.

**Rationale:** resolve o caso “copiar do cmdit e colar no navegador” inclusive
via SSH, sem dependência nativa. Ler do sistema continua responsabilidade do
terminal (colar com o atalho do terminal).

**Consequências:** `go-osc52/v2` vira dependência direta (MIT, R2); emissão em
`stderr` só quando for terminal; mensagem na status bar quando o texto excede o
cap. Config: `osc52_enabled`, `osc52_max_bytes`.

**Fonte:** R2 e R3.

## Interface e operação

### D8 — Module path alinhado ao repositório publicado

**Contexto:** `go.mod` declarava o module path antigo (`alexb`), mas README,
installers e repositório usam `alexlivre` (`README.md:99`, `install.sh:7`,
`install.ps1:8`; `gh repo view alexlivre/cmdit`). O comando documentado
`go install github.com/alexlivre/cmdit/cmd/cmdit@latest` não resolve.

**Alternativas:** manter `alexb` e corrigir a documentação para um caminho que não
existe (rejeitada); publicar um segundo módulo (desnecessário).

**Escolha:** renomear para `github.com/alexlivre/cmdit` e atualizar todos os
imports.

**Consequências:** mudança mecânica; pacotes são `internal`, então não há API
externa quebrada. Verificação: `go build ./...`, `go vet ./...`, `go test ./...`.

**Fonte:** R5.

### D9 — Versão injetada no build; CLI com `--version`/`--help`

**Contexto:** a versão vive em uma constante (`editor.go:29`) e não há flags: o
binário não sabe responder qual é a sua versão; o release não injeta nada
(`.github/workflows/release.yml`).

**Alternativas:**

1. Manter constante e bumpar manualmente. Já causou divergência
   (BUG_REPORT #19).
2. Ler `debug.ReadBuildInfo()`. Funciona em `go install`, mas não em builds
   locais sem VCS; não cobre `-ldflags`.
3. **Escolhida:** `var version = "dev"` em `main`, sobrescrita por
   `-ldflags -X main.version=<tag>` no release; `--version`/`-h` implementados
   em `main`; `editor` recebe a versão via setter.

**Rationale:** uma fonte de verdade por build, sem constante duplicada.

**Consequências:** remover `editor.Version`; README não promete número fixo.

**Fonte:** código local (`internal/editor/editor.go`, `cmd/cmdit/main.go`).

### D10 — CI segue `go.mod`; race em um único alvo

**Contexto:** a matriz testa Go 1.22/1.23/1.24 (`ci.yml:16`), mas `go.mod:3`
exige `go 1.24.2`; as duas primeiras entradas falham por construção.

**Alternativas:** baixar o requisito do `go.mod` para caber na matriz (rejeitada:
o módulo já declara `go 1.24.2` e as dependências atuais foram resolvidas nele);
manter matriz e aceitar vermelho (rejeitada).

**Escolha:** usar `go-version-file: go.mod` em todos os jobs; `-race` apenas em
Ubuntu; `gofmt -l` e `go vet` como gates.

**Consequências:** CI volta a ser sinal confiável; releases usam a mesma versão.

**Fonte:** código local (`go.mod`, `.github/workflows/ci.yml`).

### D11 — Remover código morto e reutilizar o registro de ações

**Contexto:** `internal/editor/state.go` define structs nunca usadas;
`internal/editor/interfaces.go` define interfaces sem implementação usada
(`interfaces.go:9-29`); `internal/command/palette.go` implementa uma paleta
paralela que ninguém chama, e `command.Registry` não é usado pelo editor, que
mantém a própria lista (`editor.go:237-260`) e o próprio filtro
(`keys.go:577-590`). `errors.go safeRun` não é chamado.

**Alternativas:** manter “para o futuro”. Custa leitura e induz o README a
descrever arquitetura que não existe.

**Escolha:** apagar `state.go`, `interfaces.go`, `PaletteModel`/`Execute`;
manter `internal/command` com `Action` e `Registry` e usá-lo no editor (com
`Filter` Unicode, equivalente ao filtro atual); remover `safeRun` e instalar
recuperação de panic no `main`.

**Consequências:** menos superfície, README/arquitetura voltam a ser verdadeiros;
`paletteResult` passa a delegar ao `Registry`.

**Fonte:** código local.

## Segurança

### D12 — Conteúdo do buffer não vira sequência de terminal

**Contexto:** o buffer é renderizado cru; um arquivo contendo `ESC` pode emitir
controles para o terminal. O teste dito de “sanitização”
(`security_test.go:31-51`) só verifica que não há panic.

**Alternativas:**

1. Confiar na tokenização. Chroma não remove C0.
2. Remover caracteres na carga. Muda o arquivo salvo.
3. **Escolhida:** na renderização, todo rune de controle C0 (exceto os tratados
   estruturalmente: `\n` separa linhas, `\t` expande) é desenhado como
   `^X`/símbolo visível; `ESC` nunca chega ao terminal.

**Consequências:** arquivo salvo permanece intacto; a tela mostra o controle de
forma segura. Detecção de binário (D5) evita abrir arquivos com NUL.

**Fonte:** código local + comportamento de terminais (sequências C0/C1).

## Testes

### D13 — Testes de invariante para edição e render

**Contexto:** os testes atuais cobrem casos pontuais; os bugs de seleção,
line-join e render vieram de interações não cobertas. `TestWrapText`
(`wrap_test.go:32-56`) fixa semântica de wrap que deve ser preservada.

**Alternativas:** mais testes de exemplo (rejeitada: não pega a classe de bug);
golden de ANSI (rejeitada: frágil entre versões de tema).

**Escolha:** testes aleatórios/property para invariantes de edição
(cursor==gap, undo-all == original, sem panic), testes de célula para render
(conteúdo + largura + estilo por intervalo) e testes de I/O com arquivos
temporários para EOL/BOM/atomicidade.

**Consequências:** a execução deve rodar `go test ./... -race` e registrar os
benchmarks; contagem de testes deixa de ser métrica no README.

**Fonte:** código local (suíte atual).

### D14 — Busca ao vivo sobre índice em cache, com foco explícito

**Contexto:** `Enter` no modo replace busca e substitui na mesma tecla
(`internal/editor/keys.go:466-474`); `doSearch` copia o buffer inteiro para
`[]rune` a cada execução (`internal/editor/actions.go:311`); depois do primeiro
`Enter`, digitar passa a editar o campo de substituição
(`keys.go:490-500`), sem campo focado visível.

**Alternativas:**

1. Manter busca só no `Enter` e corrigir apenas o efeito colateral. Mantém a
   busca sem feedback e cara por tecla.
2. Implementar regex. Aumenta superfície e casos de borda sem resolver o fluxo.
3. **Escolhida:** busca ao vivo sobre um índice de runas em cache, invalidado em
   toda mutação; foco explícito em `find`/`replace`; `Up`/`Down` navegam matches;
   `Enter` no replace troca um match por vez; “Replace All” na palette como uma
   unidade composta.

**Rationale:** elimina a cópia por tecla, torna o efeito das teclas previsível e
cobre o caso “substituir tudo” sem inventar atalho que o terminal não entrega.

**Consequências:** `searchIndex` passa a fazer parte do estado do editor; acima de
1M de runas a busca ao vivo é desligada (busca em `Enter`); `replaceAll` é ação de
palette, sem atalho.

**Fonte:** código local (`keys.go`, `actions.go`) e WS8 do design.

### D15 — Undo coalescente com ponto de save

**Contexto:** cada runa digitada vira uma operação (`editor.go:327-336`), então
desfazer “hello” exige cinco `Ctrl+Z`; desfazer até o texto salvo continua
marcando o arquivo como modificado (`actions.go:148-190`).

**Alternativas:** manter por runa (previsível, hostil); coalescer por tempo
(não determinístico em teste); **escolhida:** coalescer por operação contígua,
com limite de 200 runas, e derivar `modified` da posição relativa ao último save.

**Consequências:** um `Ctrl+Z` desfaz palavras e rajadas de backspace; o ponto de
save volta a limpar a flag; o teste aleatório de invariantes cobre o bloco.

**Fonte:** código local; WS2 do design.

### D16 — Scrolloff de 2 linhas na navegação

**Contexto:** `EnsureVisible` coloca o cursor na primeira/última linha visível
(`internal/renderer/viewport.go:54-74`), sem margem; mover para cima/baixo cola o
cursor na borda da tela.

**Alternativas:** manter sem margem (padrão de alguns editores, desconfortável em
TUI); margem fixa de 5 (perde área em terminais baixos); **escolhida:** 2 linhas,
ou `altura/4` quando menor, sem efeito quando o arquivo cabe na viewport.

**Consequências:** `EnsureVisible` ganha margem; PageUp/Down e Go to Line
respeitam o mesmo cálculo.

**Fonte:** código local; WS8 do design.

### D17 — Chrome medido em células, com prioridade e truncamento

**Contexto:** a tab bar trunca nome com `len` e tenta preencher comparando
`len(bar)` de uma string que já contém ANSI (`internal/tabs/tabmanager.go:178-204`),
então a barra raramente ocupa a largura certa; a status bar concatena todos os
campos (`internal/editor/view.go:305`) e transborda em terminais estreitos.

**Alternativas:** deixar o terminal cortar (perde informação sem controle);
empilhar em duas linhas (muda o layout); **escolhida:** medir/truncar com
`x/ansi`, definir prioridade de campos e indicar abas excedentes com `+N`.

**Consequências:** tab bar e status têm largura garantida; erro ocupa o segmento
de dicas em vez de criar linha; testes de largura fixa cobrem 40 e 80 colunas.

**Fonte:** código local; WS1 (itens de chrome) do design.

### D18 — Keybindings customizados só com modificador ou tecla de função

**Contexto:** `handleKey` consulta `config.Keybindings` antes do despacho por modo
(`internal/editor/keys.go:45-52`). Um mapeamento como `"s": "file.save"` captura
a letra `s` e impede digitá-la — a configuração pode quebrar a edição.

**Alternativas:** manter como está (poder total, risco de bloquear texto); remover
keybindings customizados (quebra a feature); **escolhida:** aceitar apenas
combinações com `ctrl`, `alt` ou teclas `f1`–`f12`.

**Consequências:** entradas inválidas são ignoradas e logadas; nunca interceptam
texto; o mapa de configuração continua o mesmo.

**Fonte:** código local (`keys.go`) e WS6 do design.

### D19 — Undo armazena substituições (`Old`/`New`), não comandos inversos

**Contexto:** o modelo anterior guardava operações `insert`/`delete` e aplicava
o inverso na ordem recebida. Substituições de tamanhos diferentes (replace,
format-on-save, seleção) corrompiam o buffer porque a ordem e o comprimento não
eram suficientes para reconstruir o estado.

**Escolha:** cada operação guarda `Pos`, `Old` e `New`; undo aplica
`delete(New)` + `insert(Old)` na ordem inversa de aplicação, e redo aplica
`delete(Old)` + `insert(New)` na ordem de aplicação. Unidades carregam um ID
monotônico, usado como ponto de save (`modified` = ID atual ≠ ID salvo).

**Consequências:** substituições são atômicas e reversíveis; o ponto de save
sobrevive a truncamento de redo; testes de invariante cobrem sequências
aleatórias. O histórico é ilimitado, mas digitação/backspace contíguos
coalescem em blocos de até 200 runas.

**Fonte:** implementação (`internal/buffer/undo.go`).

## Ainda em aberto

Nada bloqueante. Achados novos durante a execução param o trabalho e exigem
decisão registrada aqui antes do código. Tag de release e conteúdo do CHANGELOG
pertencem ao momento do release.

