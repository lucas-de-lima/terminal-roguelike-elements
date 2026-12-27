# Project Memory — `terminal-roguelike-elements`

- **Status:** V1 + Polimento de Playtest (`US-01`..`US-08`) integrados em `homolog` (`delivery_layer: homolog_integrated`, aguardando playtest final do operador e aprovação de GMUD para `main`).
- **Identidade:** `working_title: terminal-roguelike-elements` (`project_name_status: provisional`), `docs_language: pt-BR`, `code_language: pt-BR`.
- **Arquitetura (`full_local`):** `main.go` fino + 3 pacotes (`internal/jogo`, `internal/render`, `internal/tui`); `CellBuffer` 2D com compressão SGR intra-frame (`~0.11 ms/frame`, `~20.1 KB/frame` em `120×40`); `lipgloss` restrito a telas/modais pausados (com *input lockout* de `450ms`); buffer de input 1-slot (*last-wins*, `120ms`); RNG determinístico (`math/rand/v2` PCG).
- **Polimento V1 (`US-08`):** Bússola dinâmica do Boss, cristais coletáveis (`+15 XP` + ouro), glifos icônicos por classe + aura elemental + indicador direcional (`˄`/`˅`/`›`/`‹`), silhuetas por bioma/tier, Boss multi-célula `3×2` + barra de HP dedicada, lockout `450ms` em modais (sem `Espaço` em Level Up/Marco), perigo imediato + DoT residual `1.5s`, salas ampliadas com poças coesas + corredores estreitos.
- **Segurança Shift-Left & Shift-Right:** Offline single-player (zero PII/rede/disco verificado via AST); `AC-SEC-01..05` aprovados; `govulncheck` marcado como `unverified_offline`; gatilho `T2` para futuro SSH (`wish`)/save/mods.
- **Dívida Técnica:** `8/10` itens `LOW` abertos em `.harness/TECH-DEBT.md` (`TD-004`, `TD-006`, `TD-009` resolvidos).
