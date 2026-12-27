# Technical Debt Ledger — `terminal-roguelike-elements`

> `low_debt_cap: 10` (definido em `.harness/project-manifest.yaml`).
> Toda dívida `LOW` ou `MEDIUM` diferida com justificativa é registrada automaticamente aqui durante Shift-Right.

| ID | Story Origin | File:Line | Severity | Status | Description |
|---|---|---|---|---|---|
| TD-001 | US-01 | `internal/render/buffer.go:69-88` | LOW | open | `BufferCelulas.Redimensionar` depende do clamp em `tui` e não impõe teto defensivo/overflow próprio. |
| TD-002 | US-01 | `main.go:39-42` | LOW | open | `analisarFlags` ignora argumentos posicionais extras (`fs.NArg() > 0`) e `--help` sai com prefixo de erro. |
| TD-003 | US-01 | `internal/jogo/motor.go:79-85` | LOW | open | Campos `Largura/Altura/SpawnX/SpawnY` de `Mapa` são exportados e mutáveis por chamadores com `*Mapa`. |
| TD-004 | US-01 | `internal/render/compositor.go:96-107` | LOW | resolved | `MisturarRGB` (`BlendHcl`) por célula visível — resolvido na US-02 com LUT pré-computada de 64 entradas em `shimmer.go` (`~0.10 ms/frame`). |
| TD-005 | US-02 | `internal/jogo/mapa.go:205-210` | LOW | open | `GerarMapa`/`ValidarConectividade` sem clamping defensivo para dimensões muito pequenas caso chamadas diretamente fora de `NovaRun`. |
| TD-006 | US-02 | `internal/render/buffer_test.go:90` | LOW | resolved | Faixa de verificação de emojis em `buffer_test.go` alinhada com `shimmer_test.go` na US-07. |
| TD-007 | US-02 | `internal/jogo/mapa.go:489-497` | LOW | open | `garantirConectividade` pode sobrescrever baú anterior se corredor posterior cruzar sua coordenada; restaurar baús em loop separado. |
| TD-008 | US-02 | `internal/jogo/mapa_test.go:44-63` | LOW | open | Adicionar teste negativo isolando artificialmente baú/Boss para comprovar `ValidarConectividade == false` antes da cura. |
| TD-009 | US-05 | `internal/render/compositor.go:254-308` | LOW | resolved | Barra compacta de XP com shimmer elemental (`ShimmerElemento`) e contador `$N` integrados ao HUD na US-06. |
| TD-010 | US-07 | `internal/tui/e2e_test.go:174-177` | LOW | open | Exercitar transição real de `EstadoGameOver` + `'r'` e cura `'h'` com HP reduzido dentro do `e2e_test.go` (hoje já cobertos em `app_test.go` e `combate_test.go`). |
| TD-011 | US-07 | `main_test.go:128-137` | LOW | open | Resolver import real de `os` (inclusive aliases e `CreateTemp`/`MkdirTemp`) na auditoria AST `TestFronteiraOfflineZeroRedeEDisco` na V2. |
