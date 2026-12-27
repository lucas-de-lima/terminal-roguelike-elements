package tui

import (
	"regexp"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"rogue-like/internal/jogo"
)

var padraoMojibake = regexp.MustCompile("Ã[£§©\u00ad³¡¢ªº]|â€|\uFFFD")

func verificarTelaLimpa(t *testing.T, nome, view string, maxLargura, maxAltura int, checarSemEmojis bool) {
	t.Helper()
	if strings.TrimSpace(view) == "" {
		t.Fatalf("tela %s retornou view vazia", nome)
	}
	if match := padraoMojibake.FindString(view); match != "" {
		t.Fatalf("mojibake detectado na tela %s: %q", nome, match)
	}

	linhas := strings.Split(view, "\n")
	if len(linhas) > maxAltura {
		t.Fatalf("tela %s excedeu altura %d: obtido %d", nome, maxAltura, len(linhas))
	}
	for i, linha := range linhas {
		if w := lipgloss.Width(linha); w > maxLargura {
			t.Fatalf("tela %s linha %d excedeu largura %d: obtido %d", nome, i, maxLargura, w)
		}
	}

	if checarSemEmojis {
		for _, r := range view {
			if (r >= 0x1F000 && r <= 0x1FAFF) || r == 0xFE0F {
				t.Fatalf("emoji proibido detectado na tela %s: U+%04X", nome, r)
			}
		}
	}
}

func TestE2EJornadaCompletaV1AntiMojibakeELargura(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	agora := t0

	// 1) Terminal legado sem TrueColor + guarda < 80x24 + clamp 300x120.
	app := NovaApp(ConfigApp{
		FPS:       30,
		Seed:      2026,
		TrueColor: false,
		Agora:     func() time.Time { return agora },
	})

	app.Update(tea.WindowSizeMsg{Width: 70, Height: 20})
	verificarTelaLimpa(t, "ViewportPequeno", app.View(), 70, 20, true)

	app.Update(tea.WindowSizeMsg{Width: 10000, Height: 10000})
	if app.LarguraAtual() != LarguraMaxima || app.AlturaAtual() != AlturaMaxima {
		t.Fatalf("clamp 300x120 falhou: obtido %dx%d", app.LarguraAtual(), app.AlturaAtual())
	}

	// Voltar para viewport minimo oficial 80x24.
	app.Update(tea.WindowSizeMsg{Width: LarguraMinima, Height: AlturaMinima})
	if !app.AvisoTerminalLegado() {
		t.Fatalf("esperado aviso de terminal legado ativo")
	}
	verificarTelaLimpa(t, "AvisoTerminalLegado", app.View(), LarguraMinima, AlturaMinima, true)

	// Dispensar aviso com Enter -> entra em EstadoMenu.
	app.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if app.AvisoTerminalLegado() || app.Motor().Estado() != jogo.EstadoMenu {
		t.Fatalf("esperado EstadoMenu apos dispensar aviso legado")
	}
	verificarTelaLimpa(t, "EstadoMenu-80x24", app.View(), LarguraMinima, AlturaMinima, true)

	// 2) Navegar Menu (Mago + Raio) -> entrar em EstadoExploracao no 1o andar.
	app.Update(tea.KeyMsg{Type: tea.KeyDown}) // Mago
	app.Update(tea.KeyMsg{Type: tea.KeyEnter})
	app.Update(tea.KeyMsg{Type: tea.KeyDown}) // Vento
	app.Update(tea.KeyMsg{Type: tea.KeyDown}) // Raio
	app.Update(tea.KeyMsg{Type: tea.KeyEnter})

	if app.Motor().Estado() != jogo.EstadoExploracao {
		t.Fatalf("esperado EstadoExploracao apos criar personagem")
	}
	verificarTelaLimpa(t, "Exploracao-80x24", app.View(), LarguraMinima, AlturaMinima, true)

	// Validar tambem em 120x40.
	app.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	verificarTelaLimpa(t, "Exploracao-120x40", app.View(), 120, 40, true)
	app.Update(tea.WindowSizeMsg{Width: LarguraMinima, Height: AlturaMinima})

	// 3) Combate, pocao, Level Up, Portal, Loja e descida pelos 3 andares ate Vitoria!
	for andar := 1; andar <= jogo.TotalAndares; andar++ {
		if app.Motor().AndarAtual() != andar {
			t.Fatalf("esperado andar %d, obtido %d", andar, app.Motor().AndarAtual())
		}

		// Movimento + pocao no mapa.
		agora = agora.Add(100 * time.Millisecond)
		app.Update(MsgTick(agora))
		app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'h'}})
		agora = agora.Add(100 * time.Millisecond)
		app.Update(MsgTick(agora))

		// Derrotar Boss do andar.
		j := app.Motor().Jogador()
		inimigos := app.Motor().Inimigos()
		for i := range inimigos {
			if inimigos[i].Tier == jogo.TierBoss {
				inimigos[i].X = j.X
				inimigos[i].Y = j.Y + 1
				inimigos[i].HP = 1
				break
			}
		}
		app.Motor().DefinirInimigos(inimigos)

		// Atacar com habilidade 1 para garantir abate imediato.
		app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'1'}})
		agora = agora.Add(100 * time.Millisecond)
		app.Update(MsgTick(agora))

		// Resolver eventuais modais Level Up / Marco em 80x24 respeitando lockout de 450ms.
		for app.Motor().Estado() == jogo.EstadoLevelUp || app.Motor().Estado() == jogo.EstadoMarco {
			verificarTelaLimpa(t, "ModalLevelUpOuMarco", app.View(), LarguraMinima, AlturaMinima, true)
			avancarLockoutModal(app, &agora)
			app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'1'}})
		}

		if andar < jogo.TotalAndares {
			if !app.Motor().PortalAberto() {
				t.Fatalf("andar %d: portal deveria abrir imediatamente apos derrota do Boss", andar)
			}
			// Caminhar via BFS ate o portal -> Loja -> comprar -> descer!
			app.Motor().DefinirInimigos(nil)
			caminho := buscarCaminhoBFS(
				app.Motor().Mapa(),
				jogo.Ponto{X: app.Motor().Jogador().X, Y: app.Motor().Jogador().Y},
				app.Motor().Mapa().PortalPonto,
			)
			for _, acao := range caminho {
				app.Motor().Avancar(100*time.Millisecond, jogo.Acao{Tipo: acao})
				for app.Motor().Estado() == jogo.EstadoLevelUp || app.Motor().Estado() == jogo.EstadoMarco {
					verificarTelaLimpa(t, "ModalLevelUpBau", app.View(), LarguraMinima, AlturaMinima, true)
					avancarLockoutModal(app, &agora)
					app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'1'}})
				}
				if app.Motor().Estado() == jogo.EstadoLoja {
					break
				}
			}
			if app.Motor().Estado() != jogo.EstadoLoja {
				t.Fatalf("andar %d: esperado EstadoLoja ao entrar no portal", andar)
			}
			avancarLockoutModal(app, &agora)
			app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'1'}})
			verificarTelaLimpa(t, "EstadoLoja", app.View(), LarguraMinima, AlturaMinima, true)
			app.Update(tea.KeyMsg{Type: tea.KeyEsc})
		}
	}

	// 4) Boss Final derrotado -> EstadoVitoria!
	if app.Motor().Estado() != jogo.EstadoVitoria {
		t.Fatalf("esperado EstadoVitoria ao concluir o 3o andar, obtido %v", app.Motor().Estado())
	}
	verificarTelaLimpa(t, "EstadoVitoria", app.View(), LarguraMinima, AlturaMinima, true)

	// Reiniciar com Enter apos lockout -> volta limpo para EstadoMenu.
	avancarLockoutModal(app, &agora)
	app.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if app.Motor().Estado() != jogo.EstadoMenu {
		t.Fatalf("Enter em EstadoVitoria deveria reiniciar run limpa em EstadoMenu")
	}

	// 5) Validar EstadoMarco e EstadoGameOver anti-mojibake + reinicio ('r').
	verificarTelaLimpa(t, "EstadoMarco-Direto", app.modais.RenderizarParaEstado(app.Motor(), jogo.EstadoMarco, LarguraMinima, AlturaMinima, 0.5), LarguraMinima, AlturaMinima, true)
	verificarTelaLimpa(t, "EstadoGameOver-Direto", app.modais.RenderizarParaEstado(app.Motor(), jogo.EstadoGameOver, LarguraMinima, AlturaMinima, 0.5), LarguraMinima, AlturaMinima, true)
}
