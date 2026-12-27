package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"rogue-like/internal/jogo"
	"rogue-like/internal/render"
)

// ControladorModais gerencia navegacao e renderizacao lipgloss+shimmer dos modais pausados
// (Level Up, Marco, Loja do Mercador do Abismo, Vitoria e Game Over).
type ControladorModais struct {
	cursor  int
	shimmer render.GradienteShimmer
}

// NovoControladorModais inicializa o controlador com gradiente shimmer ultrathink.
func NovoControladorModais() ControladorModais {
	return ControladorModais{
		shimmer: render.ShimmerUltrathink(),
	}
}

// EhEstadoModal informa se o estado atual usa modal pausado (exclui EstadoMenu e EstadoExploracao).
func EhEstadoModal(est jogo.EstadoJogo) bool {
	switch est {
	case jogo.EstadoLevelUp, jogo.EstadoMarco, jogo.EstadoLoja, jogo.EstadoVitoria, jogo.EstadoGameOver:
		return true
	default:
		return false
	}
}

// ProcessarTecla trata navegacao teclado-first nos modais pausados.
// Retorna reiniciar=true quando o jogador solicita nova run nas telas finais.
func (c *ControladorModais) ProcessarTecla(motor *jogo.Motor, msg tea.KeyMsg) (reiniciar bool) {
	est := motor.Estado()
	tecla := msg.String()

	switch est {
	case jogo.EstadoLevelUp, jogo.EstadoMarco:
		switch tecla {
		case "up", "w", "W":
			c.cursor = (c.cursor - 1 + 3) % 3
		case "down", "s", "S":
			c.cursor = (c.cursor + 1) % 3
		case "1":
			motor.AplicarMelhoria(0)
			c.cursor = 0
		case "2":
			motor.AplicarMelhoria(1)
			c.cursor = 0
		case "3":
			motor.AplicarMelhoria(2)
			c.cursor = 0
		case "enter":
			motor.AplicarMelhoria(c.cursor)
			c.cursor = 0
		}

	case jogo.EstadoLoja:
		const totalOpcoesLoja = 5 // 4 itens + 1 opcao de descer
		switch tecla {
		case "up", "w", "W":
			c.cursor = (c.cursor - 1 + totalOpcoesLoja) % totalOpcoesLoja
		case "down", "s", "S":
			c.cursor = (c.cursor + 1) % totalOpcoesLoja
		case "1":
			motor.ComprarItemLoja(0)
		case "2":
			motor.ComprarItemLoja(1)
		case "3":
			motor.ComprarItemLoja(2)
		case "4":
			motor.ComprarItemLoja(3)
		case "esc":
			motor.SairDaLojaEDescer()
			c.cursor = 0
		case "enter", " ":
			if c.cursor == 4 {
				motor.SairDaLojaEDescer()
				c.cursor = 0
			} else {
				motor.ComprarItemLoja(c.cursor)
			}
		}

	case jogo.EstadoVitoria, jogo.EstadoGameOver:
		switch tecla {
		case "enter", " ", "r", "R":
			c.cursor = 0
			return true
		}
	}

	return false
}

// Renderizar compoe o modal correspondente ao estado atual do motor.
func (c *ControladorModais) Renderizar(motor *jogo.Motor, largura, altura int, tempoSeg float64) string {
	return c.RenderizarParaEstado(motor, motor.Estado(), largura, altura, tempoSeg)
}

// RenderizarComBloqueio compoe o modal sinalizando brevemente o periodo de lockout anti-mashing.
func (c *ControladorModais) RenderizarComBloqueio(motor *jogo.Motor, largura, altura int, tempoSeg float64, bloqueado bool) string {
	return c.renderizarEstado(motor, motor.Estado(), largura, altura, tempoSeg, bloqueado)
}

// RenderizarParaEstado compoe o modal especificado garantindo ajuste estrito em >= 80x24.
func (c *ControladorModais) RenderizarParaEstado(motor *jogo.Motor, est jogo.EstadoJogo, largura, altura int, tempoSeg float64) string {
	return c.renderizarEstado(motor, est, largura, altura, tempoSeg, false)
}

func (c *ControladorModais) renderizarEstado(motor *jogo.Motor, est jogo.EstadoJogo, largura, altura int, tempoSeg float64, bloqueado bool) string {
	j := motor.Jogador()
	larguraCaixa := largura - 8
	if larguraCaixa < 54 {
		larguraCaixa = 54
	}
	if larguraCaixa > 70 {
		larguraCaixa = 70
	}

	var titulo, subtitulo, rodape string
	var linhas []string
	corBorda := lipgloss.Color("63")

	switch est {
	case jogo.EstadoLevelUp:
		titulo = fmt.Sprintf("═══  LEVEL UP — NÍVEL %d  ═══", j.Nivel)
		subtitulo = "Escolha 1 melhoria permanente para sua jornada:"
		corBorda = lipgloss.Color("81")
		opcoes := motor.OpcoesMelhoria()
		for i, op := range opcoes {
			prefixo := "  "
			estilo := lipgloss.NewStyle().Foreground(lipgloss.Color("250"))
			if i == c.cursor%3 {
				prefixo = "▸ "
				estilo = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("229"))
			}
			linhas = append(linhas,
				estilo.Render(fmt.Sprintf("%s[%d] %s", prefixo, i+1, op.Titulo)),
				lipgloss.NewStyle().Foreground(lipgloss.Color("246")).Render("      "+op.Descricao),
			)
		}
		rodape = "[↑/↓ ou W/S] Escolher | [Enter/1-3] Confirmar | [Q] Sair"

	case jogo.EstadoMarco:
		titulo = fmt.Sprintf("═══  MARCO DE ATRIBUTOS — NÍVEL %d  ═══", j.Nivel)
		subtitulo = "Recompensa lendária desbloqueada a cada 5 níveis:"
		corBorda = lipgloss.Color("214")
		opcoes := motor.OpcoesMelhoria()
		for i, op := range opcoes {
			prefixo := "  "
			estilo := lipgloss.NewStyle().Foreground(lipgloss.Color("250"))
			if i == c.cursor%3 {
				prefixo = "▸ "
				estilo = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("220"))
			}
			linhas = append(linhas,
				estilo.Render(fmt.Sprintf("%s[%d] %s", prefixo, i+1, op.Titulo)),
				lipgloss.NewStyle().Foreground(lipgloss.Color("246")).Render("      "+op.Descricao),
			)
		}
		rodape = "[↑/↓ ou W/S] Escolher | [Enter/1-3] Confirmar | [Q] Sair"

	case jogo.EstadoLoja:
		titulo = "═══  LOJA DO MERCADOR DO ABISMO  ═══"
		subtitulo = fmt.Sprintf("Andar %d/%d concluído | Ouro disponível: $%d | Poções: %d",
			motor.AndarAtual(), jogo.TotalAndares, j.Ouro, j.Pocoes)
		corBorda = lipgloss.Color("220")
		itens := motor.ItensLoja()
		for i, it := range itens {
			prefixo := "  "
			estilo := lipgloss.NewStyle().Foreground(lipgloss.Color("250"))
			if i == c.cursor {
				prefixo = "▸ "
				estilo = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("229"))
			}
			linhas = append(linhas, estilo.Render(fmt.Sprintf("%s[%d] %-16s ($%2d) — %s",
				prefixo, i+1, it.Nome, it.Preco, it.Descricao)))
		}
		prefixoSair := "  "
		estiloSair := lipgloss.NewStyle().Foreground(lipgloss.Color("81"))
		if c.cursor == 4 {
			prefixoSair = "▸ "
			estiloSair = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("87"))
		}
		linhas = append(linhas, "", estiloSair.Render(prefixoSair+"[Esc] Descer para o próximo andar"))
		if msg := motor.MensagemLoja(); msg != "" {
			linhas = append(linhas, "", lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Render("• "+msg))
		}
		rodape = "[↑/↓] Navegar | [Enter/1-4] Comprar | [Esc] Descer | [Q] Sair"

	case jogo.EstadoVitoria:
		titulo = "═══  VITÓRIA — O ABISMO FOI CONQUISTADO  ═══"
		subtitulo = "Você derrotou o Arconte Primordial no 3º andar!"
		corBorda = lipgloss.Color("82")
		linhas = resumoRun(motor)
		rodape = "[Enter ou R] Nova Run  |  [Q / Ctrl+C] Sair"

	default: // EstadoGameOver
		titulo = "═══  GAME OVER — FIM DA JORNADA  ═══"
		subtitulo = "Sua chama elemental se apagou nas profundezas."
		corBorda = lipgloss.Color("196")
		linhas = resumoRun(motor)
		rodape = "[Enter ou R] Tentar Novamente  |  [Q / Ctrl+C] Sair"
	}

	cabecalho := render.RenderizarTextoShimmerANSI(titulo, &c.shimmer, tempoSeg)
	sub := lipgloss.NewStyle().Foreground(lipgloss.Color("248")).Render(subtitulo)

	padV := 1
	if altura <= 26 {
		padV = 0
	}
	caixa := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(corBorda).
		Padding(padV, 2).
		Width(larguraCaixa).
		Render(strings.Join(linhas, "\n"))

	if bloqueado {
		rodape = "Aguarde um instante... (proteção contra clique acidental)"
	}
	rod := lipgloss.NewStyle().Foreground(lipgloss.Color("245")).Render(rodape)

	var bloco string
	if altura <= 26 {
		bloco = lipgloss.JoinVertical(lipgloss.Center, cabecalho, sub, caixa, rod)
	} else {
		bloco = lipgloss.JoinVertical(lipgloss.Center, cabecalho, sub, "", caixa, "", rod)
	}
	if largura > 0 && altura > 0 {
		return lipgloss.Place(largura, altura, lipgloss.Center, lipgloss.Center, bloco)
	}
	return bloco
}

func resumoRun(motor *jogo.Motor) []string {
	j := motor.Jogador()
	return []string{
		fmt.Sprintf("Herói:      %s", j.Titulo),
		fmt.Sprintf("Andar:      %d/%d (%s)", motor.AndarAtual(), jogo.TotalAndares, motor.Mapa().Bioma.Nome()),
		fmt.Sprintf("Nível:      %d  |  Abates: %d  |  Ouro: $%d", j.Nivel, j.Abates, j.Ouro),
		fmt.Sprintf("Atributos:  HP %d/%d  ATQ %d  DEF %d  CRIT %.0f%%", j.HP, j.HPMax, j.Ataque, j.Defesa, j.Critico*100),
		fmt.Sprintf("Seed:       %d", motor.Seed()),
	}
}
