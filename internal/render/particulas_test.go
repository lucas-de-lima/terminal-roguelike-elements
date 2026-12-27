package render

import (
	"strings"
	"testing"
	"time"

	"rogue-like/internal/jogo"
)

func TestStressPoolParticulasRespeitaTeto512(t *testing.T) {
	vfx := NovoSistemaVFX(false)

	// Disparar > 2.000 eventos de combate em rajada (AC-SEC-02: teto rigido <= 512).
	eventos := make([]jogo.Evento, 0, 2200)
	for i := 0; i < 2200; i++ {
		eventos = append(eventos, jogo.Evento{
			Tipo:              jogo.EventoDanoCausado,
			X:                 10 + (i % 20),
			Y:                 10 + (i % 10),
			Valor:             25,
			Critico:           i%3 == 0,
			MultiplicadorElem: 1.30,
			Elemento:          jogo.ElementoID(i % 5),
		})
	}

	vfx.ProcessarEventos(eventos)
	if vfx.ContagemParticulas() > LimiteParticulas {
		t.Fatalf("pool de particulas excedeu teto rigido %d: obtido %d", LimiteParticulas, vfx.ContagemParticulas())
	}
	if vfx.ContagemParticulas() == 0 {
		t.Fatalf("esperadas particulas ativas apos burst de eventos")
	}
	if vfx.ContagemTextos() > LimiteTextosFlutuantes {
		t.Fatalf("pool de textos flutuantes excedeu limite %d: obtido %d", LimiteTextosFlutuantes, vfx.ContagemTextos())
	}
}

func TestCicloDeVidaNumerosFlutuantesECoresDistintas(t *testing.T) {
	vfx := NovoSistemaVFX(false)

	vfx.ProcessarEventos([]jogo.Evento{
		{Tipo: jogo.EventoDanoCausado, X: 20, Y: 20, Valor: 15, MultiplicadorElem: 1.0, Elemento: jogo.ElementoFogo},
		{Tipo: jogo.EventoDanoCausado, X: 21, Y: 20, Valor: 42, Critico: true, MultiplicadorElem: 1.0, Elemento: jogo.ElementoFogo},
		{Tipo: jogo.EventoDanoCausado, X: 22, Y: 20, Valor: 30, MultiplicadorElem: 1.30, Elemento: jogo.ElementoRaio},
		{Tipo: jogo.EventoDanoCausado, X: 23, Y: 20, Valor: 8, MultiplicadorElem: 0.70, Elemento: jogo.ElementoAgua},
		{Tipo: jogo.EventoCura, X: 24, Y: 20, Valor: 35, Elemento: jogo.ElementoAgua},
	})

	textos := vfx.TextosAtivos()
	if len(textos) != 5 {
		t.Fatalf("esperados 5 textos flutuantes, obtidos %d", len(textos))
	}

	// Cores devem distinguir normal, critico, super efetivo, pouco efetivo e cura.
	cores := make(map[RGB]bool, 5)
	for _, tf := range textos {
		cores[tf.Cor] = true
	}
	if len(cores) < 5 {
		t.Fatalf("esperadas 5 cores distintas para tipos de dano/cura, obtidas %d", len(cores))
	}

	yInicial := textos[0].Y
	vfx.Atualizar(100 * time.Millisecond)
	if vfx.TextosAtivos()[0].Y >= yInicial {
		t.Fatalf("texto flutuante deveria subir ao longo do tempo: inicial=%.2f atual=%.2f", yInicial, vfx.TextosAtivos()[0].Y)
	}

	// Apos 1.5s todos devem expirar limpos.
	for i := 0; i < 16; i++ {
		vfx.Atualizar(100 * time.Millisecond)
	}
	if vfx.ContagemTextos() != 0 {
		t.Fatalf("textos flutuantes deveriam expirar apos ciclo de vida, restantes=%d", vfx.ContagemTextos())
	}
}

func TestScreenShakeSemOutOfBoundsEHitstop(t *testing.T) {
	motor := jogo.NovaRun(jogo.ConfigRun{Seed: 42, Classe: jogo.ClasseGuerreiro, Elemento: jogo.ElementoFogo})
	comp := NovoCompositor(80, 24)

	comp.ProcessarEventos([]jogo.Evento{
		{Tipo: jogo.EventoDanoCausado, X: motor.Jogador().X + 1, Y: motor.Jogador().Y, Valor: 50, Critico: true, Elemento: jogo.ElementoFogo},
		{Tipo: jogo.EventoInimigoAbatido, X: motor.Jogador().X + 1, Y: motor.Jogador().Y, Elemento: jogo.ElementoVento},
	})

	if !comp.HitstopAtivo() {
		t.Fatalf("critico + abate deveria ativar hitstop breve")
	}

	// Renderizar durante shake em 80x24 e 120x40: zero panics e HUD superior/inferior preservados.
	for _, dim := range [][2]int{{80, 24}, {120, 40}} {
		frame := comp.ComporFrame(motor, dim[0], dim[1], 30, 120*time.Millisecond)
		linhas := strings.Split(frame, "\n")
		if len(linhas) != dim[1] {
			t.Fatalf("shake corrompeu contagem de linhas em %dx%d: obtido %d", dim[0], dim[1], len(linhas))
		}
		topo := removerSGR(linhas[0])
		rodape := removerSGR(linhas[len(linhas)-1])
		if !strings.Contains(topo, "HP") || !strings.Contains(rodape, "[H]") {
			t.Fatalf("shake corrompeu HUD superior ou inferior: topo=%q rodape=%q", topo, rodape)
		}
	}

	// Apos 100ms, hitstop breve deve decair para inativo.
	comp.AtualizarVFX(100 * time.Millisecond)
	if comp.HitstopAtivo() {
		t.Fatalf("hitstop deveria expirar apos ~60ms")
	}
}

func TestModoFallbackGeometricoSemBraille(t *testing.T) {
	motor := jogo.NovaRun(jogo.ConfigRun{Seed: 42, Classe: jogo.ClasseMago, Elemento: jogo.ElementoRaio})
	comp := NovoCompositor(80, 24)
	comp.DefinirFallbackGeometrico(true)

	j := motor.Jogador()
	comp.ProcessarEventos([]jogo.Evento{
		{Tipo: jogo.EventoAtaqueExecutado, OrigemX: j.X, OrigemY: j.Y, X: j.X + 2, Y: j.Y, Elemento: jogo.ElementoRaio},
		{Tipo: jogo.EventoInimigoAbatido, X: j.X + 1, Y: j.Y, Elemento: jogo.ElementoRaio},
	})

	frame := comp.ComporFrame(motor, 80, 24, 30, 50*time.Millisecond)
	visivel := removerSGR(frame)

	for _, r := range visivel {
		if r >= 0x2800 && r <= 0x28FF {
			t.Fatalf("modo fallback geometrico nao pode emitir runas Braille: U+%04X", r)
		}
	}

	// Confirmar que particulas geometricas de fallback foram renderizadas.
	if !strings.ContainsAny(visivel, "·∙•✦") {
		t.Fatalf("esperados glifos geometricos de fallback no frame")
	}
}

func TestOrcamentoBytesPorFrameConPTY(t *testing.T) {
	motor := jogo.NovaRun(jogo.ConfigRun{Seed: 42, Classe: jogo.ClasseMago, Elemento: jogo.ElementoRaio})
	comp := NovoCompositor(120, 40)
	j := motor.Jogador()

	comp.ProcessarEventos([]jogo.Evento{
		{Tipo: jogo.EventoAtaqueExecutado, OrigemX: j.X, OrigemY: j.Y, X: j.X + 3, Y: j.Y, Elemento: jogo.ElementoRaio},
		{Tipo: jogo.EventoDanoCausado, X: j.X + 2, Y: j.Y, Valor: 48, Critico: true, MultiplicadorElem: 1.30, Elemento: jogo.ElementoRaio},
		{Tipo: jogo.EventoInimigoAbatido, X: j.X + 2, Y: j.Y, Elemento: jogo.ElementoTerra},
		{Tipo: jogo.EventoCura, X: j.X, Y: j.Y, Valor: 35, Elemento: jogo.ElementoAgua},
	})

	frame := comp.ComporFrame(motor, 120, 40, 30, 250*time.Millisecond)
	const limiteBytes = 30 * 1024
	if len(frame) >= limiteBytes {
		t.Fatalf("orcamento ConPTY violado em 120x40: %d bytes >= %d bytes", len(frame), limiteBytes)
	}

	linhas := strings.Split(frame, "\n")
	if len(linhas) != 40 {
		t.Fatalf("esperadas 40 linhas no frame 120x40, obtidas %d", len(linhas))
	}
	for i, linha := range linhas {
		if !strings.HasSuffix(linha, "\x1b[0m") {
			t.Fatalf("linha %d do frame 120x40 nao termina com \\x1b[0m", i)
		}
	}
}
