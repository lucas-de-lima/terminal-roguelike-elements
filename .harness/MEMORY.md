# Project Memory — `terminal-roguelike-elements`

- **Status:** Onboarding concluído (`onboarding_status: completed`, `work_mode: delivery`).
- **Identidade:** `working_title: terminal-roguelike-elements` (`project_name_status: provisional`), `docs_language: pt-BR`, `code_language: pt-BR`.
- **Visão V1:** Action-Roguelike de Exploração Elemental em Tempo Real sobre Grid Discreto em 1 binário Go executável zero-instalação, com TrueColor 24-bit + Unicode padrão (`80×24` mínimo), 30 FPS garantidos (60 FPS stretch), shimmer estilo `ultrathink`, iluminação radial, partículas Braille (com fallback geométrico), *screen shake*/*hitstop*, 3 biomas sem repetição, matriz composicional 3×5 e run completa de 3 andares até o Boss Final.
- **Arquitetura (`full_local`):** `main.go` fino + 3 pacotes (`internal/jogo`, `internal/render`, `internal/tui`); `CellBuffer` 2D com compressão SGR intra-frame (`< 2ms/frame`, `< 30 KB/frame`); `lipgloss` restrito a telas/modais pausados; buffer de input 1-slot (*last-wins*, ~120ms); RNG determinístico (`math/rand/v2`).
- **Segurança Shift-Left:** Offline single-player (zero PII/rede/disco na V1); 5 critérios `AC-SEC-01..05` em `.harness/SECURITY-BASELINE.md`; gatilho `T2` para futuro SSH (`wish`)/save/mods.
- **Backlog V1:** 7 fatias verticais (`US-01`..`US-07`) em `BACKLOG.md`.
