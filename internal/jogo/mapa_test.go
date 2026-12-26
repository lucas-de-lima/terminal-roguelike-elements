package jogo

import (
	"testing"
	"time"
)

func TestOrdemBiomasSemRepeticaoEmMultiplasSeeds(t *testing.T) {
	for seed := uint64(1); seed <= 60; seed++ {
		motor := NovaRun(ConfigRun{Seed: seed})
		ordem := motor.OrdemBiomas()

		vistos := make(map[Bioma]bool, TotalAndares)
		for i, b := range ordem {
			if vistos[b] {
				t.Fatalf("seed %d repetiu bioma %v no andar %d (ordem=%v)", seed, b, i+1, ordem)
			}
			vistos[b] = true
			if b.Nome() == "" {
				t.Fatalf("bioma %v retornou nome vazio", b)
			}
		}
		if len(vistos) != TotalAndares {
			t.Fatalf("seed %d deveria conter %d biomas distintos, obtido %d", seed, TotalAndares, len(vistos))
		}

		// Verificar que avancar os 3 andares percorre exatamente os 3 biomas distintos.
		biomasVisitados := make(map[Bioma]bool, TotalAndares)
		biomasVisitados[motor.Mapa().Bioma] = true
		if !motor.AvancarAndar() {
			t.Fatalf("seed %d deveria permitir avancar do andar 1 para 2", seed)
		}
		biomasVisitados[motor.Mapa().Bioma] = true
		if !motor.AvancarAndar() {
			t.Fatalf("seed %d deveria permitir avancar do andar 2 para 3", seed)
		}
		biomasVisitados[motor.Mapa().Bioma] = true
		if len(biomasVisitados) != TotalAndares {
			t.Fatalf("seed %d visitou apenas %d biomas distintos nos 3 andares", seed, len(biomasVisitados))
		}
	}
}

func TestFloodFillGaranteAlcancabilidadeEmMultiplasSeeds(t *testing.T) {
	for seed := uint64(1); seed <= 60; seed++ {
		motor := NovaRun(ConfigRun{Seed: seed})
		for andar := 1; andar <= TotalAndares; andar++ {
			mapa := motor.Mapa()
			if !mapa.Caminhavel(mapa.SpawnX, mapa.SpawnY) {
				t.Fatalf("seed %d andar %d: spawn (%d,%d) nao e caminhavel", seed, andar, mapa.SpawnX, mapa.SpawnY)
			}
			if len(mapa.Baus) == 0 {
				t.Fatalf("seed %d andar %d: esperado pelo menos 1 bau no mapa", seed, andar)
			}
			if !ValidarConectividade(mapa) {
				t.Fatalf("seed %d andar %d: Flood-Fill falhou em alcancar todos os baus e o Boss", seed, andar)
			}
			if andar < TotalAndares {
				motor.AvancarAndar()
			}
		}
	}
}

func TestNevoaDeGuerraVisibilidadeEPersistenciaExplorada(t *testing.T) {
	motor := NovaRun(ConfigRun{Seed: 42})
	mapa := motor.Mapa()
	spawnX, spawnY := motor.Jogador().X, motor.Jogador().Y

	if mapa.VisibilidadeEm(spawnX, spawnY) != VisibilidadeVisivel {
		t.Fatalf("spawn deveria iniciar como VisibilidadeVisivel")
	}

	// Verificar que existe ao menos uma celula distante ainda oculta no inicio.
	encontrouOculta := false
	for y := 0; y < mapa.Altura; y++ {
		for x := 0; x < mapa.Largura; x++ {
			if mapa.VisibilidadeEm(x, y) == VisibilidadeOculta {
				encontrouOculta = true
				break
			}
		}
		if encontrouOculta {
			break
		}
	}
	if !encontrouOculta {
		t.Fatalf("mapa 80x40 deveria possuir celulas inicialmente ocultas fora do raio de visao")
	}

	// Mover o jogador em qualquer direcao livre e garantir que celulas anteriores permanecem ao menos exploradas.
	direcoes := []TipoAcao{AcaoMoverLeste, AcaoMoverSul, AcaoMoverOeste, AcaoMoverNorte}
	moveu := false
	for _, acao := range direcoes {
		ev := motor.Avancar(100*time.Millisecond, Acao{Tipo: acao})
		if len(ev) > 0 && ev[0].Tipo == EventoPassoJogador {
			moveu = true
			break
		}
	}
	if !moveu {
		t.Fatalf("jogador deveria conseguir dar ao menos 1 passo a partir do spawn")
	}

	visSpawn := motor.Mapa().VisibilidadeEm(spawnX, spawnY)
	if visSpawn == VisibilidadeOculta {
		t.Fatalf("spawn visitado nunca deveria voltar para VisibilidadeOculta")
	}
}
