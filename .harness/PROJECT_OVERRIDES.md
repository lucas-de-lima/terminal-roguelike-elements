# Project Overrides — `terminal-roguelike-elements`

- **Idioma:** `docs_language: pt-BR`, `code_language: pt-BR`.
- **Stack & Runtime:** Go (`>= 1.25.5`), Bubble Tea v1 (`v1.3.10`), Lip Gloss v1 (`v1.1.0`), `local_runtime_mode: full_local`.
- **Verificação Local:** Todas as histórias de código devem passar por `go vet ./...`, `go test ./...` e `go build ./...` (orquestrados via `.harness/runner.mjs`), além de benchmarks de frame em `internal/render` quando tocarem renderização/VFX.
- **Restrição Visual:** Zero emojis no grid do mapa; 1 binário Go executável zero-instalação; TrueColor 24-bit + Unicode padrão (`80×24` mínimo).
- **Fronteira de Segurança V1:** Offline single-player (zero rede/DB/PII). Qualquer introdução futura de SSH (`wish`), save/load em disco ou modding exige re-auditoria `T2`.
