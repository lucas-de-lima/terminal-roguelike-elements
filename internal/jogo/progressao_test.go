package jogo

import (
	"testing"
	"time"
)

func TestColetaBauXPEDoubleCollectSeguro(t *testing.T) {
	motor := NovaRun(ConfigRun{Seed: 42, Classe: ClasseGuerreiro, Elemento: ElementoFogo})
	motor.DefinirInimigos(nil)

	mapa := motor.Mapa()
	if len(mapa.Baus) == 0 {
		t.Fatalf("esperado ao menos 1 bau no mapa")
	}
	bau := mapa.Baus[0]

	// Posicionar jogador adjacente ao bau e caminhar sobre ele.
	origemX, origemY := bau.X-1, bau.Y
	motor.mapa.definirCelulaSegura(origemX, origemY, CelulaChao)
	motor.jogador.X = origemX
	motor.jogador.Y = origemY

	ouroAntes := motor.Jogador().Ouro
	pocoesAntes := motor.Jogador().Pocoes
	xpAntes := motor.Jogador().XP

	evs := motor.Avancar(100*time.Millisecond, Acao{Tipo: AcaoMoverLeste})
	abriuBau := false
	for _, ev := range evs {
		if ev.Tipo == EventoBauAberto {
			abriuBau = true
		}
	}
	if !abriuBau {
		t.Fatalf("caminhar sobre CelulaBau deveria emitir EventoBauAberto, eventos=%+v", evs)
	}
	if motor.Jogador().Ouro <= ouroAntes || motor.Jogador().Pocoes != pocoesAntes+1 || motor.Jogador().XP <= xpAntes {
		t.Fatalf("bau deveria conceder ouro, +1 pocao e XP")
	}
	if motor.Mapa().CelulaEm(bau.X, bau.Y) != CelulaChao {
		t.Fatalf("celula do bau coletado deveria virar CelulaChao")
	}

	// Sair e voltar sobre a mesma celula nao pode coletar novamente.
	ouroDepois := motor.Jogador().Ouro
	motor.Avancar(100*time.Millisecond, Acao{Tipo: AcaoMoverOeste})
	motor.Avancar(100*time.Millisecond, Acao{Tipo: AcaoMoverLeste})
	if motor.Jogador().Ouro != ouroDepois {
		t.Fatalf("bau nao deveria ser coletado duas vezes")
	}
}

func TestDerrotaBossAbrePortalImediatamenteComComunsVivos(t *testing.T) {
	motor := NovaRun(ConfigRun{Seed: 42, Classe: ClasseGuerreiro, Elemento: ElementoFogo})
	j := motor.Jogador()

	// Colocar 1 Boss com 1 HP adjacente e 1 inimigo comum vivo longe.
	motor.DefinirInimigos([]Inimigo{
		{ID: 1, Nome: "BossAndar1", Tier: TierBoss, Elemento: ElementoVento, X: j.X, Y: j.Y + 1, HP: 1, HPMax: 100, Ataque: 10, Defesa: 0, Vivo: true},
		{ID: 2, Nome: "ComumVivo", Tier: TierComum, Elemento: ElementoTerra, X: j.X + 5, Y: j.Y, HP: 50, HPMax: 50, Ataque: 5, Defesa: 0, Vivo: true},
	})

	if motor.PortalAberto() {
		t.Fatalf("portal nao deveria estar aberto antes de derrotar o Boss")
	}

	evs := motor.Avancar(100*time.Millisecond, Acao{Tipo: AcaoAtaqueBasico})
	emitiuPortal := false
	for _, ev := range evs {
		if ev.Tipo == EventoPortalAberto {
			emitiuPortal = true
		}
	}
	if !motor.PortalAberto() || !emitiuPortal {
		t.Fatalf("derrotar Boss deve abrir Portal imediatamente mesmo com inimigos comuns vivos")
	}
	if !motor.Inimigos()[1].Vivo {
		t.Fatalf("inimigo comum deveria continuar vivo no teste")
	}
}

func TestPausaAutomaticaEmLevelUpMarcoELoja(t *testing.T) {
	motor := NovaRun(ConfigRun{Seed: 77, Classe: ClasseMago, Elemento: ElementoRaio})
	j := motor.Jogador()

	// Inimigo fragil que concede XP suficiente para subir de nivel + outro inimigo em perseguicao.
	motor.DefinirInimigos([]Inimigo{
		{ID: 1, Nome: "AlvoXP", Tier: TierMiniBoss, Elemento: ElementoTerra, X: j.X, Y: j.Y + 1, HP: 1, HPMax: 80, Ataque: 5, Defesa: 0, Vivo: true},
		{ID: 2, Nome: "Perseguidor", Tier: TierComum, Elemento: ElementoFogo, X: j.X + 2, Y: j.Y, HP: 50, HPMax: 50, Ataque: 10, Defesa: 0, EstadoIA: EstadoIAPerseguicao, Vivo: true},
	})

	motor.Avancar(100*time.Millisecond, Acao{Tipo: AcaoAtaqueBasico})
	if motor.Estado() != EstadoLevelUp {
		t.Fatalf("esperado EstadoLevelUp apos ganhar XP suficiente, obtido %v", motor.Estado())
	}

	// Em EstadoLevelUp, Avancar nao pode mover inimigos nem avancar tempoSimulado.
	tempoCongelado := motor.TempoSimulado()
	posPerseguidor := Ponto{X: motor.Inimigos()[1].X, Y: motor.Inimigos()[1].Y}
	for i := 0; i < 10; i++ {
		motor.Avancar(100*time.Millisecond, Acao{Tipo: AcaoMoverSul})
	}
	if motor.TempoSimulado() != tempoCongelado {
		t.Fatalf("simulacao deveria ficar pausada em EstadoLevelUp")
	}
	if motor.Inimigos()[1].X != posPerseguidor.X || motor.Inimigos()[1].Y != posPerseguidor.Y {
		t.Fatalf("inimigos nao podem se mover em EstadoLevelUp")
	}

	// Escolher melhoria 0 -> retorna a EstadoExploracao.
	if !motor.AplicarMelhoria(0) {
		t.Fatalf("AplicarMelhoria(0) deveria retornar true")
	}
	if motor.Estado() != EstadoExploracao {
		t.Fatalf("esperado retorno para EstadoExploracao, obtido %v", motor.Estado())
	}

	// Forcar nivel 4 -> 5 para testar EstadoMarco (a cada 5 niveis).
	motor.jogador.Nivel = 4
	motor.jogador.XP = motor.jogador.XPProximoNivel
	motor.verificarLevelUp()
	if motor.Estado() != EstadoMarco {
		t.Fatalf("nivel 5 deveria disparar EstadoMarco, obtido %v", motor.Estado())
	}
	motor.AplicarMelhoria(1)
	if motor.Estado() != EstadoExploracao {
		t.Fatalf("apos aplicar Marco deveria retornar a EstadoExploracao")
	}
}

func TestLojaComprasValidasEInvalidasEDescidaDeAndar(t *testing.T) {
	motor := NovaRun(ConfigRun{Seed: 99, Classe: ClasseLadino, Elemento: ElementoAgua})
	motor.DefinirInimigos(nil)

	// Abrir portal e entrar nele no andar 1 -> EstadoLoja.
	motor.portalAberto = true
	p := motor.Mapa().PortalPonto
	motor.mapa.definirCelulaSegura(p.X-1, p.Y, CelulaChao)
	motor.jogador.X = p.X - 1
	motor.jogador.Y = p.Y
	motor.Avancar(100*time.Millisecond, Acao{Tipo: AcaoMoverLeste})

	if motor.Estado() != EstadoLoja {
		t.Fatalf("entrar no portal aberto no andar 1 deveria abrir EstadoLoja, obtido %v", motor.Estado())
	}

	// Compra com ouro insuficiente deve falhar sem deixar ouro negativo.
	motor.jogador.Ouro = 5
	if motor.ComprarItemLoja(0) {
		t.Fatalf("compra com ouro insuficiente deveria retornar false")
	}
	if motor.Jogador().Ouro < 0 {
		t.Fatalf("ouro nunca pode ficar negativo")
	}

	// Compra valida deduz ouro e aplica efeito.
	motor.jogador.Ouro = 100
	pocoesAntes := motor.Jogador().Pocoes
	if !motor.ComprarItemLoja(0) {
		t.Fatalf("compra de pocao com 100 ouro deveria ter sucesso")
	}
	if motor.Jogador().Pocoes != pocoesAntes+1 || motor.Jogador().Ouro >= 100 {
		t.Fatalf("compra deveria incrementar pocoes e descontar ouro")
	}

	// Sair da loja desce para o andar 2 com bioma distinto e fecha portal.
	bioma1 := motor.Mapa().Bioma
	if !motor.SairDaLojaEDescer() {
		t.Fatalf("SairDaLojaEDescer deveria avancar para o andar 2")
	}
	if motor.AndarAtual() != 2 || motor.Estado() != EstadoExploracao || motor.PortalAberto() {
		t.Fatalf("estado invalido apos descer da loja: andar=%d estado=%v portal=%v",
			motor.AndarAtual(), motor.Estado(), motor.PortalAberto())
	}
	if motor.Mapa().Bioma == bioma1 {
		t.Fatalf("andar 2 nao deveria repetir bioma do andar 1")
	}
}

func TestReplayHeadlessDeterministicoAteVitoriaEGameOver(t *testing.T) {
	simularAteVitoria := func(seed uint64) (EstadoJogo, int, int, int, [TotalAndares]Bioma) {
		m := NovaRun(ConfigRun{Seed: seed, Classe: ClasseGuerreiro, Elemento: ElementoFogo})
		for andar := 1; andar <= TotalAndares; andar++ {
			// Localizar Boss do andar, posiciona-lo adjacente e derrota-lo.
			j := m.Jogador()
			for i := range m.inimigos {
				if m.inimigos[i].Tier == TierBoss {
					m.inimigos[i].X = j.X
					m.inimigos[i].Y = j.Y + 1
					m.inimigos[i].HP = 1
					break
				}
			}
			m.Avancar(100*time.Millisecond, Acao{Tipo: AcaoAtaqueBasico})
			for m.Estado() == EstadoLevelUp || m.Estado() == EstadoMarco {
				m.AplicarMelhoria(0)
			}
			if andar < TotalAndares {
				// Entrar no portal -> Loja -> Descer.
				m.estado = EstadoLoja
				m.SairDaLojaEDescer()
			}
		}
		j := m.Jogador()
		return m.Estado(), j.Nivel, j.Abates, j.Ouro, m.OrdemBiomas()
	}

	e1, nv1, ab1, ou1, b1 := simularAteVitoria(2026)
	e2, nv2, ab2, ou2, b2 := simularAteVitoria(2026)

	if e1 != EstadoVitoria {
		t.Fatalf("esperado EstadoVitoria apos derrotar Boss Final do 3o andar, obtido %v", e1)
	}
	if e1 != e2 || nv1 != nv2 || ab1 != ab2 || ou1 != ou2 || b1 != b2 {
		t.Fatalf("replay deterministico ate Vitoria divergiu entre execucoes com mesma seed")
	}

	// Replay deterministico ate Game Over.
	simularAteGameOver := func(seed uint64) (EstadoJogo, int) {
		m := NovaRun(ConfigRun{Seed: seed, Classe: ClasseMago, Elemento: ElementoVento})
		m.aplicarDanoNoJogador(9999, ElementoFogo, 1.3, EventoDanoRecebido)
		return m.Estado(), m.Jogador().HP
	}
	g1, hp1 := simularAteGameOver(2026)
	g2, hp2 := simularAteGameOver(2026)
	if g1 != EstadoGameOver || hp1 != 0 || g1 != g2 || hp1 != hp2 {
		t.Fatalf("esperado EstadoGameOver deterministico com HP=0, obtido (%v,%d) vs (%v,%d)", g1, hp1, g2, hp2)
	}
}

func TestPausaImediataNoMesmoTickDeLevelUpELoja(t *testing.T) {
	motor := NovaRun(ConfigRun{Seed: 42, Classe: ClasseGuerreiro, Elemento: ElementoFogo})
	j := motor.Jogador()

	// Inimigo 1 (MiniBoss 1 HP) dispara LevelUp ao morrer;
	// Inimigo 2 esta prestes a concluir telegrafia (10ms) exatamente sobre o jogador no MESMO tick!
	motor.DefinirInimigos([]Inimigo{
		{ID: 1, Nome: "AlvoXP", Tier: TierMiniBoss, Elemento: ElementoVento, X: j.X, Y: j.Y + 1, HP: 1, HPMax: 80, Vivo: true},
		{
			ID:                  2,
			Nome:                "AmeacaTelegrafada",
			Tier:                TierComum,
			Elemento:            ElementoAgua,
			X:                   j.X + 1,
			Y:                   j.Y,
			HP:                  60,
			HPMax:               60,
			Ataque:              45,
			Defesa:              0,
			EstadoIA:            EstadoIATelegrafia,
			TimerEstado:         10 * time.Millisecond,
			CelulasTelegrafadas: []Ponto{{X: j.X, Y: j.Y}},
			Vivo:                true,
		},
	})

	hpAntes := motor.Jogador().HP
	evs := motor.Avancar(50*time.Millisecond, Acao{Tipo: AcaoAtaqueBasico})

	if motor.Estado() != EstadoLevelUp {
		t.Fatalf("esperado EstadoLevelUp no mesmo tick, obtido %v", motor.Estado())
	}
	for _, ev := range evs {
		if ev.Tipo == EventoDanoRecebido {
			t.Fatalf("inimigo nao deveria concluir ataque no mesmo tick em que o jogo pausou para LevelUp")
		}
	}
	if motor.Jogador().HP < hpAntes {
		t.Fatalf("HP do jogador nao deveria diminuir no mesmo tick de LevelUp: antes=%d depois=%d", hpAntes, motor.Jogador().HP)
	}
}
