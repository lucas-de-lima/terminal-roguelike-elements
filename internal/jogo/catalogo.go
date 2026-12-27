package jogo

import (
	"fmt"
	"time"
)

// ClasseID identifica o arquetipo de classe jogavel (zero string-typing).
type ClasseID uint8

const (
	ClasseGuerreiro ClasseID = iota
	ClasseMago
	ClasseLadino
)

// TodasClasses retorna as 3 classes disponiveis por valor.
func TodasClasses() [3]ClasseID {
	return [3]ClasseID{ClasseGuerreiro, ClasseMago, ClasseLadino}
}

// ElementoID identifica uma das 5 infusoes elementais do ciclo ±30%.
type ElementoID uint8

const (
	ElementoFogo ElementoID = iota
	ElementoVento
	ElementoRaio
	ElementoTerra
	ElementoAgua
)

// TodosElementos retorna os 5 elementos na ordem do ciclo de vantagem.
func TodosElementos() [5]ElementoID {
	return [5]ElementoID{
		ElementoFogo,
		ElementoVento,
		ElementoRaio,
		ElementoTerra,
		ElementoAgua,
	}
}

// TipoEfeitoElemental identifica o efeito assinatura de cada elemento em combate.
type TipoEfeitoElemental uint8

const (
	EfeitoQueimadura TipoEfeitoElemental = iota
	EfeitoRecuoRajada
	EfeitoChoqueCadeia
	EfeitoEscudoImpacto
	EfeitoLentidaoFluxo
)

// FormaHabilidade descreve a geometria de alcance de um ataque ou habilidade no grid.
type FormaHabilidade uint8

const (
	FormaCone FormaHabilidade = iota
	FormaArea
	FormaProjetil
	FormaInvestida
	FormaNova
)

// Habilidade descreve um ataque basico ou habilidade de classe infundida com elemento.
type Habilidade struct {
	Nome              string
	Descricao         string
	Forma             FormaHabilidade
	Alcance           int
	MultiplicadorDano float64
	Cooldown          time.Duration
	AplicaEfeito      bool
}

// DefinicaoClasse define os atributos-base e kit de habilidades de uma classe.
type DefinicaoClasse struct {
	ID            ClasseID
	Nome          string
	Resumo        string
	HPBase        int
	AtaqueBase    int
	DefesaBase    int
	CriticoBase   float64
	CooldownPasso time.Duration
	AtaqueBasico  Habilidade
	Habilidades   [3]Habilidade
}

// DefinicaoElemento define a identidade, ciclo ±30% e efeito assinatura de um elemento.
type DefinicaoElemento struct {
	ID              ElementoID
	Nome            string
	Adjetivo        string
	Efeito          TipoEfeitoElemental
	NomeEfeito      string
	DescricaoEfeito string
	ForteContra     ElementoID
	FracoContra     ElementoID
	BonusHP         int
	BonusAtaque     int
	BonusDefesa     int
	BonusCritico    float64
}

// FichaCombinacao representa o resultado imutavel da composicao Classe x Elemento (15 combinacoes).
type FichaCombinacao struct {
	Classe        DefinicaoClasse
	Elemento      DefinicaoElemento
	Titulo        string
	HPMax         int
	Ataque        int
	Defesa        int
	Critico       float64
	CooldownPasso time.Duration
	AtaqueBasico  Habilidade
	Habilidades   [3]Habilidade
}

// ObterClasse retorna uma copia imutavel da definicao de classe solicitada.
func ObterClasse(id ClasseID) DefinicaoClasse {
	switch id {
	case ClasseMago:
		return DefinicaoClasse{
			ID:            ClasseMago,
			Nome:          "Mago Elementalista",
			Resumo:        "Alto dano em área e alcance arcano com controle de grupo.",
			HPBase:        95,
			AtaqueBase:    18,
			DefesaBase:    6,
			CriticoBase:   0.15,
			CooldownPasso: 55 * time.Millisecond,
			AtaqueBasico: Habilidade{
				Nome:              "Disparo Arcano",
				Descricao:         "Dispara um projétil concentrado na direção da mira.",
				Forma:             FormaProjetil,
				Alcance:           5,
				MultiplicadorDano: 1.0,
				Cooldown:          350 * time.Millisecond,
				AplicaEfeito:      false,
			},
			Habilidades: [3]Habilidade{
				{
					Nome:              "Orbe Elemental",
					Descricao:         "Lança esfera de energia que explode no impacto.",
					Forma:             FormaProjetil,
					Alcance:           6,
					MultiplicadorDano: 1.55,
					Cooldown:          2500 * time.Millisecond,
					AplicaEfeito:      true,
				},
				{
					Nome:              "Nova Arcana",
					Descricao:         "Pulso radial que atinge todos os inimigos próximos.",
					Forma:             FormaNova,
					Alcance:           3,
					MultiplicadorDano: 1.45,
					Cooldown:          4000 * time.Millisecond,
					AplicaEfeito:      true,
				},
				{
					Nome:              "Cataclismo",
					Descricao:         "Tempestade concentrada em área de alto impacto elemental.",
					Forma:             FormaArea,
					Alcance:           5,
					MultiplicadorDano: 2.10,
					Cooldown:          7000 * time.Millisecond,
					AplicaEfeito:      true,
				},
			},
		}

	case ClasseLadino:
		return DefinicaoClasse{
			ID:            ClasseLadino,
			Nome:          "Ladino",
			Resumo:        "Mobilidade superior, golpes velozes e alta taxa de crítico.",
			HPBase:        105,
			AtaqueBase:    16,
			DefesaBase:    7,
			CriticoBase:   0.25,
			CooldownPasso: 48 * time.Millisecond,
			AtaqueBasico: Habilidade{
				Nome:              "Corte Veloz",
				Descricao:         "Estocada rápida de curto alcance com alto potencial crítico.",
				Forma:             FormaCone,
				Alcance:           2,
				MultiplicadorDano: 1.0,
				Cooldown:          260 * time.Millisecond,
				AplicaEfeito:      false,
			},
			Habilidades: [3]Habilidade{
				{
					Nome:              "Passo Sombrio",
					Descricao:         "Avança em investida perfurante atravessando a guarda inimiga.",
					Forma:             FormaInvestida,
					Alcance:           4,
					MultiplicadorDano: 1.45,
					Cooldown:          2400 * time.Millisecond,
					AplicaEfeito:      true,
				},
				{
					Nome:              "Lâmina em Leque",
					Descricao:         "Dispara lâmina em cone atingindo múltiplos alvos à frente.",
					Forma:             FormaCone,
					Alcance:           3,
					MultiplicadorDano: 1.50,
					Cooldown:          3500 * time.Millisecond,
					AplicaEfeito:      true,
				},
				{
					Nome:              "Execução Elemental",
					Descricao:         "Golpe letal concentrado com dano massivo em alvo próximo.",
					Forma:             FormaCone,
					Alcance:           2,
					MultiplicadorDano: 2.20,
					Cooldown:          6000 * time.Millisecond,
					AplicaEfeito:      true,
				},
			},
		}

	default:
		return DefinicaoClasse{
			ID:            ClasseGuerreiro,
			Nome:          "Guerreiro",
			Resumo:        "Vanguarda resistente com golpes pesados e investidas.",
			HPBase:        130,
			AtaqueBase:    15,
			DefesaBase:    11,
			CriticoBase:   0.12,
			CooldownPasso: 55 * time.Millisecond,
			AtaqueBasico: Habilidade{
				Nome:              "Golpe de Espada",
				Descricao:         "Corte firme em arco curto na direção encarada.",
				Forma:             FormaCone,
				Alcance:           2,
				MultiplicadorDano: 1.0,
				Cooldown:          320 * time.Millisecond,
				AplicaEfeito:      false,
			},
			Habilidades: [3]Habilidade{
				{
					Nome:              "Corte Giratório",
					Descricao:         "Varre todas as células adjacentes com força elemental.",
					Forma:             FormaNova,
					Alcance:           2,
					MultiplicadorDano: 1.50,
					Cooldown:          2800 * time.Millisecond,
					AplicaEfeito:      true,
				},
				{
					Nome:              "Investida Brutal",
					Descricao:         "Avança em linha reta quebrando a formação inimiga.",
					Forma:             FormaInvestida,
					Alcance:           4,
					MultiplicadorDano: 1.65,
					Cooldown:          4200 * time.Millisecond,
					AplicaEfeito:      true,
				},
				{
					Nome:              "Impacto Sísmico",
					Descricao:         "Golpe esmagador em cone amplo carregado com o elemento.",
					Forma:             FormaArea,
					Alcance:           3,
					MultiplicadorDano: 2.05,
					Cooldown:          6500 * time.Millisecond,
					AplicaEfeito:      true,
				},
			},
		}
	}
}

// ObterElemento retorna uma copia imutavel da definicao de elemento solicitada.
func ObterElemento(id ElementoID) DefinicaoElemento {
	switch id {
	case ElementoVento:
		return DefinicaoElemento{
			ID:              ElementoVento,
			Nome:            "Vento",
			Adjetivo:        "Ciclônico",
			Efeito:          EfeitoRecuoRajada,
			NomeEfeito:      "Rajada de Recuo",
			DescricaoEfeito: "Empurra inimigos até 2 células e acelera o ritmo.",
			ForteContra:     ElementoRaio,
			FracoContra:     ElementoFogo,
			BonusHP:         0,
			BonusAtaque:     1,
			BonusDefesa:     0,
			BonusCritico:    0.05,
		}
	case ElementoRaio:
		return DefinicaoElemento{
			ID:              ElementoRaio,
			Nome:            "Raio",
			Adjetivo:        "Voltaico",
			Efeito:          EfeitoChoqueCadeia,
			NomeEfeito:      "Choque em Cadeia",
			DescricaoEfeito: "Salta descarga elétrica para um inimigo próximo.",
			ForteContra:     ElementoTerra,
			FracoContra:     ElementoVento,
			BonusHP:         -5,
			BonusAtaque:     3,
			BonusDefesa:     0,
			BonusCritico:    0.06,
		}
	case ElementoTerra:
		return DefinicaoElemento{
			ID:              ElementoTerra,
			Nome:            "Terra",
			Adjetivo:        "Telúrico",
			Efeito:          EfeitoEscudoImpacto,
			NomeEfeito:      "Égide de Impacto",
			DescricaoEfeito: "Gera escudo temporário e reduz mobilidade do alvo.",
			ForteContra:     ElementoAgua,
			FracoContra:     ElementoRaio,
			BonusHP:         20,
			BonusAtaque:     0,
			BonusDefesa:     4,
			BonusCritico:    0.0,
		}
	case ElementoAgua:
		return DefinicaoElemento{
			ID:              ElementoAgua,
			Nome:            "Água",
			Adjetivo:        "Abissal",
			Efeito:          EfeitoLentidaoFluxo,
			NomeEfeito:      "Fluxo Regenerador",
			DescricaoEfeito: "Desacelera inimigos e restaura leve vitalidade.",
			ForteContra:     ElementoFogo,
			FracoContra:     ElementoTerra,
			BonusHP:         10,
			BonusAtaque:     1,
			BonusDefesa:     2,
			BonusCritico:    0.02,
		}
	default:
		return DefinicaoElemento{
			ID:              ElementoFogo,
			Nome:            "Fogo",
			Adjetivo:        "Flamejante",
			Efeito:          EfeitoQueimadura,
			NomeEfeito:      "Queimadura",
			DescricaoEfeito: "Incendeia o alvo causando dano contínuo.",
			ForteContra:     ElementoVento,
			FracoContra:     ElementoAgua,
			BonusHP:         5,
			BonusAtaque:     4,
			BonusDefesa:     0,
			BonusCritico:    0.03,
		}
	}
}

// MultiplicadorElemental aplica o ciclo exato ±30% (Fogo > Vento > Raio > Terra > Agua > Fogo).
func MultiplicadorElemental(atacante, defensor ElementoID) float64 {
	defAtk := ObterElemento(atacante)
	if defAtk.ForteContra == defensor {
		return 1.30
	}
	if defAtk.FracoContra == defensor {
		return 0.70
	}
	return 1.00
}

// ComporCombinacao combina imutavelmente uma classe e um elemento (matriz 3x5).
func ComporCombinacao(classe ClasseID, elemento ElementoID) FichaCombinacao {
	dc := ObterClasse(classe)
	de := ObterElemento(elemento)

	hpMax := dc.HPBase + de.BonusHP
	if hpMax < 50 {
		hpMax = 50
	}
	ataque := dc.AtaqueBase + de.BonusAtaque
	if ataque < 5 {
		ataque = 5
	}
	defesa := dc.DefesaBase + de.BonusDefesa
	if defesa < 0 {
		defesa = 0
	}
	critico := dc.CriticoBase + de.BonusCritico
	if critico > 0.75 {
		critico = 0.75
	}

	ataqueBasico := dc.AtaqueBasico
	ataqueBasico.Nome = fmt.Sprintf("%s %s", dc.AtaqueBasico.Nome, de.Adjetivo)

	var habilidades [3]Habilidade
	for i, h := range dc.Habilidades {
		h.Nome = fmt.Sprintf("%s %s", h.Nome, de.Adjetivo)
		h.Descricao = fmt.Sprintf("%s (%s)", h.Descricao, de.NomeEfeito)
		habilidades[i] = h
	}

	return FichaCombinacao{
		Classe:        dc,
		Elemento:      de,
		Titulo:        fmt.Sprintf("%s %s", dc.Nome, de.Adjetivo),
		HPMax:         hpMax,
		Ataque:        ataque,
		Defesa:        defesa,
		Critico:       critico,
		CooldownPasso: dc.CooldownPasso,
		AtaqueBasico:  ataqueBasico,
		Habilidades:   habilidades,
	}
}
