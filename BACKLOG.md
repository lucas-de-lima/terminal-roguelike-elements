# BACKLOG — `terminal-roguelike-elements` (V1)

> **Status:** `CONFIRMED` (aprovado pelo operador no fechamento do Onboarding)
> **Escopo:** V1 — Fundação, Motor Visual TrueColor Animado & Run Completa de 3 Andares
> **Equilíbrio V1:** ~65–70% Espetáculo Visual & Game Feel / ~30–35% Gameplay
> **Modo de Runtime Local:** `full_local` (binário único Go, zero dependências externas/serviços)

---

## Mapa de Dependências & Cobertura de Segurança

```text
US-01 (Higiene + Walking Skeleton 30 FPS + CellBuffer)
  └── US-02 (Atmosfera Viva, Shimmer ultrathink, Iluminação & 3 Biomas)
        └── US-03 (Matriz 3 Classes × 5 Elementos & Menu Animado)
              └── US-04 (Combate em Tempo Real no Grid + IA Telegrafada + Poção)
                    └── US-05 (VFX "Fator Uau": Braille, Dano Flutuante, Shake, Hitstop, HUD Shimmer)
                          └── US-06 (Progressão 3 Andares: Level Up, Marcos, Loja, Portal, Boss Final & Finais)
                                └── US-07 (Benchmarks <2ms/<30KB, E2E TUI Completo & Release V1)
```

| Controle `SECURITY-BASELINE.md` | Histórias Mapeadas |
|---|---|
| **`AC-SEC-01`** Sanitização Terminal (Anti-ANSI/OSC) | `US-01` (implementação + testes de payload), `US-07` (validação E2E/snapshot) |
| **`AC-SEC-02`** Limites CLI, Viewport e Simulação | `US-01` (`--fps`, `--seed`, `80×24..300×120`, `dt <= 100ms`), `US-05` (pool partículas `<= 512`), `US-07` (E2E de borda) |
| **`AC-SEC-03`** Restauração de Terminal & Determinismo | `US-01` (`WithAltScreen()`, sem `WithoutCatchPanics()`, `stderr`, `math/rand/v2`), `US-06` (replay determinístico por seed) |
| **`AC-SEC-04`** Supply Chain & Release Reproduzível | `US-01` (destracker `rogue-like.exe`, `.gitignore`, `go mod tidy`/`verify`), `US-07` (`govulncheck`, `-trimpath -ldflags="-s -w"`, `SHA256SUMS.txt`) |
| **`AC-SEC-05`** Fronteira Offline V1 (Zero Rede/Disco) | `US-01` (estrutura limpa offline), `US-07` (auditoria de imports + gatilho `T2` documentado) |

---

## US-01 — Higiene de Repositório, Arquitetura em 3 Pacotes & Walking Skeleton Jogável
- **Tier:** `T1`
- **Dependências:** Nenhuma
- **Objetivo de Valor:** Higienizar o repositório brownfield, substituir o monolito `package main` pela arquitetura limpa (`main.go`, `internal/jogo`, `internal/render`, `internal/tui`) e entregar um **Walking Skeleton jogável em 30 FPS**: o jogador abre o binário em alt-screen, vê um mapa `80×40` renderizado em TrueColor 24-bit sem emojis no `CellBuffer` e caminha livremente com resposta imediata (input buffer 1-slot) e guardas de terminal ativas.
- **Critérios de Aceitação:**
  - `AC-01.1`: `rogue-like.exe` removido do índice Git (`git rm --cached`), `.gitignore` higienizado com `#` ignorando `*.exe`, `dist/`, `coverage.out`, `.env*`, `.harness/runs/`, `.harness-local/`; `go mod tidy` e `go mod verify` promovem `go-colorful` e `termenv` sem adicionar novas dependências externas (`AC-SEC-04`).
  - `AC-01.2`: Estrutura de pacotes criada (`main.go`, `internal/jogo`, `internal/render`, `internal/tui`) com `internal/jogo` **zero imports** de `bubbletea`, `lipgloss`, `termenv` ou pacotes de rede/disco (`AC-SEC-05`); arquivos legados do monolito removidos/substituídos sem código morto no build.
  - `AC-01.3`: `CellBuffer` 2D contíguo com compressão SGR intra-frame (`\x1b[38;2;...m` / `\x1b[48;2;...m` apenas em mudanças, `\x1b[0m` no fim de cada linha) e sanitização bloqueando/substituindo runas `C0`, `DEL` e `C1` (`AC-SEC-01`). Zero emojis no grid (apenas glifos 1-coluna determinísticos).
  - `AC-01.4`: Loop 1:1 rodando a **30 FPS padrão** (configurável via `--fps` em `[15, 60]`), `--seed` aceitando semente determinística via `math/rand/v2` (`NewPCG`), `dt <= 100ms`, `tea.WithAltScreen()`, sem `tea.WithoutCatchPanics()`, e erros de CLI escritos em `os.Stderr` com exit code `!= 0` (`AC-SEC-02`, `AC-SEC-03`).
  - `AC-01.5`: Guarda de viewport exibindo aviso amigável abaixo de `80×24`, aplicando *clamp* máximo de `300×120` células, e exibindo aviso não-bloqueante/amigável quando executado em terminal sem TrueColor (`termenv`/`COLORTERM`/`WT_SESSION`) (`AC-SEC-02`).
  - `AC-01.6`: Jogador navega no mapa via teclado (`WASD`/setas) com **input buffer 1-slot (*last-wins*, TTL ~120ms)** descartando *key-repeat flood* sem efeito patinação, e encerra limpo (`q`/`Ctrl+C`) restaurando o terminal (`AC-SEC-03`).
- **Testes Obrigatórios:**
  - Unitários `internal/render`: sanitização de payloads OSC 52 (`\x1b]52;c;...\x07`) e CSI (`\x1b[2J`), compressão SGR e reset `\x1b[0m` por linha (`AC-SEC-01`).
  - Unitários `main`/`internal/tui`: bordas CLI (`--fps=0/-5/9999`, `--seed=invalido`), `WindowSizeMsg{0,0}/{-1,-1}/{79,23}/{10000,10000}`, clamp `dt <= 100ms`, detecção TrueColor e comportamento do input buffer 1-slot (`AC-SEC-02`, `AC-SEC-03`).
  - Unitário `internal/jogo`: determinismo do mapa/spawn com mesma `--seed`.
  - Gate local: `go vet ./...`, `go test ./...`, `go build ./...`.

---

## US-02 — Atmosfera Viva, Shimmer `ultrathink`, Iluminação Radial & 3 Biomas Distintos
- **Tier:** `T1`
- **Dependências:** `US-01`
- **Objetivo de Valor:** Transformar o mapa jogável do Walking Skeleton em uma masmorra TrueColor visualmente viva: 3 biomas distintos sorteados sem repetição por run, conectividade garantida por Flood-Fill, névoa de guerra com iluminação radial dinâmica, shimmer 24-bit estilo `ultrathink` em elementos do cenário e HUD compacto ao vivo integrado ao `CellBuffer`.
- **Critérios de Aceitação:**
  - `AC-02.1`: `internal/jogo/mapa.go` gera mapas determinísticos para **3 biomas distintos sem repetição** ao longo dos 3 andares da run (ex.: *Forja Abissal*, *Pântano Miasmático*, *Cripta Glacial*), com salas, corredores, paredes, obstáculos, zonas de perigo/miasma, baús e ponto de Boss.
  - `AC-02.2`: Validação por **Flood-Fill** garante que 100% dos pontos navegáveis essenciais (spawn, baús e zona do Boss) são alcançáveis a partir do jogador — regenerando ou conectando automaticamente em caso de ilha isolada.
  - `AC-02.3`: `internal/render/shimmer.go` implementa gradientes 24-bit animados via interpolação HCL/Lab (`go-colorful`) estilo `ultrathink`, aplicados a tiles vivos do bioma (lava, miasma, água, cristais e portal).
  - `AC-02.4`: `internal/render/iluminacao.go` aplica **iluminação radial dinâmica** centrada no jogador com *falloff* suave de cor/luminosidade, diferenciando células visíveis agora, células já exploradas (névoa escurecida) e células não descobertas.
  - `AC-02.5`: HUD compacto ao vivo renderizado diretamente no `CellBuffer` (sem `lipgloss` por célula) exibindo bioma atual, andar (`1/3`), HP, posição/bússola para o Boss e indicador discreto de controles.
- **Testes Obrigatórios:**
  - Unitários `internal/jogo`: sorteio de 3 biomas sem repetição em N seeds; Flood-Fill comprovando 100% de alcançabilidade spawn → baús → Boss em múltiplas seeds.
  - Unitários `internal/render`: variação temporal do shimmer 24-bit, falloff radial de iluminação/névoa e invariante de largura 1-coluna (zero emojis no frame).
  - Sanity benchmark inicial (`BenchmarkRenderFrame` em `120×40`) acompanhando `< 2ms/frame` e `< 30 KB/frame`.

---

## US-03 — Matriz Composicional `3 Classes × 5 Elementos` & Menu de Criação Animado
- **Tier:** `T1`
- **Dependências:** `US-02`
- **Objetivo de Valor:** Entregar a tela inicial e o Menu de Criação de Personagem com estética premium (shimmer `ultrathink` + modal `lipgloss` pausado), cobrindo todas as **15 combinações (3 classes × 5 elementos)** sem combinações órfãs e entrando diretamente no 1º andar com identidade mecânica e visual própria.
- **Critérios de Aceitação:**
  - `AC-03.1`: `internal/jogo/catalogo.go` define de forma imutável (zero globais mutáveis, zero *string-typing*) os **3 arquétipos de classe** (*Guerreiro*, *Mago Elementalista*, *Ladino*) com atributos-base e 3 habilidades de classe distintas + ataque básico, e as **5 infusões elementais** (*Fogo, Vento, Raio, Terra, Água*) com ciclo de vantagem/desvantagem ±30% (`Fogo > Vento > Raio > Terra > Água > Fogo`), paleta TrueColor 24-bit e efeito assinatura por elemento.
  - `AC-03.2`: Todas as 15 combinações `3×5` são instanciáveis via `NovaRun(ConfigRun)` com nomes, descrições, paletas e modificadores coerentes — zero combinações órfãs ou *placeholders*.
  - `AC-03.3`: Menu inicial e seleção de Classe + Elemento renderizados com `lipgloss` (tela pausada) + cabeçalho com shimmer animado `ultrathink`, navegação teclado-first (setas/WASD + Enter), exibindo prévia clara de atributos, vantagens elementais e habilidades antes de iniciar a run.
  - `AC-03.4`: Em `EstadoMenu`, a simulação do mundo permanece congelada enquanto o relógio visual continua animando o shimmer.
- **Testes Obrigatórios:**
  - Unitários `internal/jogo`: cobertura exaustiva da matriz 3×5 (15/15 combinações válidas), tabela completa do ciclo elemental ±30% (25 pares) e imutabilidade do catálogo.
  - Teste TUI (`internal/tui`): navegação completa no Menu (`EstadoMenu → EstadoExploracao` sem avançar ticks do mundo no menu).

---

## US-04 — Combate em Tempo Real no Grid, IA Telegrafada & Poção Funcional
- **Tier:** `T1`
- **Dependências:** `US-03`
- **Objetivo de Valor:** Concretizar a nova alma da gameplay: combate em tempo real diretamente no mapa (sem tela separada), com ataques direcionais + auto-mira suave em cone, habilidades `1–3` com cooldown, inimigos com IA telegrafada justa no grid, zonas de perigo e poção (`h`) funcional. *(Inclui checkpoint de playtest da mira no teclado.)*
- **Critérios de Aceitação:**
  - `AC-04.1`: Combate 100% integrado ao mapa em tempo real: `Espaço` executa ataque básico e `1–3` executam habilidades da classe/elemento com cooldown independente, mirando na **última direção de movimento + auto-mira suave em cone** para o inimigo mais próximo dentro do alcance.
  - `AC-04.2`: Cálculo de combate aplica multiplicador elemental ±30%, chance/dano de crítico e o **efeito assinatura** de cada um dos 5 elementos, sem mutação de estado fora de `internal/jogo`.
  - `AC-04.3`: Inimigos comuns e mini-bosses operam na FSM **`Patrulha → Perseguição → Telegrafia → Ataque → Recuperação`**, renderizando claramente as células telegrafadas no mapa antes do golpe para permitir esquiva tática no grid.
  - `AC-04.4`: Zonas de perigo/miasma aplicam dano periódico com cadência justa; tecla **`h`** consome poção e recupera HP diretamente no mapa (corrigindo o bug legado onde `h` era inalcançável).
  - `AC-04.5`: `internal/jogo/eventos.go` emite um **Event Stream tipado (`[]Evento`)** por tick pronto para alimentar VFX na `US-05` e áudio na V2.
- **Testes Obrigatórios:**
  - Unitários `internal/jogo`: mira em cone + última direção, cooldowns `1–3`, aplicação dos 5 efeitos assinatura e ±30%, transições completas da FSM inimiga, dano em zona de perigo e uso da poção (`h`) no mapa.
  - Teste de contrato: verificação dos eventos emitidos em `[]Evento` para cada ação de combate.

---

## US-05 — VFX & Game Feel ("Fator Uau"): Partículas Braille, Dano Flutuante, *Screen Shake*, *Hitstop* & HUD Shimmer
- **Tier:** `T1`
- **Dependências:** `US-04`
- **Objetivo de Valor:** Entregar o grande diferencial da V1 conectando o `[]Evento` de combate ao motor visual 24-bit com partículas Braille (com fallback geométrico), números de dano flutuantes, *screen shake*, *hitstop* e HUD ao vivo com shimmer elemental.
- **Critérios de Aceitação:**
  - `AC-05.1`: `internal/render/particulas.go` implementa pool pré-alocado com **teto rígido `<= 512` partículas** (`AC-SEC-02`) usando glifos **Braille (`U+2800..U+28FF`)** para partículas esparsas, com **fallback geométrico (`· ∙ • ✦`)** configurável/seguro.
  - `AC-05.2`: **Números de dano flutuantes** sobem e desaparecem suavemente sobre o grid, com distinção cromática clara entre dano normal, crítico, super efetivo (+30%), pouco efetivo (-30%) e cura.
  - `AC-05.3`: ***Screen shake*** (dentro dos limites do buffer, sem corromper bordas) e ***hitstop*** breve integrados ao loop de render/simulação.
  - `AC-05.4`: HUD ao vivo evoluído no `CellBuffer` com **shimmer elemental** na barra de HP/XP, ícones geométricos de cooldown das habilidades `1–3`, contador de poções (`h`), ouro e indicador visual de *status effects* ativos.
- **Testes Obrigatórios:**
  - Unitários `internal/render`: stress test disparando > 2.000 eventos garantindo pool `<= 512` (`AC-SEC-02`), ausência de out-of-bounds durante *screen shake*, ciclo de vida de números flutuantes e modo fallback geométrico sem Braille.
  - Sanity benchmark (`BenchmarkRenderFrame` em `120×40` com partículas/shake ativos) verificando `< 2ms/frame` e `< 30 KB/frame`.

---

## US-06 — Progressão Completa da Run: Level Up, Marcos, Loja, Portal, Boss Final & Telas Finais
- **Tier:** `T1`
- **Dependências:** `US-04`, `US-05`
- **Objetivo de Valor:** Fechar a jornada completa de 3 andares da V1: coleta de baús/XP/ouro, Level Up, Marcos de Atributos (a cada 5 níveis), Boss de andar que abre imediatamente o Portal de Descida, Loja do Mercador do Abismo entre andares (com pausa automática), Boss Final no 3º andar e telas de Vitória e Game Over com reinício limpo.
- **Critérios de Aceitação:**
  - `AC-06.1`: Baús interativos concedem ouro/poções/bônus; abater inimigos concede XP e ouro; subir de nível abre **Level Up** e, a cada 5 níveis, **Marco de Atributos**, ambos com **pausa automática obrigatória** da simulação enquanto o shimmer visual permanece ativo.
  - `AC-06.2`: Cada andar possui um **Boss do andar** com padrões telegrafados dedicados; derrotar o Boss **abre imediatamente o Portal de Descida** (eliminar inimigos comuns é opcional como risco/recompensa).
  - `AC-06.3`: Entrar no Portal nos andares 1 e 2 abre a **Loja do Mercador do Abismo** (modal `lipgloss` com pausa automática) permitindo comprar poções e upgrades com ouro coletado antes de descer para o próximo bioma distinto.
  - `AC-06.4`: No 3º andar, derrotar o **Boss Final** dispara a tela de **Vitória**; HP `<= 0` dispara a tela de **Game Over** — ambas exibindo estatísticas da run (classe, elemento, andar, abates, nível, seed) e permitindo iniciar nova run limpa (`Enter`/`r`) ou sair (`q`).
  - `AC-06.5`: Replay headless determinístico com `--seed` fixa reproduz exatamente os mesmos estados até `EstadoVitoria` e `EstadoGameOver` (`AC-SEC-03`).
- **Testes Obrigatórios:**
  - Unitários `internal/jogo`: abertura imediata do Portal ao derrotar Boss com inimigos comuns vivos, pausa automática em `EstadoLevelUp`/`EstadoMarco`/`EstadoLoja`, compras válidas/inválidas na Loja, transição dos 3 andares sem repetir bioma e disparo de `EstadoVitoria` / `EstadoGameOver`.
  - Integração Headless (`internal/jogo`): simulação determinística completa por seed fixa cobrindo caminho até `EstadoVitoria` e caminho até `EstadoGameOver` (`AC-SEC-03`).

---

## US-07 — Hardening de Performance, E2E/Snapshot TUI Completo & Empacotamento de Release V1
- **Tier:** `T1`
- **Dependências:** `US-06`
- **Objetivo de Valor:** Comprovar todas as metas de performance, qualidade visual, segurança e distribuição para fechar a V1 com **1 binário executável zero-instalação** pronto para amigos e portfólio.
- **Critérios de Aceitação:**
  - `AC-07.1`: `BenchmarkRenderFrame` em `internal/render` (`120×40` com iluminação, shimmer, partículas e HUD ativos) comprova **`< 2ms/frame`** e **`< 30 KB/frame`** serializados.
  - `AC-07.2`: Suite **E2E / Snapshot TUI headless** (`internal/tui`) cobre: guarda `< 80×24`, clamp `300×120`, aviso em terminal sem TrueColor, jornada completa `Menu → Mapa → Combate/Poção → Level Up/Loja → Portal → Boss Final → Vitória/Game Over`, detecção **anti-mojibake** (`/(Ã[£§©­³¡¢ªº]|â€|\uFFFD)/`) e validação de largura determinística de colunas (zero emojis no grid e zero controles mortos nos modais).
  - `AC-07.3`: Verificação de cadeia de suprimentos e fronteira offline executadas: `go mod tidy`, `go mod verify`, `go vet ./...`, `govulncheck ./...` (ou registro explícito `unverified_offline`), auditoria estática confirmando **zero imports de rede (`net`, `net/http`, `wish`) e zero escrita persistente em disco** (`AC-SEC-04`, `AC-SEC-05`).
  - `AC-07.4`: Build reproduzível de release gerado com `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w"` (Windows `amd64` e Linux `amd64`), sem paths locais embutidos no binário, acompanhado de `SHA256SUMS.txt` (`AC-SEC-04`) e pronto para inspeção do operador (`--mvp-close`).
- **Testes Obrigatórios:**
  - Benchmarks: `go test -bench=BenchmarkRenderFrame -benchmem ./internal/render`.
  - E2E/Snapshot TUI: `go test -v ./internal/tui`.
  - Suite completa + verificação de build/checksums via `.harness/runner.mjs`.

---

## US-08 — Polimento de Playtest V1: Bússola Dinâmica, Cristais Coletáveis, Identidade Visual, Lockout de Modais, Perigos & Salas
- **Tier:** `T1`
- **Dependências:** `US-07`
- **Origem:** Feedback direto do playtest do operador na V1 (`homolog`)
- **Objetivo de Valor:** Corrigir o bug da bússola do Boss, tornar cristais coletáveis (XP + ouro), dar identidade visual marcante a jogador/criaturas/Bosses (incluindo Bosses multi-célula `3×2` + barra de vida dedicada), impedir seleção acidental em modais via *input lockout*, tornar pisos de perigo punitivos com DoT residual, ampliar moderadamente as salas com poças coesas de perigo e mitigar a sensação de atraso de *key-repeat* no movimento.
- **Critérios de Aceitação:**
  - `AC-08.1` (Bússola Dinâmica do Boss): `Compositor` rastreia em tempo real a coordenada atual `(in.X, in.Y)` do `TierBoss` vivo em `motor.Inimigos()` (com fallback para `mapa.BossPonto` se necessário), atualizando seta e distância conforme o Boss se move; após derrota, alterna para o Portal (`◈`).
  - `AC-08.2` (Cristais Coletáveis): `CelulaCristal` (`◆`/`✦`) passa a ser caminhável e coletável ao pisar (converte para `CelulaChao`, concede **XP + ouro** e emite `EventoCristalColetado` com explosão de partículas brilhantes e texto flutuante), mantendo paredes (`█`) e pilares/obstáculos (`▓`) sólidos.
  - `AC-08.3` (Identidade Visual sem Emojis):
    - Jogador exibido com glifo icônico por classe (ex.: Guerreiro `⛨`/`▲`, Mago `✦`/`❖`, Ladino `◈`/`▸`) + indicador sutil de direção + aura elemental;
    - Inimigos comuns e Mini-Bosses com silhuetas Unicode distintas por bioma/tier (saindo das letras genéricas `e`/`M`);
    - **Bosses multi-célula (`3×2` ou `2×2` em blocos `▀▄█` + olhos brilhantes + shimmer)** no grid + **barra de vida dedicada do Boss** no topo quando ele estiver visível no campo de visão;
    - Textura sutil de piso (`·`, `,`, `˙`) e baús estilizados (`▣`), mantendo 100% glifos de 1 coluna determinística (zero emojis).
  - `AC-08.4` (*Input Lockout* em Modais): ao abrir `EstadoLevelUp`, `EstadoMarco`, `EstadoLoja`, `EstadoVitoria` ou `EstadoGameOver`, aplicar trava de entrada de **`~450ms`** ignorando teclas de confirmação acidental; em `EstadoLevelUp` e `EstadoMarco`, remover `Espaço` como confirmação direta (usar `Enter` ou `1–3` após a trava) para evitar seleção acidental durante combate frenético.
  - `AC-08.5` (Piso de Perigo Punitivo + DoT Residual): pisar em `CelulaPerigo` aplica **dano imediato** (com janela curta de proteção entre ticks ~450–500ms) **+** aplica **DoT curto residual** (~1.5s, 2–3 ticks adicionais de queimadura/miasma/gelo com partículas e dano flutuante mesmo após sair do tile).
  - `AC-08.6` (Salas Maiores + Poças Coesas): manter corredores estreitos de masmorra, ampliar moderadamente as dimensões das salas e gerar **poças coesas** de `CelulaPerigo` (clusters contíguos em vez de tiles isolados espalhados), preservando margem de manobra e 100% conectividade Flood-Fill.
  - `AC-08.7` (Resposta de Movimento & Orçamento): melhorar a fluidez/responsividade de movimento respeitando limites de terminal e `CGO_ENABLED=0` (sem "efeito patinação" FIFO e mantendo `BenchmarkRenderFrame` `< 2ms/frame` e `< 30 KB/frame`), documentando com transparência qualquer limite residual de *key-repeat* do SO.
- **Testes Obrigatórios:**
  - Unitários `internal/jogo`: coleta de `CelulaCristal` (XP + ouro + anti-double-collect), dano imediato ao pisar em `CelulaPerigo` + ticks de DoT residual após sair do tile, salas com poças coesas + Flood-Fill 100% alcançável.
  - Unitários `internal/render`: bússola acompanha movimento dinâmico do `TierBoss` vivo, renderização de Boss multi-célula + barra de HP dedicada quando visível, zero emojis / 1-coluna, `TestOrcamentoBytesPorFrameConPTY` (`< 30 KB/frame`) e `BenchmarkRenderFrame` (`< 2 ms/frame`).
  - Unitários `internal/tui`: *input lockout* de ~450ms bloqueando seleção imediata ao abrir `EstadoLevelUp`/`EstadoMarco`/`EstadoLoja`/`EstadoVitoria`/`EstadoGameOver` e liberando após o intervalo; `Espaço` não confirma acidentalmente em `EstadoLevelUp`/`EstadoMarco`.
  - Gate local: `go vet ./...`, `go test -v ./...`, `go build ./...`, recompilação de release em `dist/` + `SHA256SUMS.txt`.
