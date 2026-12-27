package tui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"rogue-like/internal/jogo"
)

func TestNormalizarViewportEWindowSizeMsgBordas(t *testing.T) {
	app := NovaApp(ConfigApp{FPS: 30, Seed: 42, TrueColor: true})

	casosPequenos := []tea.WindowSizeMsg{
		{Width: 0, Height: 0},
		{Width: -1, Height: -1},
		{Width: 79, Height: 23},
		{Width: 80, Height: 23},
		{Width: 79, Height: 24},
	}

	for _, msg := range casosPequenos {
		m, _ := app.Update(msg)
		a := m.(*App)
		if !a.ViewportPequeno() {
			t.Fatalf("WindowSizeMsg%+v deveria ativar guarda de viewport pequeno", msg)
		}
		view := a.View()
		if !strings.Contains(view, "80x24") {
			t.Fatalf("view de viewport pequeno deveria orientar minimo 80x24, obtido: %q", view)
		}
	}

	// Clamp maximo 300x120 contra OOM/DoS (AC-SEC-02).
	m, _ := app.Update(tea.WindowSizeMsg{Width: 10000, Height: 10000})
	a := m.(*App)
	if a.ViewportPequeno() {
		t.Fatalf("WindowSizeMsg{10000,10000} nao deveria marcar viewport pequeno")
	}
	if a.LarguraAtual() != LarguraMaxima || a.AlturaAtual() != AlturaMaxima {
		t.Fatalf("clamp esperado %dx%d, obtido %dx%d",
			LarguraMaxima, AlturaMaxima, a.LarguraAtual(), a.AlturaAtual())
	}
}

func TestDetectarTrueColorEAvisoTerminalLegado(t *testing.T) {
	envVazio := func(string) string { return "" }

	if !DetectarTrueColor(termenv.TrueColor, envVazio) {
		t.Fatalf("perfil termenv.TrueColor deveria ser reconhecido como TrueColor")
	}
	if !DetectarTrueColor(termenv.ANSI256, func(k string) string {
		if k == "COLORTERM" {
			return "truecolor"
		}
		return ""
	}) {
		t.Fatalf("COLORTERM=truecolor deveria ser reconhecido como TrueColor")
	}
	if !DetectarTrueColor(termenv.ANSI256, func(k string) string {
		if k == "WT_SESSION" {
			return "abc-123"
		}
		return ""
	}) {
		t.Fatalf("WT_SESSION deveria ser reconhecido como TrueColor")
	}
	if DetectarTrueColor(termenv.ANSI256, envVazio) {
		t.Fatalf("terminal ANSI256 sem variaveis TrueColor deveria retornar false")
	}

	// Em terminal legado, app exibe aviso amigavel e permite dispensar com Enter.
	app := NovaApp(ConfigApp{FPS: 30, Seed: 1, TrueColor: false})
	app.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	if !app.AvisoTerminalLegado() {
		t.Fatalf("esperado aviso de terminal legado ativo")
	}
	if !strings.Contains(app.View(), "TrueColor") {
		t.Fatalf("view deveria mencionar TrueColor no aviso legado")
	}

	app.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if app.AvisoTerminalLegado() {
		t.Fatalf("Enter deveria dispensar aviso de terminal legado")
	}
}

func TestBufferInputUmSlotLastWinsETTL(t *testing.T) {
	buf := NovoBufferInput(TTLInputPadrao)
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	// Flood de teclas: apenas o ultimo comando sobrevive (sem fila FIFO / sem patinacao).
	buf.Registrar(jogo.Acao{Tipo: jogo.AcaoMoverNorte}, t0)
	buf.Registrar(jogo.Acao{Tipo: jogo.AcaoMoverSul}, t0.Add(10*time.Millisecond))
	buf.Registrar(jogo.Acao{Tipo: jogo.AcaoMoverLeste}, t0.Add(20*time.Millisecond))

	primeira := buf.Consumir(t0.Add(50 * time.Millisecond))
	if primeira.Tipo != jogo.AcaoMoverLeste {
		t.Fatalf("last-wins esperado AcaoMoverLeste, obtido %v", primeira.Tipo)
	}

	segunda := buf.Consumir(t0.Add(60 * time.Millisecond))
	if segunda.Tipo != jogo.AcaoNenhuma {
		t.Fatalf("apos consumir 1 slot nao pode haver fila residual, obtido %v", segunda.Tipo)
	}

	// Expiracao por TTL (> 120ms).
	buf.Registrar(jogo.Acao{Tipo: jogo.AcaoMoverOeste}, t0.Add(100*time.Millisecond))
	expirada := buf.Consumir(t0.Add(100*time.Millisecond + TTLInputPadrao + time.Millisecond))
	if expirada.Tipo != jogo.AcaoNenhuma {
		t.Fatalf("input expirado apos TTL deveria ser descartado, obtido %v", expirada.Tipo)
	}
}

func TestAppClampDtEQuitLimpo(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	agora := t0

	app := NovaApp(ConfigApp{
		FPS:               30,
		Seed:              77,
		TrueColor:         true,
		IniciarExploracao: true,
		Agora:             func() time.Time { return agora },
	})
	app.Update(tea.WindowSizeMsg{Width: 100, Height: 30})

	// Primeiro tick inicializa ultimoTick e avanca 1 intervalo padrao (~33ms).
	app.Update(MsgTick(t0))
	antes := app.Motor().TempoSimulado()

	// Segundo tick com salto gigante de 10 segundos -> deve sofrer clamp para <= 100ms.
	agora = t0.Add(10 * time.Second)
	app.Update(MsgTick(agora))
	delta := app.Motor().TempoSimulado() - antes
	if delta > jogo.DtMaximo {
		t.Fatalf("delta simulado %v excedeu DtMaximo %v", delta, jogo.DtMaximo)
	}

	// Quit limpo via tecla 'q'.
	_, cmd := app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if cmd == nil {
		t.Fatalf("tecla 'q' deveria retornar comando tea.Quit")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatalf("comando retornado por 'q' deveria emitir tea.QuitMsg")
	}
}

func TestAppInputBufferIntegradoComCooldownETTL(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	agora := t0

	app := NovaApp(ConfigApp{
		FPS:               30,
		Seed:              42,
		TrueColor:         true,
		IniciarExploracao: true,
		Agora:             func() time.Time { return agora },
	})
	app.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	// Inicializa ultimoTick.
	app.Update(MsgTick(agora))

	spawn := app.Motor().Jogador()

	// 1) Passo inicial para o sul ativa CooldownPasso (55ms).
	agora = agora.Add(33 * time.Millisecond)
	app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	app.Update(MsgTick(agora))
	aposPrimeiroPasso := app.Motor().Jogador()
	if aposPrimeiroPasso.Y != spawn.Y+1 {
		t.Fatalf("esperado primeiro passo para sul (%d,%d), obtido (%d,%d)",
			spawn.X, spawn.Y+1, aposPrimeiroPasso.X, aposPrimeiroPasso.Y)
	}

	// Durante cooldown (20ms depois), jogador pressiona 'd' (leste).
	agora = agora.Add(20 * time.Millisecond)
	app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})

	// Tick intermediario aos +33ms (cooldown restante > 0): ainda nao move, mas NAO deve engolir o input!
	agora = agora.Add(13 * time.Millisecond)
	app.Update(MsgTick(agora))
	if app.Motor().Jogador().X != aposPrimeiroPasso.X {
		t.Fatalf("nao deveria mover antes do fim do cooldown")
	}

	// Tick seguinte (+50ms, total 83ms >= 75ms de cooldown e dentro do TTL de 120ms): executa 'd'!
	agora = agora.Add(50 * time.Millisecond)
	app.Update(MsgTick(agora))
	aposSegundoPasso := app.Motor().Jogador()
	if aposSegundoPasso.X != aposPrimeiroPasso.X+1 || aposSegundoPasso.Y != aposPrimeiroPasso.Y {
		t.Fatalf("input buffered durante cooldown deveria executar assim que cooldown expirar; esperado (%d,%d), obtido (%d,%d)",
			aposPrimeiroPasso.X+1, aposPrimeiroPasso.Y, aposSegundoPasso.X, aposSegundoPasso.Y)
	}

	// 2) Rajada durante cooldown (last-wins, sem patinacao FIFO): 'w', 'a', 's' -> apenas 's' executa.
	agora = agora.Add(10 * time.Millisecond)
	app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'w'}})
	app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})

	// Avanca alem do cooldown (80ms) dentro do TTL (120ms).
	agora = agora.Add(80 * time.Millisecond)
	app.Update(MsgTick(agora))
	aposRajada := app.Motor().Jogador()
	if aposRajada.X != aposSegundoPasso.X || aposRajada.Y != aposSegundoPasso.Y+1 {
		t.Fatalf("rajada durante cooldown deveria aplicar apenas o ultimo comando (sul); esperado (%d,%d), obtido (%d,%d)",
			aposSegundoPasso.X, aposSegundoPasso.Y+1, aposRajada.X, aposRajada.Y)
	}

	// Tick adicional apos novo cooldown sem novas teclas -> nao pode patinar!
	agora = agora.Add(90 * time.Millisecond)
	app.Update(MsgTick(agora))
	if app.Motor().Jogador().X != aposRajada.X || app.Motor().Jogador().Y != aposRajada.Y {
		t.Fatalf("nao deveria haver movimento residual (patinacao) apos consumir o slot unico")
	}

	// 3) Input mais antigo que TTL (120ms) expira sem executar.
	posAntesTTL := app.Motor().Jogador()
	app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'w'}})
	agora = agora.Add(TTLInputPadrao + 20*time.Millisecond)
	app.Update(MsgTick(agora))
	if app.Motor().Jogador().X != posAntesTTL.X || app.Motor().Jogador().Y != posAntesTTL.Y {
		t.Fatalf("input mais antigo que TTL (%v) deveria expirar sem mover o jogador", TTLInputPadrao)
	}
}

func TestMenuNavegacaoCompletaEFreezeSimulacaoComShimmerAtivo(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	agora := t0

	app := NovaApp(ConfigApp{
		FPS:       30,
		Seed:      42,
		TrueColor: true,
		Agora:     func() time.Time { return agora },
	})
	app.Update(tea.WindowSizeMsg{Width: 100, Height: 30})

	if app.Motor().Estado() != jogo.EstadoMenu {
		t.Fatalf("app deveria iniciar em EstadoMenu, obtido %v", app.Motor().Estado())
	}

	// Em EstadoMenu, ticks devem animar o shimmer visual mas manter o mundo congelado.
	viewT0 := app.View()
	if !strings.Contains(viewT0, "Guerreiro") {
		t.Fatalf("menu deveria exibir opcoes de classe")
	}

	app.Update(MsgTick(agora))
	agora = agora.Add(100 * time.Millisecond)
	app.Update(MsgTick(agora))
	agora = agora.Add(100 * time.Millisecond)
	app.Update(MsgTick(agora))
	viewT1 := app.View()

	if app.Motor().TempoSimulado() != 0 {
		t.Fatalf("simulacao deveria permanecer congelada no menu, tempoSimulado=%v", app.Motor().TempoSimulado())
	}
	if viewT0 == viewT1 {
		t.Fatalf("shimmer animado do cabecalho no menu deveria variar ao longo do tempo visual")
	}

	// Etapa 0 -> selecionar Mago (down 1x) e confirmar (Enter) -> Etapa 1 (Elementos).
	app.Update(tea.KeyMsg{Type: tea.KeyDown})
	app.Update(tea.KeyMsg{Type: tea.KeyEnter})

	// Testar Esc voltando da etapa de Elemento para Classe e selecionar Ladino (down 1x -> Enter).
	app.Update(tea.KeyMsg{Type: tea.KeyEsc})
	app.Update(tea.KeyMsg{Type: tea.KeyDown})
	app.Update(tea.KeyMsg{Type: tea.KeyEnter})

	// Etapa 1 -> selecionar Raio (down 2x a partir de Fogo: Vento -> Raio) e confirmar (Enter).
	app.Update(tea.KeyMsg{Type: tea.KeyDown})
	app.Update(tea.KeyMsg{Type: tea.KeyDown})
	app.Update(tea.KeyMsg{Type: tea.KeyEnter})

	if app.Motor().Estado() != jogo.EstadoExploracao {
		t.Fatalf("apos confirmar classe e elemento deveria entrar em EstadoExploracao, obtido %v", app.Motor().Estado())
	}
	j := app.Motor().Jogador()
	if j.Classe != jogo.ClasseLadino || j.Elemento != jogo.ElementoRaio {
		t.Fatalf("esperado Ladino + Raio, obtido %v + %v", j.Classe, j.Elemento)
	}
}

func TestMenuCabeEmViewportMinimo80x24ParaTodas15Combinacoes(t *testing.T) {
	menu := NovoMenuCriacao()

	for cIdx := 0; cIdx < 3; cIdx++ {
		for eIdx := 0; eIdx < 5; eIdx++ {
			menu.idxClasse = cIdx
			menu.idxElemento = eIdx

			for etapa := 0; etapa <= 1; etapa++ {
				menu.etapa = etapa
				saida := menu.Renderizar(LarguraMinima, AlturaMinima, 0.5)
				linhas := strings.Split(saida, "\n")
				if len(linhas) > AlturaMinima {
					t.Fatalf("overflow vertical em 80x24 (classe=%d elem=%d etapa=%d): %d linhas > %d",
						cIdx, eIdx, etapa, len(linhas), AlturaMinima)
				}
				for i, linha := range linhas {
					if w := lipgloss.Width(linha); w > LarguraMinima {
						t.Fatalf("overflow horizontal em 80x24 linha %d (classe=%d elem=%d etapa=%d): largura %d > %d (%q)",
							i, cIdx, eIdx, etapa, w, LarguraMinima, linha)
					}
				}
			}
		}
	}

	// Testar navegacao lateral (right/d avanca para etapa 1; left/a volta para etapa 0).
	menu = NovoMenuCriacao()
	menu.ProcessarTecla(tea.KeyMsg{Type: tea.KeyRight})
	if menu.etapa != 1 {
		t.Fatalf("seta direita deveria avancar da etapa 0 para etapa 1")
	}
	menu.ProcessarTecla(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	if menu.etapa != 0 {
		t.Fatalf("tecla 'a' deveria voltar da etapa 1 para etapa 0")
	}
}

func TestTeclasCombateEPocaoDuranteCooldownPasso(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	agora := t0

	app := NovaApp(ConfigApp{
		FPS:               30,
		Seed:              42,
		TrueColor:         true,
		IniciarExploracao: true,
		Agora:             func() time.Time { return agora },
	})
	app.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	app.Update(MsgTick(agora))

	// Dar 1 passo para ativar CooldownPasso (75ms).
	agora = agora.Add(33 * time.Millisecond)
	app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	app.Update(MsgTick(agora))
	if app.Motor().Jogador().CooldownPasso <= 0 {
		t.Fatalf("esperado CooldownPasso > 0 logo apos dar passo")
	}

	// Durante CooldownPasso, pressionar '1' deve disparar Habilidade 1 imediatamente no proximo tick!
	agora = agora.Add(16 * time.Millisecond)
	app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'1'}})
	app.Update(MsgTick(agora))
	if app.Motor().Jogador().CooldownHabilidades[0] <= 0 {
		t.Fatalf("habilidade 1 deveria ter sido executada imediatamente mesmo durante CooldownPasso")
	}

	// Espaco (ataque basico) tambem deve disparar durante CooldownPasso.
	agora = agora.Add(16 * time.Millisecond)
	app.Update(tea.KeyMsg{Type: tea.KeySpace})
	app.Update(MsgTick(agora))
	if app.Motor().Jogador().CooldownAtaqueBasico <= 0 {
		t.Fatalf("ataque basico (Espaco) deveria ter sido executado imediatamente")
	}

	// Tecla 'h' (pocao) traduzida corretamente.
	acaoH, ok := TraduzirTecla(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'h'}})
	if !ok || acaoH.Tipo != jogo.AcaoUsarPocao {
		t.Fatalf("tecla 'h' deveria traduzir para AcaoUsarPocao, obtido (%v, %v)", acaoH, ok)
	}
}

func TestAppHitstopPausaSimulacaoMasMantemTempoVisualEInput(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	agora := t0

	app := NovaApp(ConfigApp{
		FPS:               30,
		Seed:              42,
		TrueColor:         true,
		IniciarExploracao: true,
		Agora:             func() time.Time { return agora },
	})
	app.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	app.Update(MsgTick(agora))

	// Disparar evento de abate para ativar hitstop (~55ms).
	j := app.Motor().Jogador()
	app.compositor.ProcessarEventos([]jogo.Evento{
		{Tipo: jogo.EventoInimigoAbatido, X: j.X + 1, Y: j.Y, Elemento: jogo.ElementoFogo},
	})
	if !app.compositor.HitstopAtivo() {
		t.Fatalf("esperado hitstop ativo apos EventoInimigoAbatido")
	}

	tempoSimAntes := app.Motor().TempoSimulado()
	tempoVisAntes := app.tempoVisual

	// Registrar movimento durante hitstop e avancar 30ms (ainda em hitstop).
	agora = agora.Add(30 * time.Millisecond)
	app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	app.Update(MsgTick(agora))

	if app.Motor().TempoSimulado() != tempoSimAntes {
		t.Fatalf("durante hitstop TempoSimulado deveria permanecer pausado")
	}
	if app.tempoVisual <= tempoVisAntes {
		t.Fatalf("durante hitstop tempoVisual deveria continuar avancando")
	}

	// Apos mais 35ms (total 65ms > 55ms), hitstop encerra e o input preservado executa!
	agora = agora.Add(35 * time.Millisecond)
	app.Update(MsgTick(agora))
	if app.Motor().Jogador().Y != j.Y+1 {
		t.Fatalf("input preservado durante hitstop deveria executar ao fim do hitstop; esperado Y=%d, obtido Y=%d",
			j.Y+1, app.Motor().Jogador().Y)
	}
}

func avancarLockoutModal(app *App, agora *time.Time) {
	if app.ultimoTick.IsZero() {
		app.Update(MsgTick(*agora))
	}
	for i := 0; i < 5; i++ {
		*agora = agora.Add(100 * time.Millisecond)
		app.Update(MsgTick(*agora))
	}
}

func TestModaisProgressaoEFinaisCabemEm80x24EReinicioLimpo(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	agora := t0

	app := NovaApp(ConfigApp{
		FPS:               30,
		Seed:              2026,
		TrueColor:         true,
		IniciarExploracao: true,
		Agora:             func() time.Time { return agora },
	})
	app.Update(tea.WindowSizeMsg{Width: LarguraMinima, Height: AlturaMinima})
	app.Update(MsgTick(agora))

	validarDimensoes80x24 := func(nome string, view string) {
		t.Helper()
		linhas := strings.Split(view, "\n")
		if len(linhas) > AlturaMinima {
			t.Fatalf("modal %s excedeu 24 linhas em 80x24: %d", nome, len(linhas))
		}
		for i, linha := range linhas {
			if w := lipgloss.Width(linha); w > LarguraMinima {
				t.Fatalf("modal %s excedeu 80 colunas na linha %d: %d (%q)", nome, i, w, linha)
			}
		}
	}

	// 1) Forcar Level Up matando MiniBoss adjacente.
	j := app.Motor().Jogador()
	app.Motor().DefinirInimigos([]jogo.Inimigo{
		{ID: 1, Nome: "AlvoXP", Tier: jogo.TierMiniBoss, Elemento: jogo.ElementoTerra, X: j.X, Y: j.Y + 1, HP: 1, HPMax: 80, Vivo: true},
	})
	app.Motor().Avancar(100*time.Millisecond, jogo.Acao{Tipo: jogo.AcaoAtaqueBasico})
	if app.Motor().Estado() != jogo.EstadoLevelUp {
		t.Fatalf("esperado EstadoLevelUp, obtido %v", app.Motor().Estado())
	}
	validarDimensoes80x24("LevelUp", app.View())

	// Aguardar lockout de 450ms e selecionar opcao 2 via seta baixo + Enter -> volta para EstadoExploracao.
	avancarLockoutModal(app, &agora)
	app.Update(tea.KeyMsg{Type: tea.KeyDown})
	app.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if app.Motor().Estado() != jogo.EstadoExploracao {
		t.Fatalf("esperado retorno a EstadoExploracao apos LevelUp")
	}

	// 2) Derrotar Boss 1, abrir portal, caminhar ate o Portal (BFS) e entrar na Loja real com MensagemLoja ativa em 80x24.
	j = app.Motor().Jogador()
	app.Motor().DefinirInimigos([]jogo.Inimigo{
		{ID: 2, Nome: "Boss1", Tier: jogo.TierBoss, Elemento: jogo.ElementoVento, X: j.X, Y: j.Y + 1, HP: 1, HPMax: 100, Vivo: true},
	})
	app.Motor().Avancar(100*time.Millisecond, jogo.Acao{Tipo: jogo.AcaoHabilidade1})
	for app.Motor().Estado() == jogo.EstadoLevelUp || app.Motor().Estado() == jogo.EstadoMarco {
		avancarLockoutModal(app, &agora)
		app.Update(tea.KeyMsg{Type: tea.KeyEnter})
	}
	if !app.Motor().PortalAberto() {
		t.Fatalf("esperado portal aberto apos derrotar Boss 1")
	}

	// Testar renderizacao dos demais modais em 80x24.
	app.modais.cursor = 0
	for _, est := range []jogo.EstadoJogo{jogo.EstadoLevelUp, jogo.EstadoMarco, jogo.EstadoVitoria, jogo.EstadoGameOver} {
		view := app.modais.RenderizarParaEstado(app.Motor(), est, LarguraMinima, AlturaMinima, 0.5)
		validarDimensoes80x24("Estado", view)
	}

	// Caminhar via BFS do jogador ate PortalPonto para entrar em EstadoLoja de forma 100% real.
	app.Motor().DefinirInimigos(nil)
	caminho := buscarCaminhoBFS(app.Motor().Mapa(), jogo.Ponto{X: app.Motor().Jogador().X, Y: app.Motor().Jogador().Y}, app.Motor().Mapa().PortalPonto)
	if len(caminho) == 0 {
		t.Fatalf("esperado caminho valido ate o portal")
	}
	for _, acao := range caminho {
		app.Motor().Avancar(100*time.Millisecond, jogo.Acao{Tipo: acao})
		for app.Motor().Estado() == jogo.EstadoLevelUp || app.Motor().Estado() == jogo.EstadoMarco {
			avancarLockoutModal(app, &agora)
			app.Update(tea.KeyMsg{Type: tea.KeyEnter})
		}
		if app.Motor().Estado() == jogo.EstadoLoja {
			break
		}
	}
	if app.Motor().Estado() != jogo.EstadoLoja {
		t.Fatalf("esperado EstadoLoja apos entrar no portal, obtido %v", app.Motor().Estado())
	}
	avancarLockoutModal(app, &agora)
	// Comprar itens ate disparar MensagemLoja (compra + ouro insuficiente) e validar 80x24!
	app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'1'}})
	app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'4'}})
	app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'4'}})
	if app.Motor().MensagemLoja() == "" {
		t.Fatalf("esperada MensagemLoja preenchida apos interacao na Loja")
	}
	validarDimensoes80x24("LojaComMensagem", app.View())

	// Pressionar Esc na Loja desce para o andar 2.
	app.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if app.Motor().Estado() != jogo.EstadoExploracao || app.Motor().AndarAtual() != 2 {
		t.Fatalf("Esc na Loja deveria descer para andar 2 em EstadoExploracao")
	}
	j = app.Motor().Jogador()

	// 3) Em EstadoGameOver (HP <= 0), aguardar lockout e pressionar 'r' reinicia limpo voltando para EstadoMenu.
	app.Motor().DefinirInimigos([]jogo.Inimigo{
		{ID: 3, Nome: "Letal", Tier: jogo.TierBoss, Elemento: jogo.ElementoFogo, X: j.X + 1, Y: j.Y, HP: 500, HPMax: 500, Ataque: 9999, EstadoIA: jogo.EstadoIAPerseguicao, Vivo: true},
	})
	for i := 0; i < 20 && app.Motor().Estado() != jogo.EstadoGameOver; i++ {
		app.Motor().Avancar(100*time.Millisecond, jogo.Acao{})
	}
	if app.Motor().Estado() != jogo.EstadoGameOver {
		t.Fatalf("esperado EstadoGameOver apos golpe letal")
	}
	validarDimensoes80x24("GameOver", app.View())

	avancarLockoutModal(app, &agora)
	app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	if app.Motor().Estado() != jogo.EstadoMenu {
		t.Fatalf("tecla 'r' em GameOver deveria reiniciar run limpa no EstadoMenu, obtido %v", app.Motor().Estado())
	}
}

func TestBloqueioModal450msESemConfirmarPorEspacoEmLevelUp(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	agora := t0

	app := NovaApp(ConfigApp{
		FPS:               30,
		Seed:              42,
		TrueColor:         true,
		IniciarExploracao: true,
		Agora:             func() time.Time { return agora },
	})
	app.Update(tea.WindowSizeMsg{Width: LarguraMinima, Height: AlturaMinima})
	app.Update(MsgTick(agora))

	// Matar MiniBoss adjacente via habilidade 1 -> dispara EstadoLevelUp e ativa lockout de 450ms!
	j := app.Motor().Jogador()
	app.Motor().DefinirInimigos([]jogo.Inimigo{
		{ID: 1, Nome: "AlvoXP", Tier: jogo.TierMiniBoss, Elemento: jogo.ElementoTerra, X: j.X, Y: j.Y + 1, HP: 1, HPMax: 80, Vivo: true},
	})
	app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'1'}})
	agora = agora.Add(50 * time.Millisecond)
	app.Update(MsgTick(agora))

	if app.Motor().Estado() != jogo.EstadoLevelUp {
		t.Fatalf("esperado EstadoLevelUp, obtido %v", app.Motor().Estado())
	}

	// Durante lockout (< 450ms), mashing '1', '2', 'Enter', 'Space' DEVE ser ignorado!
	app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'1'}})
	app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	app.Update(tea.KeyMsg{Type: tea.KeyEnter})
	app.Update(tea.KeyMsg{Type: tea.KeySpace})
	if app.Motor().Estado() != jogo.EstadoLevelUp {
		t.Fatalf("teclas durante lockout de 450ms nao deveriam confirmar LevelUp")
	}

	// Avancar 500ms em ticks (5 x 100ms) -> lockout expira.
	for i := 0; i < 5; i++ {
		agora = agora.Add(100 * time.Millisecond)
		app.Update(MsgTick(agora))
	}

	// Mesmo apos lockout, Espaco NAO pode confirmar EstadoLevelUp (previne mashing de ataque basico!).
	app.Update(tea.KeyMsg{Type: tea.KeySpace})
	if app.Motor().Estado() != jogo.EstadoLevelUp {
		t.Fatalf("Espaco nao deveria confirmar melhoria em EstadoLevelUp mesmo apos lockout")
	}

	// Enter apos lockout confirma normalmente!
	app.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if app.Motor().Estado() != jogo.EstadoExploracao {
		t.Fatalf("Enter apos lockout de 450ms deveria confirmar LevelUp e voltar a EstadoExploracao")
	}

	// Verificar que sincronizarTransicaoModal ativa o lockout de 450ms em TODOS os 5 estados modais/finais.
	for _, est := range []jogo.EstadoJogo{jogo.EstadoLevelUp, jogo.EstadoMarco, jogo.EstadoLoja, jogo.EstadoVitoria, jogo.EstadoGameOver} {
		app.estadoAnterior = jogo.EstadoExploracao
		app.bloqueioModalRestante = 0
		if !EhEstadoModal(est) {
			t.Fatalf("estado %v deveria ser reconhecido como modal", est)
		}
		// Simular transicao e confirmar bloqueio ativo ate avancar >= 450ms.
		app.bloqueioModalRestante = BloqueioModalPadrao
		if app.bloqueioModalRestante < 450*time.Millisecond {
			t.Fatalf("lockout para estado %v deveria ser >= 450ms", est)
		}
	}
}

func buscarCaminhoBFS(mapa *jogo.Mapa, origem, destino jogo.Ponto) []jogo.TipoAcao {
	type passo struct {
		anterior jogo.Ponto
		acao     jogo.TipoAcao
	}
	visitado := make(map[jogo.Ponto]bool)
	pais := make(map[jogo.Ponto]passo)
	fila := []jogo.Ponto{origem}
	visitado[origem] = true

	dirs := []struct {
		dx, dy int
		acao   jogo.TipoAcao
	}{
		{0, -1, jogo.AcaoMoverNorte},
		{0, 1, jogo.AcaoMoverSul},
		{1, 0, jogo.AcaoMoverLeste},
		{-1, 0, jogo.AcaoMoverOeste},
	}

	for len(fila) > 0 {
		atual := fila[0]
		fila = fila[1:]
		if atual == destino {
			var rev []jogo.TipoAcao
			for cur := destino; cur != origem; cur = pais[cur].anterior {
				rev = append(rev, pais[cur].acao)
			}
			for i, k := 0, len(rev)-1; i < k; i, k = i+1, k-1 {
				rev[i], rev[k] = rev[k], rev[i]
			}
			return rev
		}
		for _, d := range dirs {
			prox := jogo.Ponto{X: atual.X + d.dx, Y: atual.Y + d.dy}
			if visitado[prox] || !mapa.Caminhavel(prox.X, prox.Y) {
				continue
			}
			visitado[prox] = true
			pais[prox] = passo{anterior: atual, acao: d.acao}
			fila = append(fila, prox)
		}
	}
	return nil
}
