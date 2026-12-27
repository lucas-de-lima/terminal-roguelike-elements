package render

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"rogue-like/internal/jogo"
)

func TestBussolaBossDinamicaSeguePosicaoVivaDoBoss(t *testing.T) {
	motor := jogo.NovaRun(jogo.ConfigRun{Seed: 42, Classe: jogo.ClasseGuerreiro, Elemento: jogo.ElementoFogo})
	comp := NovoCompositor(120, 40)
	j := motor.Jogador()

	// Posicionar Boss vivo exatamente 4 celulas a Leste do jogador (longe de mapa.BossPonto).
	motor.DefinirInimigos([]jogo.Inimigo{
		{ID: 1, Nome: "BossMovel", Tier: jogo.TierBoss, Elemento: jogo.ElementoFogo, X: j.X + 4, Y: j.Y, HP: 200, HPMax: 200, Vivo: true},
	})
	frameLeste := removerSGR(comp.ComporFrame(motor, 120, 40, 30, 0))
	linhaTopoLeste := strings.Split(frameLeste, "\n")[0]
	if !strings.Contains(linhaTopoLeste, "Boss: → 4m") {
		t.Fatalf("bussola dinamica deveria apontar Leste 4m para Boss vivo, topo=%q", linhaTopoLeste)
	}

	// Mover Boss vivo para 6 celulas ao Norte do jogador: bussola deve atualizar para ↑ 6m!
	motor.DefinirInimigos([]jogo.Inimigo{
		{ID: 1, Nome: "BossMovel", Tier: jogo.TierBoss, Elemento: jogo.ElementoFogo, X: j.X, Y: j.Y - 6, HP: 200, HPMax: 200, Vivo: true},
	})
	frameNorte := removerSGR(comp.ComporFrame(motor, 120, 40, 30, 0))
	linhaTopoNorte := strings.Split(frameNorte, "\n")[0]
	if !strings.Contains(linhaTopoNorte, "Boss: ↑ 6m") {
		t.Fatalf("bussola dinamica deveria atualizar para Norte 6m quando Boss se move, topo=%q", linhaTopoNorte)
	}
}

func TestIdentidadeVisualClassesBoss3x2EBarraHPBoss(t *testing.T) {
	glifosEsperados := map[jogo.ClasseID]rune{
		jogo.ClasseGuerreiro: '▲',
		jogo.ClasseMago:      '✦',
		jogo.ClasseLadino:    '◆',
	}

	for classe, glifo := range glifosEsperados {
		motor := jogo.NovaRun(jogo.ConfigRun{Seed: 42, Classe: classe, Elemento: jogo.ElementoRaio})
		comp := NovoCompositor(80, 24)
		j := motor.Jogador()

		// Boss visivel proximo ao jogador para testar sprite 3x2 + Barra de HP dedicada do Boss.
		motor.DefinirInimigos([]jogo.Inimigo{
			{ID: 1, Nome: "Titã da Forja", Tier: jogo.TierBoss, Elemento: jogo.ElementoFogo, X: j.X + 3, Y: j.Y, HP: 150, HPMax: 200, Vivo: true},
		})

		frame := comp.ComporFrame(motor, 80, 24, 30, 150*time.Millisecond)
		visivel := removerSGR(frame)
		linhas := strings.Split(visivel, "\n")

		if len(linhas) != 24 {
			t.Fatalf("esperadas 24 linhas em 80x24, obtidas %d", len(linhas))
		}
		if !strings.ContainsRune(visivel, glifo) {
			t.Fatalf("classe %v deveria renderizar glifo iconico %q", classe, glifo)
		}
		// Barra de HP dedicada do Boss na linha 1 (topo do viewport).
		if !strings.Contains(linhas[1], "Titã da Forja") || !strings.Contains(linhas[1], fmt.Sprintf("%d/%d", 150, 200)) {
			t.Fatalf("barra dedicada de HP do Boss deveria aparecer na linha 1 quando visivel; linha1=%q", linhas[1])
		}
		// Sprite 3x2 do Boss (olhos ◉ / bloco ▄█▄).
		if !strings.ContainsRune(visivel, '◉') {
			t.Fatalf("sprite multi-celula do Boss deveria conter detalhes ◉")
		}
	}
}

func TestIndicadorDirecionalDoJogador(t *testing.T) {
	motor := jogo.NovaRun(jogo.ConfigRun{Seed: 42, Classe: jogo.ClasseGuerreiro, Elemento: jogo.ElementoFogo})
	motor.DefinirInimigos(nil)
	comp := NovoCompositor(80, 24)

	// Inicialmente direcao Sul -> indicador '˅'.
	frameSul := removerSGR(comp.ComporFrame(motor, 80, 24, 30, 0))
	if !strings.ContainsRune(frameSul, '˅') {
		t.Fatalf("esperado indicador direcional '˅' para DirecaoSul")
	}

	// Mover para Leste -> indicador '›'.
	motor.Avancar(100*time.Millisecond, jogo.Acao{Tipo: jogo.AcaoMoverLeste})
	frameLeste := removerSGR(comp.ComporFrame(motor, 80, 24, 30, 0))
	if !strings.ContainsRune(frameLeste, '›') {
		t.Fatalf("esperado indicador direcional '›' para DirecaoLeste")
	}

	// Mover para Norte -> indicador '˄'.
	motor.Avancar(100*time.Millisecond, jogo.Acao{Tipo: jogo.AcaoMoverNorte})
	frameNorte := removerSGR(comp.ComporFrame(motor, 80, 24, 30, 0))
	if !strings.ContainsRune(frameNorte, '˄') {
		t.Fatalf("esperado indicador direcional '˄' para DirecaoNorte")
	}
}

func TestBossMultiCelulaNaoSobrescreveJogadorAdjacente(t *testing.T) {
	casos := [][2]int{
		{1, 0}, // Boss a Leste do jogador -> jogador esta em (boss.X-1, boss.Y), onde o olho ◉ esquerdo do Boss ficaria!
		{0, 1}, // Boss ao Sul do jogador -> jogador esta em (boss.X, boss.Y-1), onde a coroa █ do Boss ficaria!
	}

	for _, off := range casos {
		motor := jogo.NovaRun(jogo.ConfigRun{Seed: 42, Classe: jogo.ClasseGuerreiro, Elemento: jogo.ElementoAgua})
		comp := NovoCompositor(80, 24)
		j := motor.Jogador()

		motor.DefinirInimigos([]jogo.Inimigo{
			{ID: 1, Nome: "BossMelee", Tier: jogo.TierBoss, Elemento: jogo.ElementoFogo, X: j.X + off[0], Y: j.Y + off[1], HP: 200, HPMax: 200, Vivo: true},
		})

		frame := removerSGR(comp.ComporFrame(motor, 80, 24, 30, 50*time.Millisecond))
		if !strings.ContainsRune(frame, '▲') {
			t.Fatalf("sprite 3x2 do Boss (offset %v) sobrescreveu o glifo do jogador '▲'", off)
		}
	}
}
