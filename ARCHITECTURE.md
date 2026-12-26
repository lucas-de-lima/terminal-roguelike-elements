# ARCHITECTURE — `terminal-roguelike-elements`

> **Status:** `CONFIRMED` (aprovado pelo operador após Architecture + Engineering + Challenger + Security Shift-Left)
> **Idioma:** `docs_language: pt-BR` | `code_language: pt-BR`
> **`local_runtime_mode`:** `full_local`

---

## 1. Visão Arquitetural & Módulos Profundos

A arquitetura da V1 elimina o monolito `package main` (~1.200 LOC acoplados a `tea.KeyMsg` e globais mutáveis) e organiza o jogo em **3 pacotes internos coesos** + um `main.go` fino na raiz (preservando `go build .` / binário único zero-atrito):

```text
.
├── main.go                    # Entrypoint fino: flags (--fps, --seed), validação de borda, tea.WithAltScreen(), stderr
├── internal/
│   ├── jogo/                  # Simulação headless determinística (ZERO imports de TUI/ANSI)
│   │   ├── motor.go           # Motor principal: NovaRun(ConfigRun), Avancar(dt, acao) []Evento, visao read-only
│   │   ├── catalogo.go        # Definições imutáveis: matriz composicional 3 classes × 5 elementos, 3 biomas, inimigos, loja
│   │   ├── mapa.go            # Geração procedural determinística (math/rand/v2 + flood-fill + 3 biomas sem repetição)
│   │   ├── combate.go         # Combate em tempo real no grid: última direção + auto-mira suave em cone, cooldowns, efeitos
│   │   ├── ia.go              # FSM inimiga: Patrulha -> Perseguicao -> Telegrafia -> Ataque -> Recuperacao
│   │   ├── progressao.go      # XP, Level Up, Marcos (a cada 5 níveis), Loja, poção ('h'), portal no Boss, Vitória (3º andar)
│   │   └── eventos.go         # Event Stream tipado (alimenta VFX hoje e deixa seam pronto para áudio na V2)
│   ├── render/                # Motor visual TrueColor 24-bit + VFX (30 FPS garantidos / 60 FPS teto)
│   │   ├── buffer.go          # Cell Buffer 2D contíguo []Celula + sanitização C0/DEL/C1 + compressão SGR intra-frame
│   │   ├── shimmer.go         # Gradientes animados 24-bit (go-colorful HCL/Lab) estilo `ultrathink`
│   │   ├── iluminacao.go      # Névoa de guerra radial, falloff de luz, pulso de lava/miasma/água/portal
│   │   ├── particulas.go      # Pool rígido (<= 512) com Braille (U+2800..U+28FF) + fallback geométrico, screen shake, hitstop
│   │   └── compositor.go      # Composição do frame: viewport + HUD ao vivo no buffer; lipgloss restrito a telas/modais pausados
│   └── tui/                   # Adapter fino Bubble Tea v1 (lifecycle, AltScreen, resize, input buffer 1-slot)
│       ├── app.go             # tea.Model, loop 1:1 (30 Hz padrão / 60 Hz com --fps 60), clamp dt <= 100ms, pausa em modais
│       ├── input.go           # Input buffer 1-slot (last-wins, TTL ~120ms) contra key-repeat flood do SO
│       └── terminal.go        # Detecção TrueColor (termenv/COLORTERM/WT_SESSION) + guarda 80×24..300×120
```

---

## 2. Game Loop, Input & Pipeline de Renderização

- **Loop de Simulação & Render:**
  - Taxa lógica alinhada 1:1 ao FPS alvo (**30 Hz / 30 FPS padrão garantido**; **60 Hz / 60 FPS** via `--fps 60`), com *clamp* `dt <= 100ms`.
  - Visão *read-only* passada do `internal/jogo` para `internal/render` no mesmo loop single-threaded do `tea.Model` (evita deep-copy do grid `80×40` a cada frame).
  - **Pausa automática obrigatória:** em estados modais (`EstadoMenu`, `EstadoLevelUp`, `EstadoMarco`, `EstadoLoja`, `EstadoVitoria`, `EstadoGameOver`), a simulação do mundo congela, mas o relógio visual continua para manter shimmer/animações de UI vivas.
- **Input sem "efeito patinação":**
  - Buffer de **1 slot (*last-wins*, TTL ~120ms)** + descarte de eventos redundantes durante o cooldown de passo, protegendo o jogador contra rajadas do *key-repeat* do SO sem depender de `KeyUp`.
- **Pipeline Visual (compatível com Bubble Tea v1):**
  - `View() string` retorna sempre o **frame completo** (contrato do `standardRenderer` do Bubble Tea v1) a partir de um `strings.Builder` pré-alocado, com **compressão SGR intra-frame** (emite `\x1b[38;2;R;G;Bm` / `\x1b[48;2;R;G;Bm` apenas quando cor/estilo muda entre células adjacentes + `\x1b[0m` no fim de cada linha).
  - **Fronteira `buffer` vs. `lipgloss`:** Viewport do mapa, telegrafias, partículas e HUD compacto ao vivo são compostos no `CellBuffer`; `lipgloss` fica restrito às telas e modais pausados.
  - **Glifos 1-coluna determinísticos:** blocos (`█ ▀ ▄ ░ ▒ ▓`), box-drawing (`╭─╮│╰╯`), geométricos (`◆ ✦ ● ▲`) e Braille (`U+2800..U+28FF`) restrito a partículas esparsas (com fallback `· ∙ • ✦`). Zero emojis no grid.

---

## 3. Local Runtime & Topologia de Testes (`local_runtime_mode: full_local`)

- **Modo:** `full_local` (1 binário Go executável, zero DB/containers/serviços externos).
- **Pirâmide de Verificação Local:**
  1. **Unitários (`internal/jogo`, `internal/render`):** flood-fill, 3 biomas sem repetição, matriz composicional 3×5, ciclo elemental ±30%, poção `h`, pausa em modais, derrota do Boss → portal, sanitização ANSI/OSC, bounds CLI/viewport.
  2. **Integração Headless (`internal/jogo`):** replay determinístico por seed fixa até `EstadoVitoria` e `EstadoGameOver`.
  3. **E2E / Snapshot TUI (`internal/tui`):** harness headless do `tea.Model` cobrindo guarda `< 80×24`, aviso em terminal sem TrueColor, clamp `300×120`, navegação Menu → Mapa → Loja → Vitória/Game Over e anti-mojibake/largura de colunas.
  4. **Benchmarks (`internal/render`):** `BenchmarkRenderFrame` com metas `< 2ms/frame` e `< 30 KB/frame` em `120×40` (evitando gargalo no ConPTY do Windows).

---

## 4. Decisões Arquiteturais (ADRs — `CONFIRMED`)

- **ADR-0001 (Cell Buffer 2D + Compressão SGR Intra-Frame sobre Bubble Tea v1):** Mantém Bubble Tea v1 para lifecycle/input cross-platform e usa `CellBuffer` próprio para viewport/VFX/HUD ao vivo (com `lipgloss` restrito a telas/modais pausados), garantindo 30–60 FPS sem flicker e payload `< 30 KB/frame`.
- **ADR-0002 (Motor Headless Determinístico + Event Stream em 3 Pacotes):** Isola simulação em `internal/jogo` com `math/rand/v2` (`NewPCG`) injetado por run, visão *read-only* para `internal/render` e `[]Evento` tipado (seam para VFX hoje e áudio na V2).
- **ADR-0003 (Matriz Composicional 3 Classes × 5 Elementos em `catalogo.go`):** 3 arquétipos mecânicos de classe × 5 infusões elementais (paleta TrueColor/shimmer, multiplicador ±30% e efeito assinatura), eliminando globais mutáveis e cobrindo 15/15 combinações na V1.
- **ADR-0004 (Loop 1:1 `30 Hz` Padrão / `60 Hz` Stretch + Input Buffer 1-Slot):** Alinha tick lógico ao FPS alvo (`--fps` em `[15..60]`, padrão `30`), usa buffer *1-slot last-wins* (~120ms) contra *key-repeat flood* e aplica guarda de viewport `80×24..300×120` + aviso em terminal legado.
