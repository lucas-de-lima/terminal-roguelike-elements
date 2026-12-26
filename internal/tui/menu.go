package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"rogue-like/internal/jogo"
	"rogue-like/internal/render"
)

// MenuCriacao controla o fluxo teclado-first de criacao de personagem (3 Classes x 5 Elementos).
type MenuCriacao struct {
	etapa       int // 0 = Classe, 1 = Elemento
	idxClasse   int
	idxElemento int
	shimmer     render.GradienteShimmer
}

// NovoMenuCriacao inicializa o menu de criacao com gradiente shimmer ultrathink.
func NovoMenuCriacao() MenuCriacao {
	return MenuCriacao{
		etapa:       0,
		idxClasse:   0,
		idxElemento: 0,
		shimmer:     render.ShimmerUltrathink(),
	}
}

// ProcessarTecla trata navegacao (setas/WASD, Enter/Espaco, Esc) e retorna confirmado=true ao concluir.
func (m *MenuCriacao) ProcessarTecla(msg tea.KeyMsg) (classe jogo.ClasseID, elemento jogo.ElementoID, confirmado bool) {
	classes := jogo.TodasClasses()
	elementos := jogo.TodosElementos()

	switch msg.String() {
	case "up", "w", "W":
		if m.etapa == 0 {
			m.idxClasse = (m.idxClasse - 1 + len(classes)) % len(classes)
		} else {
			m.idxElemento = (m.idxElemento - 1 + len(elementos)) % len(elementos)
		}
	case "down", "s", "S":
		if m.etapa == 0 {
			m.idxClasse = (m.idxClasse + 1) % len(classes)
		} else {
			m.idxElemento = (m.idxElemento + 1) % len(elementos)
		}
	case "left", "a", "A", "esc", "backspace":
		if m.etapa == 1 {
			m.etapa = 0
		}
	case "right", "d", "D":
		if m.etapa == 0 {
			m.etapa = 1
		}
	case "enter", " ":
		if m.etapa == 0 {
			m.etapa = 1
		} else {
			return classes[m.idxClasse], elementos[m.idxElemento], true
		}
	}

	return classes[m.idxClasse], elementos[m.idxElemento], false
}

// Renderizar compoe o menu pausado com lipgloss + cabecalho animado shimmer ultrathink,
// respeitando estritamente o viewport minimo 80x24 sem overflow horizontal ou vertical.
func (m *MenuCriacao) Renderizar(largura, altura int, tempoSeg float64) string {
	classes := jogo.TodasClasses()
	elementos := jogo.TodosElementos()

	classeSel := classes[m.idxClasse]
	elemSel := elementos[m.idxElemento]
	ficha := jogo.ComporCombinacao(classeSel, elemSel)

	cabecalho := render.RenderizarTextoShimmerANSI("═══  TERMINAL ROGUELIKE ELEMENTS  ═══", &m.shimmer, tempoSeg)
	subtitulo := lipgloss.NewStyle().
		Foreground(lipgloss.Color("248")).
		Render("Escolha Classe e Elemento (15 combinações) para os 3 andares")

	// Painel esquerdo: selecao da etapa atual.
	linhasEsq := make([]string, 0, 7)
	if m.etapa == 0 {
		linhasEsq = append(linhasEsq,
			lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("81")).Render("ETAPA 1/2 — CLASSE"),
			"",
		)
		for i, cid := range classes {
			dc := jogo.ObterClasse(cid)
			prefixo := "  "
			estilo := lipgloss.NewStyle().Foreground(lipgloss.Color("250"))
			if i == m.idxClasse {
				prefixo = "▸ "
				estilo = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("229"))
			}
			linhasEsq = append(linhasEsq, estilo.Render(prefixo+dc.Nome))
		}
	} else {
		linhasEsq = append(linhasEsq,
			lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("213")).Render("ETAPA 2/2 — ELEMENTO"),
			"",
		)
		for i, eid := range elementos {
			de := jogo.ObterElemento(eid)
			prefixo := "  "
			estilo := lipgloss.NewStyle().Foreground(lipgloss.Color("250"))
			if i == m.idxElemento {
				prefixo = "▸ "
				cor := render.CorElemento(eid)
				hex := fmt.Sprintf("#%02x%02x%02x", cor.R, cor.G, cor.B)
				estilo = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(hex))
			}
			linhasEsq = append(linhasEsq, estilo.Render(prefixo+de.Nome))
		}
	}

	// Painel direito: previa completa da combinacao 3x5.
	corElem := render.CorElemento(elemSel)
	hexElem := fmt.Sprintf("#%02x%02x%02x", corElem.R, corElem.G, corElem.B)
	forte := jogo.ObterElemento(ficha.Elemento.ForteContra).Nome
	fraco := jogo.ObterElemento(ficha.Elemento.FracoContra).Nome

	linhasDir := []string{
		lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(hexElem)).Render(ficha.Titulo),
		lipgloss.NewStyle().Foreground(lipgloss.Color("248")).Render(ficha.Classe.Resumo),
		"",
		fmt.Sprintf("HP:%d  ATQ:%d  DEF:%d  CRIT:%.0f%%",
			ficha.HPMax, ficha.Ataque, ficha.Defesa, ficha.Critico*100),
		fmt.Sprintf("Ciclo ±30%%: +30%% %s | -30%% %s", forte, fraco),
		fmt.Sprintf("Efeito: %s — %s", ficha.Elemento.NomeEfeito, ficha.Elemento.DescricaoEfeito),
		"",
		lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("252")).Render("Habilidades:"),
		fmt.Sprintf(" [Espaço] %s", ficha.AtaqueBasico.Nome),
		fmt.Sprintf(" [1] %s (%.1fs)", ficha.Habilidades[0].Nome, ficha.Habilidades[0].Cooldown.Seconds()),
		fmt.Sprintf(" [2] %s (%.1fs)", ficha.Habilidades[1].Nome, ficha.Habilidades[1].Cooldown.Seconds()),
		fmt.Sprintf(" [3] %s (%.1fs)", ficha.Habilidades[2].Nome, ficha.Habilidades[2].Cooldown.Seconds()),
	}

	padV, padH := 1, 2
	if altura <= 28 {
		padV, padH = 0, 1
	}

	larguraEsq := 24
	larguraDir := largura - larguraEsq - 6
	if larguraDir < 46 {
		larguraDir = 46
	}
	if larguraDir > 62 {
		larguraDir = 62
	}

	caixaEsq := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("63")).
		Padding(padV, padH).
		Width(larguraEsq).
		Render(strings.Join(linhasEsq, "\n"))

	caixaDir := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(hexElem)).
		Padding(padV, padH).
		Width(larguraDir).
		Render(strings.Join(linhasDir, "\n"))

	corpo := lipgloss.JoinHorizontal(lipgloss.Top, caixaEsq, "  ", caixaDir)
	rodape := lipgloss.NewStyle().
		Foreground(lipgloss.Color("245")).
		Render("[WASD/Setas] Navegar | [Enter/Espaço] Confirmar | [Esc] Voltar | [Q] Sair")

	var bloco string
	if altura <= 26 {
		bloco = lipgloss.JoinVertical(lipgloss.Center, cabecalho, subtitulo, corpo, rodape)
	} else {
		bloco = lipgloss.JoinVertical(lipgloss.Center, cabecalho, subtitulo, "", corpo, "", rodape)
	}
	if largura > 0 && altura > 0 {
		return lipgloss.Place(largura, altura, lipgloss.Center, lipgloss.Center, bloco)
	}
	return bloco
}
