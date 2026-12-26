# SECURITY-BASELINE — `terminal-roguelike-elements`

> **Status:** `CONFIRMED` (Shift-Left `security-specialist`, aprovado pelo operador)
> **Escopo:** V1 — Binário Go CLI/TUI single-player, 100% local e offline
> **Status de Advisories (`go.mod`):** `unverified_offline` (executar `govulncheck ./...` antes do release da V1)

---

## 1. Superfície de Ataque & Classificação de Dados (LGPD / PII)
- **Dados:** Zero PII, zero coleta de dados pessoais (LGPD não acionada), zero telemetria, zero rede, zero banco de dados, zero contas/autenticação e zero persistência em disco na V1.
- **Controles `N/A` na V1:** SQLi, XSS/CSP, CSRF, JWT/RLS, SSRF, IAM de nuvem, pagamentos.
- **Superfície Real na V1:** (1) saída ANSI/OSC para o emulador de terminal; (2) entradas locais (`--fps`, `--seed`, `tea.WindowSizeMsg`, teclado); (3) cadeia de suprimentos (`go.mod`/`go.sum`) e integridade do binário distribuído.

---

## 2. Mitigações Obrigatórias (STRIDE + Sharp Edges + Insecure Defaults)

1. **Anti-ANSI/OSC Injection:** `CellBuffer` (`internal/render`) rejeita ou substitui runas de controle `C0` (`< 0x20`), `DEL` (`0x7F`) e `C1` (`0x80–0x9F`, incluindo `\x1b` e `\x07`). Sequências SGR 24-bit são emitidas exclusivamente pelo serializador tipado.
2. **Bounds Rígidos de CLI, Viewport e Simulação (Anti-DoS/OOM):**
   - `--fps` validado estritamente em `[15, 60]` (padrão `30`); inválido → erro amigável em `os.Stderr` + exit code != `0`.
   - `--seed` validado com erro limpo em sintaxe inválida.
   - `tea.WindowSizeMsg` com guarda mínima `80×24` e *clamp* máximo `300×120` células.
   - `dt <= 100ms` e pool de partículas com teto rígido `<= 512`.
3. **Restauração Segura do Terminal & Fim do RNG Global:**
   - `tea.WithAltScreen()` obrigatório; proibido `tea.WithoutCatchPanics()` em produção.
   - Erros fatais escritos em `os.Stderr`; RNG local via `math/rand/v2` (zero `rand.Seed` global).
4. **Supply Chain & Build Reproduzível (3-Gate Vetting):**
   - Zero novas dependências externas na V1 (promover apenas `go-colorful` e `termenv` já em `go.sum`).
   - Executar `go mod tidy`, `go mod verify` e `govulncheck ./...` antes do release V1.
   - Destracker `rogue-like.exe` do Git e atualizar `.gitignore` (`*.exe`, `dist/`, `.env*`).
   - Release compilado com `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w"` + `SHA256SUMS.txt`.
5. **Boundary Guard Pós-V1 (V2 / P2):**
   - Qualquer introdução futura de rede/SSH (`charmbracelet/wish`), persistência em disco (save/load) ou scripting/modding dispara obrigatoriamente uma **Re-auditoria de Segurança `T2`** antes da implementação.

---

## 3. Critérios Obrigatórios de Backlog (`AC-SEC-*`)

- **`AC-SEC-01` — Sanitização Terminal (Anti-ANSI/OSC Injection):** `CellBuffer` bloqueia/substitui `C0`/`DEL`/`C1`; testes unitários com payloads OSC 52 (`\x1b]52;c;...\x07`) e CSI (`\x1b[2J`) comprovam ausência de injeção no output.
- **`AC-SEC-02` — Limites de CLI, Viewport e Simulação:** `--fps` em `[15, 60]`, `--seed` validado, viewport `80×24..300×120`, `dt <= 100ms`, partículas `<= 512`, cobertos por testes de borda (`fps=0/-5/9999`, `WindowSizeMsg{0,0}/{-1,-1}/{10000,10000}`).
- **`AC-SEC-03` — Restauração de Terminal & Determinismo:** `WithAltScreen()`, sem `WithoutCatchPanics()`, erros em `stderr`, RNG determinístico por `--seed` sem mutação global.
- **`AC-SEC-04` — Supply Chain & Release:** `rogue-like.exe` fora do Git, `.gitignore` higienizado, `go mod tidy`/`verify`, `govulncheck ./...` (ou `unverified_offline` explícito), build `-trimpath -ldflags="-s -w"` sem paths locais + `SHA256SUMS.txt`.
- **`AC-SEC-05` — Fronteira Offline V1:** Zero imports de rede (`net`, `net/http`, `wish`) e zero escrita persistente em disco na V1; gatilho `T2` documentado para expansões futuras.
