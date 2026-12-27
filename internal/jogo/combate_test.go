package jogo

import (
	"testing"
	"time"
)

func TestMiraEmConeEAutoMiraSuaveECooldownsIndependentes(t *testing.T) {
	motor := NovaRun(ConfigRun{
		Seed:     42,
		Classe:   ClasseMago,
		Elemento: ElementoFogo,
	})
	// Virar jogador para o Leste antes de posicionar alvos no cone Leste e atras (Oeste).
	motor.Avancar(100*time.Millisecond, Acao{Tipo: AcaoMoverLeste})
	j := motor.Jogador()
	motor.DefinirInimigos([]Inimigo{
		{ID: 1, Nome: "AlvoPerto", Tier: TierComum, Elemento: ElementoVento, X: j.X + 2, Y: j.Y + 1, HP: 100, HPMax: 100, Ataque: 5, Defesa: 2, Vivo: true},
		{ID: 2, Nome: "AlvoLonge", Tier: TierComum, Elemento: ElementoVento, X: j.X + 4, Y: j.Y, HP: 100, HPMax: 100, Ataque: 5, Defesa: 2, Vivo: true},
		{ID: 3, Nome: "AlvoAtras", Tier: TierComum, Elemento: ElementoVento, X: j.X - 2, Y: j.Y, HP: 100, HPMax: 100, Ataque: 5, Defesa: 2, Vivo: true},
	})

	// Ataque basico (Espaco) deve acertar o inimigo mais proximo no cone Leste (ID 1) com +30% (Fogo > Vento).
	eventos := motor.Avancar(33*time.Millisecond, Acao{Tipo: AcaoAtaqueBasico})
	acertouID1 := false
	for _, ev := range eventos {
		if ev.Tipo == EventoDanoCausado && ev.AlvoID == 1 {
			acertouID1 = true
			if ev.MultiplicadorElem != 1.30 {
				t.Fatalf("esperado multiplicador +30%% (1.30) para Fogo -> Vento, obtido %.2f", ev.MultiplicadorElem)
			}
		}
		if ev.Tipo == EventoDanoCausado && ev.AlvoID == 3 {
			t.Fatalf("alvo atras do jogador (ID 3) nao deveria ser atingido pelo cone Leste")
		}
	}
	if !acertouID1 {
		t.Fatalf("auto-mira em cone deveria ter atingido AlvoPerto (ID 1), eventos=%+v", eventos)
	}

	// Cooldown do ataque basico impede disparo imediato, mas Habilidade 1 (cooldown independente) deve disparar!
	evBloqueado := motor.Avancar(16*time.Millisecond, Acao{Tipo: AcaoAtaqueBasico})
	for _, ev := range evBloqueado {
		if ev.Tipo == EventoAtaqueExecutado {
			t.Fatalf("ataque basico em cooldown nao deveria disparar novamente")
		}
	}

	evHab1 := motor.Avancar(16*time.Millisecond, Acao{Tipo: AcaoHabilidade1})
	disparouHab1 := false
	for _, ev := range evHab1 {
		if ev.Tipo == EventoAtaqueExecutado {
			disparouHab1 = true
		}
	}
	if !disparouHab1 {
		t.Fatalf("habilidade 1 deveria ter cooldown independente do ataque basico")
	}

	// Habilidades 2 e 3 tambem tem cooldowns independentes e emitem EventoAtaqueExecutado / EventoInimigoAbatido.
	motor.DefinirInimigos([]Inimigo{
		{ID: 4, Nome: "Fragil", Tier: TierComum, Elemento: ElementoVento, X: j.X + 1, Y: j.Y, HP: 5, HPMax: 5, Ataque: 1, Defesa: 0, Vivo: true},
	})
	evHab2 := motor.Avancar(16*time.Millisecond, Acao{Tipo: AcaoHabilidade2})
	abateu := false
	for _, ev := range evHab2 {
		if ev.Tipo == EventoInimigoAbatido && ev.AlvoID == 4 {
			abateu = true
		}
	}
	if !abateu || motor.Jogador().CooldownHabilidades[1] <= 0 {
		t.Fatalf("habilidade 2 deveria abater alvo fragil e entrar em cooldown, eventos=%+v", evHab2)
	}

	evHab3 := motor.Avancar(16*time.Millisecond, Acao{Tipo: AcaoHabilidade3})
	disparouHab3 := false
	for _, ev := range evHab3 {
		if ev.Tipo == EventoAtaqueExecutado {
			disparouHab3 = true
		}
	}
	if !disparouHab3 || motor.Jogador().CooldownHabilidades[2] <= 0 {
		t.Fatalf("habilidade 3 deveria disparar de forma independente e entrar em cooldown")
	}
}

func TestTodos5EfeitosAssinaturaElementais(t *testing.T) {
	elementos := TodosElementos()

	for _, elem := range elementos {
		motor := NovaRun(ConfigRun{
			Seed:     100 + uint64(elem),
			Classe:   ClasseGuerreiro,
			Elemento: elem,
		})
		j := motor.Jogador()

		// Inimigo principal adjacente + secundario proximo (para Raio Choque em Cadeia).
		motor.DefinirInimigos([]Inimigo{
			{ID: 10, Nome: "Dummy1", Tier: TierComum, Elemento: ElementoFogo, X: j.X, Y: j.Y + 1, HP: 300, HPMax: 300, Ataque: 10, Defesa: 2, Vivo: true},
			{ID: 11, Nome: "Dummy2", Tier: TierComum, Elemento: ElementoFogo, X: j.X + 2, Y: j.Y + 1, HP: 300, HPMax: 300, Ataque: 10, Defesa: 2, Vivo: true},
		})

		// Habilidade 1 (Corte Giratorio — FormaNova) aplica o efeito assinatura do elemento.
		eventos := motor.Avancar(33*time.Millisecond, Acao{Tipo: AcaoHabilidade1})

		emitiuEfeito := false
		for _, ev := range eventos {
			if ev.Tipo == EventoEfeitoElemental && ev.Efeito == ObterElemento(elem).Efeito {
				emitiuEfeito = true
			}
		}
		if !emitiuEfeito {
			t.Fatalf("elemento %v deveria emitir EventoEfeitoElemental (%v), eventos=%+v",
				elem, ObterElemento(elem).Efeito, eventos)
		}

		switch elem {
		case ElementoFogo:
			// Queimadura deve causar dano periodico ao avancar 600ms.
			hpAntes := motor.Inimigos()[0].HP
			for i := 0; i < 7; i++ {
				motor.Avancar(100*time.Millisecond, Acao{})
			}
			if motor.Inimigos()[0].HP >= hpAntes {
				t.Fatalf("Fogo (Queimadura) deveria reduzir HP periodicamente: antes=%d depois=%d",
					hpAntes, motor.Inimigos()[0].HP)
			}
		case ElementoVento:
			// Recuo deve empurrar inimigo para longe do jogador.
			in := motor.Inimigos()[0]
			if in.X == j.X && in.Y == j.Y+1 {
				t.Fatalf("Vento (Recuo) deveria ter empurrado inimigo de (%d,%d)", j.X, j.Y+1)
			}
		case ElementoRaio:
			// Choque em Cadeia deve atingir o inimigo secundario (ID 11).
			if motor.Inimigos()[1].HP >= 300 {
				t.Fatalf("Raio (Choque em Cadeia) deveria causar dano ao inimigo secundario ID 11")
			}
		case ElementoTerra:
			// Escudo + Atordoamento no alvo.
			if motor.Jogador().Escudo <= 0 {
				t.Fatalf("Terra (Egide) deveria conceder escudo temporario ao jogador")
			}
			if motor.Inimigos()[0].TempoAtordoado <= 0 {
				t.Fatalf("Terra (Egide) deveria atordoar o inimigo atingido")
			}
		case ElementoAgua:
			// Lentidao no alvo + regeneracao no jogador.
			if motor.Inimigos()[0].TempoLentidao <= 0 {
				t.Fatalf("Agua (Fluxo) deveria aplicar lentidao ao inimigo")
			}
			if motor.Jogador().TempoRegenAgua <= 0 {
				t.Fatalf("Agua (Fluxo) deveria ativar regeneracao temporaria no jogador")
			}
		}
	}
}

func TestPocaoFuncionalEDanoEmZonaDePerigo(t *testing.T) {
	motor := NovaRun(ConfigRun{
		Seed:     42,
		Classe:   ClasseGuerreiro,
		Elemento: ElementoFogo,
	})
	motor.DefinirInimigos(nil)

	pocoesIniciais := motor.Jogador().Pocoes
	if pocoesIniciais <= 0 {
		t.Fatalf("jogador deveria iniciar com pelo menos 1 pocao")
	}

	// Com HP cheio, usar pocao ('h') deve ser no-op seguro (nao desperdicando pocao).
	evNoOp := motor.Avancar(33*time.Millisecond, Acao{Tipo: AcaoUsarPocao})
	if motor.Jogador().Pocoes != pocoesIniciais {
		t.Fatalf("pocao nao deveria ser consumida com HP cheio")
	}
	if len(evNoOp) != 0 {
		t.Fatalf("no-op de pocao nao deveria emitir evento")
	}

	// Aplicar dano ao jogador e usar pocao -> cura ate HPMax e decrementa contador.
	motor.aplicarDanoNoJogador(40, ElementoFogo, 1.0, EventoDanoRecebido)
	hpFerido := motor.Jogador().HP
	evCura := motor.Avancar(33*time.Millisecond, Acao{Tipo: AcaoUsarPocao})
	if motor.Jogador().HP <= hpFerido {
		t.Fatalf("pocao deveria curar HP: antes=%d depois=%d", hpFerido, motor.Jogador().HP)
	}
	if motor.Jogador().Pocoes != pocoesIniciais-1 {
		t.Fatalf("pocao deveria decrementar contador: esperado %d, obtido %d",
			pocoesIniciais-1, motor.Jogador().Pocoes)
	}
	emitiuCura := false
	for _, ev := range evCura {
		if ev.Tipo == EventoCura && ev.Valor > 0 {
			emitiuCura = true
		}
	}
	if !emitiuCura {
		t.Fatalf("uso de pocao deveria emitir EventoCura")
	}

	// Zona de perigo (CelulaPerigo): posicionar jogador sobre perigo e avancar 1s -> deve emitir EventoDanoPerigo.
	mapa := motor.Mapa()
	var perigo Ponto
	achou := false
	for y := 1; y < mapa.Altura-1 && !achou; y++ {
		for x := 1; x < mapa.Largura-1; x++ {
			if mapa.CelulaEm(x, y) == CelulaPerigo {
				perigo = Ponto{X: x, Y: y}
				achou = true
				break
			}
		}
	}
	if !achou {
		t.Fatalf("esperado ao menos 1 CelulaPerigo no mapa")
	}
	motor.jogador.X = perigo.X
	motor.jogador.Y = perigo.Y
	hpAntesPerigo := motor.Jogador().HP
	tomouPerigo := false
	for i := 0; i < 10; i++ {
		evs := motor.Avancar(100*time.Millisecond, Acao{})
		for _, ev := range evs {
			if ev.Tipo == EventoDanoPerigo {
				tomouPerigo = true
			}
		}
	}
	if !tomouPerigo || motor.Jogador().HP >= hpAntesPerigo {
		t.Fatalf("permanecer em CelulaPerigo deveria aplicar dano periodico e emitir EventoDanoPerigo")
	}
}
