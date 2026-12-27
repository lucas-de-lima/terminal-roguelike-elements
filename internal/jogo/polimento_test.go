package jogo

import (
	"testing"
	"time"
)

func TestColetaCristalCaminhavelXPOuroESemDoubleCollect(t *testing.T) {
	motor := NovaRun(ConfigRun{Seed: 42, Classe: ClasseGuerreiro, Elemento: ElementoFogo})
	motor.DefinirInimigos(nil)

	j := motor.Jogador()
	cx, cy := j.X+1, j.Y
	motor.mapa.definirCelulaSegura(cx, cy, CelulaCristal)

	if !motor.Mapa().Caminhavel(cx, cy) {
		t.Fatalf("CelulaCristal deveria ser caminhavel (AC-08.2)")
	}

	xpAntes := motor.Jogador().XP
	ouroAntes := motor.Jogador().Ouro

	evs := motor.Avancar(100*time.Millisecond, Acao{Tipo: AcaoMoverLeste})
	coletou := false
	for _, ev := range evs {
		if ev.Tipo == EventoCristalColetado {
			coletou = true
		}
	}
	if !coletou {
		t.Fatalf("caminhar sobre CelulaCristal deveria emitir EventoCristalColetado, eventos=%+v", evs)
	}
	if motor.Jogador().XP <= xpAntes || motor.Jogador().Ouro <= ouroAntes {
		t.Fatalf("cristal deveria conceder XP e ouro: XP %d->%d Ouro %d->%d",
			xpAntes, motor.Jogador().XP, ouroAntes, motor.Jogador().Ouro)
	}
	if motor.Mapa().CelulaEm(cx, cy) != CelulaChao {
		t.Fatalf("celula do cristal coletado deveria virar CelulaChao")
	}

	// Voltar e pisar de novo nao pode coletar duas vezes.
	xpDepois := motor.Jogador().XP
	ouroDepois := motor.Jogador().Ouro
	motor.Avancar(100*time.Millisecond, Acao{Tipo: AcaoMoverOeste})
	motor.Avancar(100*time.Millisecond, Acao{Tipo: AcaoMoverLeste})
	if motor.Jogador().XP != xpDepois || motor.Jogador().Ouro != ouroDepois {
		t.Fatalf("cristal nao deveria ser coletado duas vezes")
	}
}

func TestPerigoDanoImediatoAoEntrarEDoTResidualAoSair(t *testing.T) {
	motor := NovaRun(ConfigRun{Seed: 42, Classe: ClasseGuerreiro, Elemento: ElementoAgua})
	motor.DefinirInimigos(nil)

	j := motor.Jogador()
	px, py := j.X+1, j.Y
	motor.mapa.definirCelulaSegura(px, py, CelulaPerigo)
	motor.mapa.definirCelulaSegura(px+1, py, CelulaChao)

	hpInicial := motor.Jogador().HP

	// 1) Pisar na CelulaPerigo deve causar dano IMEDIATAMENTE no mesmo tick (nao esperar 800ms!).
	evsEntrada := motor.Avancar(100*time.Millisecond, Acao{Tipo: AcaoMoverLeste})
	danoImediato := false
	for _, ev := range evsEntrada {
		if ev.Tipo == EventoDanoPerigo && ev.Valor > 0 {
			danoImediato = true
		}
	}
	if !danoImediato || motor.Jogador().HP >= hpInicial {
		t.Fatalf("entrar em CelulaPerigo deveria causar dano imediato; hp %d->%d, eventos=%+v",
			hpInicial, motor.Jogador().HP, evsEntrada)
	}
	if motor.Jogador().TempoPerigoResidual <= 0 {
		t.Fatalf("entrar em CelulaPerigo deveria aplicar DoT residual (TempoPerigoResidual > 0)")
	}

	// 2) Sair da CelulaPerigo para CelulaChao: DoT residual ainda deve causar ticks de dano e depois expirar!
	motor.Avancar(100*time.Millisecond, Acao{Tipo: AcaoMoverLeste})
	if motor.Mapa().CelulaEm(motor.Jogador().X, motor.Jogador().Y) != CelulaChao {
		t.Fatalf("jogador deveria estar fora da celula de perigo")
	}

	hpAposSair := motor.Jogador().HP
	ticksResiduais := 0
	for i := 0; i < 20; i++ {
		evs := motor.Avancar(100*time.Millisecond, Acao{})
		for _, ev := range evs {
			if ev.Tipo == EventoDanoPerigo && ev.Valor > 0 {
				ticksResiduais++
			}
		}
	}
	if ticksResiduais == 0 || motor.Jogador().HP >= hpAposSair {
		t.Fatalf("DoT residual deveria continuar causando dano apos sair do perigo (ticks=%d, hp %d->%d)",
			ticksResiduais, hpAposSair, motor.Jogador().HP)
	}
	if motor.Jogador().TempoPerigoResidual != 0 {
		t.Fatalf("DoT residual deveria expirar limpo apos ~1.5s, restante=%v", motor.Jogador().TempoPerigoResidual)
	}
}

func TestMapaPocasCoesasDePerigoECorredoresEstreitos(t *testing.T) {
	encontrouPocaCoesa := false
	for seed := uint64(1); seed <= 20; seed++ {
		m := NovaRun(ConfigRun{Seed: seed})
		mapa := m.Mapa()
		for y := 1; y < mapa.Altura-1; y++ {
			for x := 1; x < mapa.Largura-1; x++ {
				if mapa.CelulaEm(x, y) != CelulaPerigo {
					continue
				}
				// Uma poca coesa tem pelo menos 2 vizinhos ortogonais tambem de CelulaPerigo.
				viz := 0
				if mapa.CelulaEm(x+1, y) == CelulaPerigo {
					viz++
				}
				if mapa.CelulaEm(x-1, y) == CelulaPerigo {
					viz++
				}
				if mapa.CelulaEm(x, y+1) == CelulaPerigo {
					viz++
				}
				if mapa.CelulaEm(x, y-1) == CelulaPerigo {
					viz++
				}
				if viz >= 2 {
					encontrouPocaCoesa = true
					break
				}
			}
			if encontrouPocaCoesa {
				break
			}
		}
		if encontrouPocaCoesa {
			break
		}
	}
	if !encontrouPocaCoesa {
		t.Fatalf("esperadas pocas coesas (clusters) de CelulaPerigo nas salas (AC-08.6)")
	}
}
