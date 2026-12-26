# PRODUCT-BRIEF — `terminal-roguelike-elements`

> **Status:** `CONFIRMED` (aprovado pelo operador após Pass 0 + revisão do `challenger-specialist`)
> **Working Title:** `terminal-roguelike-elements` (`project_name_status: provisional` — nome oficial será definido em momento oportuno futuro)
> **Idioma:** `docs_language: pt-BR` | `code_language: pt-BR`
> **Natureza:** Projeto brownfield em retomada (Go + Bubble Tea + Lip Gloss)

---

## 1. Visão & Proposta de Valor

Criar um **Action-Roguelike de Exploração Elemental no terminal** que eleve o artesanato de TUI (*terminal craft*) ao nível de fazer quem testa perguntar: *"isso está rodando num terminal mesmo?"*.

O diferencial do produto é unir **espetáculo visual e *game feel* em tempo real** (gradientes 24-bit, shimmer elemental inspirado em micro-animações modernas como o `ultrathink` do Claude Code, partículas, iluminação dinâmica e *screen shake*) à **exploração de masmorra e sinergia elemental** já presentes na base original — entregue em **um único executável sem instalador**.

### Estratégia de Equilíbrio por Fase (`CONFIRMED`)
- **V1 (Retomada — Fundação & Fator Uau):** **~65%–70% Espetáculo Visual & Game Feel / ~30%–35% Gameplay** — travar o novo paradigma de combate em tempo real sobre grid discreto, construir o motor visual TrueColor animado e fechar uma run completa e polida de 3 andares.
- **V2 (Profundidade):** **~30% Visual (refino) / ~70% Gameplay** — expandir buildcraft, kits exclusivos de habilidades, variedade de inimigos, eventos e rejogabilidade sobre a fundação já validada na V1.

---

## 2. Contexto Atual do Repositório (`OBSERVED`)

- **Base existente (`go.mod`, 9 arquivos `.go` em `package main`):** Go `1.25.5`, `bubbletea v1.3.10`, `lipgloss v1.1.0`.
- **Sistemas já prototipados (`OBSERVED`):** Menu de 3 classes (*Guerreiro*, *Mago Elementalista*, *Ladino*) × 5 elementos com ciclo de ±30% (`Fogo > Vento > Raio > Terra > Água > Fogo`); mapa `80×40` com câmera `30×12`, névoa de guerra radial, 4 biomas, zonas de perigo/miasma, baús, patrulha aleatória e bússola; combate em tela separada por turnos, bosses/mini-bosses, Level Up, Marcos a cada 5 níveis e Loja do Mercador do Abismo.
- **Lacunas observadas (`OBSERVED`):** Renderização estática sem ticks (`Init() == nil`), sem `WithAltScreen()`, `lipgloss` concatenado célula-a-célula com emojis no grid, apenas 4 skills globais (`habilidades.go`), biomas sorteados com repetição (`mapa.go`) e tecla `h` de poção inalcançável no mapa (`mapa.go`).

---

## 3. Alma da Gameplay (`CONFIRMED`)

**Gênero:** *Action-Roguelike de Exploração Elemental em Tempo Real sobre Grid Discreto*.

- **Preservado da alma original:**
  - Exploração de masmorra procedural andar por andar, com névoa de guerra, biomas distintos, zonas de perigo, baús, inimigos distribuídos pelo mapa, mini-bosses, Boss do andar, portal de descida e Loja do Mercador do Abismo entre andares.
  - Identidade tática de **3 classes × 5 elementos** (`Fogo > Vento > Raio > Terra > Água > Fogo`), com críticos, Level Up e Marcos de atributos.
- **Mudança estrutural:**
  - **Fim da tela de combate separada:** todo combate ocorre **direto no mapa em tempo real sobre grid discreto** (movimento célula-a-célula responsivo com *input buffering* / dash + telegrafias claras e camada de animações/partículas contínuas por cima, respeitando a natureza de input do terminal sem depender de `KeyUp` / física sub-pixel).
  - **Sem hordas infinitas por cronômetro:** não é clone de *Vampire Survivors*; encontros nascem da exploração do andar.
  - **Mira e ataque no teclado (`CONFIRMED`):** ataque/habilidade na **última direção de movimento** + **auto-mira suave em cone** para o inimigo mais próximo (`Espaço` ataque básico, `1–3` habilidades com cooldown). *(Nota para playtest: caso fique difícil demais na prática, avaliar modo alternativo de auto-ataque no inimigo mais próximo.)*
  - **Abertura do portal (`CONFIRMED`):** derrotar o **Boss do andar** já abre o portal para o próximo andar; eliminar inimigos comuns funciona como risco/recompensa para XP, ouro e upgrades (permitindo inclusive autodesafio de ir direto ao Boss).
  - **Pausa automática obrigatória (`CONFIRMED`):** abrir Level Up, Marco de Atributos ou Loja pausa o tempo do mapa automaticamente.

---

## 4. Requisitos de Experiência Visual & Terminal (`CONFIRMED`)

- **Zero-Atrito de Distribuição:** **1 único binário Go executável**, sem instalador e sem exigir instalação de Nerd Fonts ou troca de terminal pelo jogador.
- **Target Oficial de Terminal:** Terminais modernos com **TrueColor (24-bit)** e **Unicode padrão** (Windows Terminal, iTerm2, Kitty, WezTerm, Alacritty, terminal integrado do VS Code), com **resolução mínima `80×24`** e **aviso amigável** caso aberto em terminal legado (ex.: `conhost.exe` sem TrueColor) ou janela abaixo do mínimo.
- **Padrão Gráfico:** Blocos (`█ ▀ ▄ ░ ▒ ▓`), box-drawing (`╭─╮`), formas geométricas (`◆ ✦ ●`) e Braille (`⣿`) para partículas finas, substituindo emojis inconsistentes no grid.
- **Motor Visual Animado:** **30 FPS garantidos** (com 60 FPS como teto/stretch se validado sem flicker), usando alt-screen responsivo, shimmer/gradientes elementais estilo `ultrathink`, mundo vivo (lava/miasma/água pulsando), iluminação/névoa dinâmica, partículas de ataque/crítico/super efetivo, *screen shake* e HUD moderno.

---

## 5. Escopo & Critérios de Sucesso da V1 (`CONFIRMED`)

### Distribuição em Fases
- **Durante a V1:** Uso pessoal / laboratório local do operador.
- **Fechamento da V1:** **1 binário executável** pronto para amigos testarem e portfólio.

### Must-Have da V1 (P0)
1. **Run completa de 3 andares:** **3 biomas distintos sem repetição** + **Boss final** no 3º andar + telas de **Vitória** e **Game Over**.
2. **Combate em tempo real direto no mapa:** movimento responsivo sobre grid discreto, IA de patrulha/perseguição/ataque telegrafado, colisão/alcance, poção (`h`) funcional, pausa automática em modais e loja entre andares.
3. **Cobertura composicional `3 classes × 5 elementos`:** 3 arquétipos mecânicos de classe × 5 infusões elementais (paleta TrueColor, partículas, multiplicador ±30% e efeito assinatura por elemento) — nenhuma combinação órfã.
4. **Motor visual TrueColor animado (30 FPS garantidos / até 60 FPS):** shimmer elemental, partículas, iluminação/atmosfera por bioma, *screen shake*, transições suaves e HUD responsivo em alt-screen.
5. **Empacotamento limpo:** build reproduzível em 1 binário executável zero-instalação.

---

## 6. Anti-Goals da V1 (`CONFIRMED`)

1. Sem multiplayer / co-op (local ou online).
2. Sem campanha narrativa longa / diálogos / cutscenes textuais.
3. Sem editor de mapas, suporte a mods ou scripting externo.
4. Sem áudio / trilha sonora na V1 (arquitetura de eventos limpa para plugar depois).
5. Sem persistência em nuvem, contas ou ranking online.
6. Sem servidor SSH hospedado na V1 (avaliar `charmbracelet/wish` apenas no futuro, sem custo fixo).
7. Sem modos de horda infinita por cronômetro.
8. Sem dependência de mouse / mira por mouse na V1 (teclado-first).
9. Sem física sub-pixel contínua dependente de `KeyUp` / teclas simultâneas.
10. Sem save/load no meio da run na V1 (runs curtas de 3 andares).
11. Sem 15 árvores de habilidades totalmente exclusivas na V1 (usar matriz composicional 3×5).

---

## 7. Roadmap Pós-V1 (Estacionamento / P2)

- **V2 (~30% Visual / ~70% Gameplay):** Kits exclusivos por classe/elemento, árvore de passivas/sinergias, mais biomas/andares/bosses, eventos especiais de masmorra, seeds e balanceamento fino.
- **Futuro (P2):** Áudio/SFX opcional, escolha do nome oficial + identidade de marca, eventual acesso jogável via SSH (`wish`) se houver demanda sem custo fixo.
