# Project Memory — `terminal-roguelike-elements`

- **Status:** **V1 promovida para `main` via GMUD (`gmud-2026-12-27-v1-release`)** (`US-01`..`US-08`, `delivery_layer: production_ready` para distribuição local em binário único).
- **Identidade:** `working_title: terminal-roguelike-elements` (`project_name_status: provisional`), `docs_language: pt-BR`, `code_language: pt-BR`.
- **Arquitetura (`full_local`):** `main.go` fino + 3 pacotes (`internal/jogo`, `internal/render`, `internal/tui`); `CellBuffer` 2D com compressão SGR intra-frame (`~0.11 ms/frame`, `~20.1 KB/frame` em `120×40`); `lipgloss` restrito a telas/modais pausados (com *input lockout* de `450ms`); buffer de input 1-slot (*last-wins*, `120ms`); RNG determinístico (`math/rand/v2` PCG).
- **Segurança Shift-Left & Shift-Right:** Offline single-player (zero PII/rede/disco verificado via AST); `AC-SEC-01..05` aprovados; `govulncheck` marcado como `unverified_offline`; gatilho `T2` para futuro SSH (`wish`)/save/mods.
- **Dívida Técnica:** `8/10` itens `LOW` abertos em `.harness/TECH-DEBT.md` (`TD-004`, `TD-006`, `TD-009` resolvidos).
- **Próximo Checkpoint (V2):**
  1. Refinar ainda mais o visual/personalização do jogador e dos monstros (feedback explícito do operador no playtest V1).
  2. Rodar `chore/tech-debt-sweep` antes de abrir novas histórias (`8/10` `LOW` abertos).
  3. Planejar V2 (~30% Visual / ~70% Gameplay): kits exclusivos, sinergias, mundo aberto por bioma com masmorras opcionais de alto risco/recompensa, áudio opcional e escolha do nome oficial.
