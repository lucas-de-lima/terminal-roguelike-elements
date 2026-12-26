# PROFILE — `terminal-roguelike-elements`

> **Status:** `CONFIRMED`
> **Working Title:** `terminal-roguelike-elements` (`project_name_status: provisional`)
> **Idioma:** `docs_language: pt-BR` | `code_language: pt-BR`
> **`local_runtime_mode`:** `full_local`

---

## 1. Stack & Dependências (`CONFIRMED`)

- **Linguagem / Runtime:** Go (`go 1.25.5` piso mínimo no `go.mod`; validado localmente em `go1.27.2 windows/amd64`).
- **Módulo Go:** `module rogue-like` (mantido provisoriamente até definição do nome oficial).
- **Dependências Diretas (política Vanilla-First — zero novas deps externas na V1):**
  - `github.com/charmbracelet/bubbletea v1.3.10` (lifecycle TUI, AltScreen, teclado, ticks)
  - `github.com/charmbracelet/lipgloss v1.1.0` (telas/modais pausados)
  - `github.com/lucasb-eyer/go-colorful v1.2.0` (promovida de `// indirect` para interpolação HCL/Lab no `shimmer`)
  - `github.com/muesli/termenv v0.16.0` (promovida de `// indirect` para detecção de perfil TrueColor)
- **Alvo de Terminal Oficial:** Terminais modernos com TrueColor 24-bit e Unicode padrão (Windows Terminal, iTerm2, Kitty, WezTerm, Alacritty, terminal integrado do VS Code), resolução mínima `80×24`.

---

## 2. Comandos de Verificação & Build (`runner.mjs`)

- **Higiene de módulos:** `go mod tidy` e `go mod verify`
- **Análise estática:** `go vet ./...`
- **Testes automatizados:** `go test -v ./...` *(e `go test -race ./...` quando CGO/gcc disponível)*
- **Benchmarks de render:** `go test -bench=BenchmarkRenderFrame -benchmem ./internal/render` *(metas: `< 2ms/frame` e `< 30 KB/frame` em `120×40`)*
- **Build local:** `go build -o dist/roguelike.exe .`
- **Build de release (reproduzível, zero paths locais):**
  - Windows: `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o dist/terminal-roguelike-elements-windows-amd64.exe .`
  - Linux: `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/terminal-roguelike-elements-linux-amd64 .`
- **Segurança de dependências (antes do release V1):** `govulncheck ./...` + geração de `SHA256SUMS.txt`.

---

## 3. Higiene de Repositório

- Destracker o binário legado `rogue-like.exe` (`git rm --cached rogue-like.exe`).
- Corrigir `.gitignore` (substituir comentários HTML por `#` e ignorar `*.exe`, `dist/`, `coverage.out`, `.env*`, `.harness/runs/`, `.harness-local/`).
- Remote Git observado: `origin` → `git@github.com:lucas-de-lima/terminal-roguelike-elements.git`.
