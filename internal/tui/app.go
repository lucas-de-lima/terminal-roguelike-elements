package tui

import (
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"rogue-like/internal/jogo"
	"rogue-like/internal/render"
)

const (
	FPSMinimo          = 15
	FPSPadrao          = 30
	FPSMaximo          = 60
	BloqueioModalPadrao = 450 * time.Millisecond
)

// MsgTick dispara o ciclo 1:1 de simulacao e renderizacao no alvo de FPS.
type MsgTick time.Time

// ConfigApp configura a instancia do modelo Bubble Tea.
type ConfigApp struct {
	FPS               int
	Seed              uint64
	TrueColor         bool
	IniciarExploracao bool
	Agora             func() time.Time
}

// App e o adapter Bubble Tea fino que conecta teclado, viewport, Motor e Compositor.
type App struct {
	motor               *jogo.Motor
	compositor          *render.Compositor
	menu                MenuCriacao
	modais              ControladorModais
	input               *BufferInput
	seed                uint64
	fps                 int
	intervaloTick       time.Duration
	ultimoTick          time.Time
	tempoVisual         time.Duration
	agora               func() time.Time
	largura               int
	altura                int
	viewportPequeno       bool
	avisoTerminalLegado   bool
	estadoAnterior        jogo.EstadoJogo
	bloqueioModalRestante time.Duration
	encerrando            bool
}

// NovaApp cria um tea.Model configurado para o Walking Skeleton em 30-60 FPS.
func NovaApp(cfg ConfigApp) *App {
	fps := cfg.FPS
	if fps < FPSMinimo || fps > FPSMaximo {
		fps = FPSPadrao
	}
	agora := cfg.Agora
	if agora == nil {
		agora = time.Now
	}

	motor := jogo.NovaRun(jogo.ConfigRun{
		Seed:          cfg.Seed,
		IniciarNoMenu: !cfg.IniciarExploracao,
	})

	return &App{
		motor:               motor,
		compositor:          render.NovoCompositor(LarguraMinima, AlturaMinima),
		menu:                NovoMenuCriacao(),
		modais:              NovoControladorModais(),
		input:               NovoBufferInput(TTLInputPadrao),
		seed:                cfg.Seed,
		fps:                 fps,
		intervaloTick:       time.Second / time.Duration(fps),
		agora:               agora,
		largura:             LarguraMinima,
		altura:              AlturaMinima,
		avisoTerminalLegado: !cfg.TrueColor,
		estadoAnterior:      motor.Estado(),
	}
}

// Init inicia o loop de ticks na taxa alvo de FPS.
func (a *App) Init() tea.Cmd {
	return agendarTick(a.intervaloTick)
}

func agendarTick(intervalo time.Duration) tea.Cmd {
	return tea.Tick(intervalo, func(t time.Time) tea.Msg {
		return MsgTick(t)
	})
}

// Update processa eventos de teclado, redimensionamento e ticks do loop 1:1.
func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch m := msg.(type) {
	case tea.WindowSizeMsg:
		w, h, pequeno := NormalizarViewport(m.Width, m.Height)
		a.largura = w
		a.altura = h
		a.viewportPequeno = pequeno
		return a, nil

	case tea.KeyMsg:
		switch m.String() {
		case "q", "Q", "ctrl+c":
			a.encerrando = true
			return a, tea.Quit
		}

		if a.avisoTerminalLegado {
			switch m.String() {
			case "enter", " ":
				a.avisoTerminalLegado = false
			}
			return a, nil
		}

		if a.motor.Estado() == jogo.EstadoMenu {
			classe, elemento, confirmado := a.menu.ProcessarTecla(m)
			if confirmado {
				a.motor.IniciarExploracao(classe, elemento)
				a.estadoAnterior = a.motor.Estado()
			}
			return a, nil
		}

		a.sincronizarTransicaoModal()
		if EhEstadoModal(a.motor.Estado()) {
			if a.bloqueioModalRestante > 0 {
				return a, nil
			}
			if reiniciar := a.modais.ProcessarTecla(a.motor, m); reiniciar {
				a.motor = jogo.NovaRun(jogo.ConfigRun{
					Seed:          a.seed,
					IniciarNoMenu: true,
				})
				a.menu = NovoMenuCriacao()
				a.modais = NovoControladorModais()
				a.compositor = render.NovoCompositor(a.largura, a.altura)
				a.bloqueioModalRestante = 0
				a.estadoAnterior = a.motor.Estado()
			} else {
				a.sincronizarTransicaoModal()
			}
			return a, nil
		}

		if acao, ok := TraduzirTecla(m); ok {
			a.input.Registrar(acao, a.agora())
		}
		return a, nil

	case MsgTick:
		instante := time.Time(m)
		var dt time.Duration
		if a.ultimoTick.IsZero() {
			dt = a.intervaloTick
		} else {
			dt = instante.Sub(a.ultimoTick)
		}
		a.ultimoTick = instante

		if dt < 0 {
			dt = 0
		}
		if dt > jogo.DtMaximo {
			dt = jogo.DtMaximo
		}

		// Relogio visual, lockout de modal e VFX sempre avancam para manter shimmer/particulas vivos.
		a.tempoVisual += dt
		a.compositor.AtualizarVFX(dt)
		a.sincronizarTransicaoModal()
		if a.bloqueioModalRestante > 0 {
			a.bloqueioModalRestante -= dt
			if a.bloqueioModalRestante < 0 {
				a.bloqueioModalRestante = 0
			}
		}

		if !a.viewportPequeno && !a.avisoTerminalLegado && !a.compositor.HitstopAtivo() {
			var acao jogo.Acao
			tipoPendente := a.input.TipoPendente()
			if tipoPendente != jogo.AcaoNenhuma && (!jogo.EhAcaoMovimento(tipoPendente) || a.motor.Jogador().CooldownPasso <= dt) {
				acao = a.input.Consumir(a.agora())
			}
			eventos := a.motor.Avancar(dt, acao)
			a.compositor.ProcessarEventos(eventos)
			a.sincronizarTransicaoModal()
		}

		return a, agendarTick(a.intervaloTick)
	}

	return a, nil
}

// View retorna o frame completo (CellBuffer no mapa; lipgloss apenas em avisos pausados).
func (a *App) View() string {
	if a.encerrando {
		return ""
	}
	if a.viewportPequeno {
		return a.renderizarAvisoViewport()
	}
	if a.avisoTerminalLegado {
		return a.renderizarAvisoTerminalLegado()
	}
	if a.motor.Estado() == jogo.EstadoMenu {
		return a.menu.Renderizar(a.largura, a.altura, a.tempoVisual.Seconds())
	}
	if EhEstadoModal(a.motor.Estado()) {
		return a.modais.RenderizarComBloqueio(a.motor, a.largura, a.altura, a.tempoVisual.Seconds(), a.bloqueioModalRestante > 0)
	}
	return a.compositor.ComporFrame(a.motor, a.largura, a.altura, a.fps, a.tempoVisual)
}

func (a *App) sincronizarTransicaoModal() {
	atual := a.motor.Estado()
	if atual != a.estadoAnterior {
		if EhEstadoModal(atual) {
			a.bloqueioModalRestante = BloqueioModalPadrao
			a.input.Consumir(a.agora())
		} else {
			a.bloqueioModalRestante = 0
		}
		a.estadoAnterior = atual
	}
}

func (a *App) renderizarAvisoViewport() string {
	larguraMax := a.largura - 4
	if larguraMax < 20 {
		larguraMax = 20
	}
	if larguraMax > 66 {
		larguraMax = 66
	}
	estiloCaixa := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		Padding(0, 1).
		Width(larguraMax).
		Foreground(lipgloss.Color("229")).
		BorderForeground(lipgloss.Color("208"))

	texto := fmt.Sprintf(
		"Terminal muito pequeno (%dx%d).\nRedimensione para pelo menos 80x24 para jogar.\nPressione Q ou Ctrl+C para sair.",
		a.largura, a.altura,
	)
	return estiloCaixa.Render(texto)
}

func (a *App) renderizarAvisoTerminalLegado() string {
	larguraMax := a.largura - 6
	if larguraMax < 50 {
		larguraMax = 50
	}
	if larguraMax > 72 {
		larguraMax = 72
	}
	estiloCaixa := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		Padding(1, 2).
		Width(larguraMax).
		Foreground(lipgloss.Color("252")).
		BorderForeground(lipgloss.Color("39"))

	texto := "Aviso: terminal sem suporte TrueColor 24-bit detectado.\n" +
		"Recomendado: Windows Terminal, iTerm2, Kitty, WezTerm, Alacritty ou VS Code.\n\n" +
		"Pressione Enter ou Espaço para continuar mesmo assim, ou Q para sair."
	caixa := estiloCaixa.Render(texto)
	if a.largura > 0 && a.altura > 0 {
		return lipgloss.Place(a.largura, a.altura, lipgloss.Center, lipgloss.Center, caixa)
	}
	return caixa
}

// LarguraAtual retorna a largura efetiva atual (apos clamp).
func (a *App) LarguraAtual() int {
	return a.largura
}

// AlturaAtual retorna a altura efetiva atual (apos clamp).
func (a *App) AlturaAtual() int {
	return a.altura
}

// ViewportPequeno indica se a guarda de resolucao minima esta ativa.
func (a *App) ViewportPequeno() bool {
	return a.viewportPequeno
}

// AvisoTerminalLegado indica se o aviso amigavel de terminal sem TrueColor esta visivel.
func (a *App) AvisoTerminalLegado() bool {
	return a.avisoTerminalLegado
}

// Motor expoe o motor de simulacao para inspecao de estado em testes.
func (a *App) Motor() *jogo.Motor {
	return a.motor
}
