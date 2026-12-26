# CONVENTIONS — `terminal-roguelike-elements`

> **Status:** `CONFIRMED`
> **Idioma:** `docs_language: pt-BR` | `code_language: pt-BR`

---

## 1. Nomenclatura & Idioma
- Identificadores de domínio, tipos, funções, arquivos e comentários seguem **`pt-BR` consistente** (`internal/jogo`, `Motor`, `Entidade`, `Elemento`, `Bioma`), permitindo apenas termos técnicos consolidados de engenharia (`render`, `tui`, `fps`, `seed`, `buffer`, `shimmer`, `hitstop`).
- Evitar mistura aleatória de português/inglês no mesmo arquivo.

## 2. Fronteiras de Pacote & Modelagem
- **`internal/jogo` nunca importa `bubbletea`, `lipgloss` ou `termenv`** (100% headless e testável por seed).
- **Zero *string-typing*:** nunca identificar bosses, mutantes, elementos ou biomas por `strings.Contains(nome, ...)`; usar enums/campos tipados.
- **Zero globais mutáveis:** definições em `catalogo.go` são imutáveis (retornam cópias por valor ou structs read-only); RNG é sempre injetado (`*rand.Rand` via `math/rand/v2`).
- **Tratamento explícito de erros e invariantes:** nunca descartar erros silenciosamente; guardar divisões por zero e limites de slice/grid.

## 3. Contratos de Renderização & Performance
- **Zero emojis no grid do mapa:** somente glifos de largura 1 coluna determinística (blocos, box-drawing, geométricos; Braille restrito a partículas esparsas com fallback geométrico).
- **Zero `lipgloss.Style.Render` por célula** no hot path do mapa; toda saída de texto no `CellBuffer` passa por sanitização de caracteres de controle (`C0`/`DEL`/`C1`).
- Toda linha emitida pelo serializador termina com reset SGR (`\x1b[0m`).

## 4. Testes & TDD
- Toda história de entrega (`US-*`) segue TDD (Red → Green) com testes determinísticos por seed fixa em `internal/jogo` e validação de contrato visual/bounds em `internal/render` e `internal/tui`.
