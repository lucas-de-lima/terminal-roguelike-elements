# Technical Debt Ledger — `terminal-roguelike-elements`

> `low_debt_cap: 10` (definido em `.harness/project-manifest.yaml`).
> Toda dívida `LOW` ou `MEDIUM` diferida com justificativa é registrada automaticamente aqui durante Shift-Right.

| ID | Story Origin | File:Line | Severity | Status | Description |
|---|---|---|---|---|---|
| TD-001 | US-01 | `internal/render/buffer.go:69-88` | LOW | open | `BufferCelulas.Redimensionar` depende do clamp em `tui` e não impõe teto defensivo/overflow próprio. |
| TD-002 | US-01 | `main.go:39-42` | LOW | open | `analisarFlags` ignora argumentos posicionais extras (`fs.NArg() > 0`) e `--help` sai com prefixo de erro. |
| TD-003 | US-01 | `internal/jogo/motor.go:79-85` | LOW | open | Campos `Largura/Altura/SpawnX/SpawnY` de `Mapa` são exportados e mutáveis por chamadores com `*Mapa`. |
| TD-004 | US-01 | `internal/render/compositor.go:96-107` | LOW | open | `MisturarRGB` (`BlendHcl`) por célula visível — monitorar no `BenchmarkRenderFrame` (`< 2ms/frame`) na US-02. |
