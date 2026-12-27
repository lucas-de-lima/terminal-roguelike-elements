# Project Memory — `terminal-roguelike-elements`

- **Status:** V1 completa integrada em `homolog` (`US-01`..`US-07` entregues e aprovadas em Shift-Right; `delivery_layer: homolog_integrated`, aguardando playtest do operador e aprovação de GMUD para `main`).
- **Identidade:** `working_title: terminal-roguelike-elements` (`project_name_status: provisional`), `docs_language: pt-BR`, `code_language: pt-BR`.
- **Arquitetura (`full_local`):** `main.go` fino + 3 pacotes (`internal/jogo`, `internal/render`, `internal/tui`); `CellBuffer` 2D com compressão SGR intra-frame (`~0.10 ms/frame`, `~20.1 KB/frame` em `120×40`); `lipgloss` restrito a telas/modais pausados; buffer de input 1-slot (*last-wins*, `120ms`); RNG determinístico (`math/rand/v2` PCG).
- **Segurança Shift-Left & Shift-Right:** Offline single-player (zero PII/rede/disco verificado via AST); `AC-SEC-01..05` aprovados; `govulncheck` marcado explicitamente como `unverified_offline` (não instalado localmente); gatilho `T2` para futuro SSH (`wish`)/save/mods.
- **Release V1 (`dist/`):** `terminal-roguelike-elements-windows-amd64.exe` (`3.74 MB`), `terminal-roguelike-elements-linux-amd64` (`3.52 MB`), `SHA256SUMS.txt` (`leaks=0`).
- **Dívida Técnica:** `8/10` itens `LOW` abertos em `.harness/TECH-DEBT.md` (`TD-004`, `TD-006`, `TD-009` resolvidos).
