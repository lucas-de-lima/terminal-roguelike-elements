package jogo

import "math/rand/v2"

const (
	TotalAndares    = 3
	RaioVisaoPadrao = 11
)

// Bioma identifica o tema visual e ambiental de um andar.
type Bioma uint8

const (
	BiomaForjaAbissal Bioma = iota
	BiomaPantanoMiasmatico
	BiomaCriptaGlacial
)

// Nome retorna o nome legivel em pt-BR do bioma.
func (b Bioma) Nome() string {
	switch b {
	case BiomaForjaAbissal:
		return "Forja Abissal"
	case BiomaPantanoMiasmatico:
		return "Pântano Miasmático"
	case BiomaCriptaGlacial:
		return "Cripta Glacial"
	default:
		return "Abismo Desconhecido"
	}
}

// TipoCelula identifica o tipo estrutural de uma celula do mapa.
type TipoCelula uint8

const (
	CelulaChao TipoCelula = iota
	CelulaParede
	CelulaObstaculo
	CelulaPerigo
	CelulaCristal
	CelulaBau
	CelulaPortal
)

// EstadoVisibilidade controla a nevoa de guerra por celula.
type EstadoVisibilidade uint8

const (
	VisibilidadeOculta EstadoVisibilidade = iota
	VisibilidadeExplorada
	VisibilidadeVisivel
)

// Ponto representa uma coordenada inteira no grid do mapa.
type Ponto struct {
	X int
	Y int
}

type sala struct {
	x int
	y int
	w int
	h int
}

func (s sala) centro() Ponto {
	return Ponto{X: s.x + s.w/2, Y: s.y + s.h/2}
}

func (s sala) intersecta(outra sala, margem int) bool {
	return s.x-margem < outra.x+outra.w &&
		s.x+s.w+margem > outra.x &&
		s.y-margem < outra.y+outra.h &&
		s.y+s.h+margem > outra.y
}

// Mapa representa o grid 2D de celulas e visibilidade do andar atual.
type Mapa struct {
	Largura      int
	Altura       int
	Bioma        Bioma
	Andar        int
	celulas      []TipoCelula
	visibilidade []EstadoVisibilidade
	SpawnX       int
	SpawnY       int
	Baus         []Ponto
	BossPonto    Ponto
	PortalPonto  Ponto
}

// CelulaEm retorna o tipo de celula na coordenada informada.
// Coordenadas fora dos limites sao tratadas como parede.
func (m *Mapa) CelulaEm(x, y int) TipoCelula {
	if x < 0 || y < 0 || x >= m.Largura || y >= m.Altura {
		return CelulaParede
	}
	return m.celulas[y*m.Largura+x]
}

// Caminhavel informa se a coordenada pode ser ocupada pelo jogador.
func (m *Mapa) Caminhavel(x, y int) bool {
	switch m.CelulaEm(x, y) {
	case CelulaChao, CelulaPerigo, CelulaBau, CelulaPortal, CelulaCristal:
		return true
	default:
		return false
	}
}

// VisibilidadeEm retorna o estado de nevoa de guerra da celula (x, y).
func (m *Mapa) VisibilidadeEm(x, y int) EstadoVisibilidade {
	if x < 0 || y < 0 || x >= m.Largura || y >= m.Altura {
		return VisibilidadeOculta
	}
	return m.visibilidade[y*m.Largura+x]
}

// AtualizarVisibilidade recalcula celulas visiveis e preserva celulas exploradas.
func (m *Mapa) AtualizarVisibilidade(origemX, origemY, raio int) {
	if raio <= 0 {
		raio = RaioVisaoPadrao
	}
	for i, vis := range m.visibilidade {
		if vis == VisibilidadeVisivel {
			m.visibilidade[i] = VisibilidadeExplorada
		}
	}

	raioQuad := raio * raio
	minY := origemY - raio
	if minY < 0 {
		minY = 0
	}
	maxY := origemY + raio
	if maxY >= m.Altura {
		maxY = m.Altura - 1
	}
	minX := origemX - raio
	if minX < 0 {
		minX = 0
	}
	maxX := origemX + raio
	if maxX >= m.Largura {
		maxX = m.Largura - 1
	}

	for y := minY; y <= maxY; y++ {
		dy := y - origemY
		for x := minX; x <= maxX; x++ {
			dx := x - origemX
			if dx*dx+dy*dy > raioQuad {
				continue
			}
			if m.temLinhaDeVisao(origemX, origemY, x, y) {
				m.visibilidade[y*m.Largura+x] = VisibilidadeVisivel
			}
		}
	}
}

func (m *Mapa) temLinhaDeVisao(x0, y0, x1, y1 int) bool {
	dx := x1 - x0
	if dx < 0 {
		dx = -dx
	}
	dy := y1 - y0
	if dy < 0 {
		dy = -dy
	}
	sx := 1
	if x0 > x1 {
		sx = -1
	}
	sy := 1
	if y0 > y1 {
		sy = -1
	}
	err := dx - dy
	cx, cy := x0, y0

	for {
		if cx == x1 && cy == y1 {
			return true
		}
		if (cx != x0 || cy != y0) && m.CelulaEm(cx, cy) == CelulaParede {
			return false
		}
		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			cx += sx
		}
		if e2 < dx {
			err += dx
			cy += sy
		}
	}
}

// SortearBiomas embaralha os 3 biomas distintos de forma deterministica sem repeticao.
func SortearBiomas(rng *rand.Rand) [TotalAndares]Bioma {
	ordem := [TotalAndares]Bioma{
		BiomaForjaAbissal,
		BiomaPantanoMiasmatico,
		BiomaCriptaGlacial,
	}
	for i := len(ordem) - 1; i > 0; i-- {
		j := rng.IntN(i + 1)
		ordem[i], ordem[j] = ordem[j], ordem[i]
	}
	return ordem
}

// GerarMapa gera um andar deterministico com salas, corredores, bioma vivo, baus e Boss,
// validado por Flood-Fill para garantir 100% de alcancabilidade.
func GerarMapa(rng *rand.Rand, bioma Bioma, andar, largura, altura int) Mapa {
	total := largura * altura
	celulas := make([]TipoCelula, total)
	for i := range celulas {
		celulas[i] = CelulaParede
	}

	m := Mapa{
		Largura:      largura,
		Altura:       altura,
		Bioma:        bioma,
		Andar:        andar,
		celulas:      celulas,
		visibilidade: make([]EstadoVisibilidade, total),
	}

	salas := gerarSalas(&m, rng)
	for i := 1; i < len(salas); i++ {
		escavarCorredor(&m, salas[i-1].centro(), salas[i].centro(), rng.IntN(2) == 0)
	}

	spawn := salas[0].centro()
	m.SpawnX = spawn.X
	m.SpawnY = spawn.Y

	// Sala mais distante do spawn recebe o Boss e o ponto de Portal.
	idxBoss := len(salas) - 1
	maiorDistQuad := -1
	for i := 1; i < len(salas); i++ {
		c := salas[i].centro()
		dx := c.X - spawn.X
		dy := c.Y - spawn.Y
		d := dx*dx + dy*dy
		if d > maiorDistQuad {
			maiorDistQuad = d
			idxBoss = i
		}
	}
	m.BossPonto = salas[idxBoss].centro()
	m.PortalPonto = Ponto{X: m.BossPonto.X + 1, Y: m.BossPonto.Y}
	if !m.Caminhavel(m.PortalPonto.X, m.PortalPonto.Y) {
		m.PortalPonto = m.BossPonto
	}

	// Posicionar baus em salas intermediarias (3 a 5 baus).
	for i := 1; i < len(salas) && len(m.Baus) < 4; i++ {
		if i == idxBoss {
			continue
		}
		p := salas[i].centro()
		m.definirCelulaSegura(p.X, p.Y, CelulaBau)
		m.Baus = append(m.Baus, p)
	}
	if len(m.Baus) == 0 {
		// Fallback deterministico caso poucas salas tenham sido geradas.
		bau := Ponto{X: spawn.X + 2, Y: spawn.Y}
		m.definirCelulaSegura(bau.X, bau.Y, CelulaBau)
		m.Baus = append(m.Baus, bau)
	}

	// Decorar salas com perigos vivos (lava/miasma/gelo), cristais e obstaculos.
	decorarBioma(&m, salas, rng)

	// Garantir area limpa ao redor do spawn e do Boss.
	garantirAreaLivre(&m, m.SpawnX, m.SpawnY, 1)
	garantirAreaLivre(&m, m.BossPonto.X, m.BossPonto.Y, 1)
	m.definirCelulaSegura(m.PortalPonto.X, m.PortalPonto.Y, CelulaPortal)

	// Validacao obrigatoria por Flood-Fill: conectar qualquer ponto isolado.
	if !ValidarConectividade(&m) {
		garantirConectividade(&m)
	}

	return m
}

func gerarSalas(m *Mapa, rng *rand.Rand) []sala {
	salas := make([]sala, 0, 9)
	maxTentativas := 80
	alvoSalas := 8

	for tentativa := 0; tentativa < maxTentativas && len(salas) < alvoSalas; tentativa++ {
		w := 9 + rng.IntN(7) // 9..15 colunas
		h := 7 + rng.IntN(5) // 7..11 linhas
		if m.Largura <= w+2 || m.Altura <= h+2 {
			continue
		}
		x := 1 + rng.IntN(m.Largura-w-2)
		y := 1 + rng.IntN(m.Altura-h-2)
		candidata := sala{x: x, y: y, w: w, h: h}

		sobrepoe := false
		for _, existente := range salas {
			if candidata.intersecta(existente, 2) {
				sobrepoe = true
				break
			}
		}
		if sobrepoe {
			continue
		}

		escavarSala(m, candidata)
		salas = append(salas, candidata)
	}

	// Fallback garantido caso dimensoes sejam muito restritas.
	if len(salas) < 2 {
		s1 := sala{x: 2, y: 2, w: 9, h: 7}
		s2 := sala{x: m.Largura - 12, y: m.Altura - 10, w: 9, h: 7}
		if s2.x < 2 {
			s2.x = 2
		}
		if s2.y < 2 {
			s2.y = 2
		}
		escavarSala(m, s1)
		escavarSala(m, s2)
		salas = append(salas, s1, s2)
	}

	return salas
}

func escavarSala(m *Mapa, s sala) {
	for y := s.y; y < s.y+s.h; y++ {
		for x := s.x; x < s.x+s.w; x++ {
			m.definirCelulaSegura(x, y, CelulaChao)
		}
	}
}

func escavarCorredor(m *Mapa, a, b Ponto, horizontalPrimeiro bool) {
	if horizontalPrimeiro {
		escavarLinhaH(m, a.X, b.X, a.Y)
		escavarLinhaV(m, a.Y, b.Y, b.X)
	} else {
		escavarLinhaV(m, a.Y, b.Y, a.X)
		escavarLinhaH(m, a.X, b.X, b.Y)
	}
}

func escavarLinhaH(m *Mapa, x1, x2, y int) {
	if x1 > x2 {
		x1, x2 = x2, x1
	}
	for x := x1; x <= x2; x++ {
		m.definirCelulaSegura(x, y, CelulaChao)
	}
}

func escavarLinhaV(m *Mapa, y1, y2, x int) {
	if y1 > y2 {
		y1, y2 = y2, y1
	}
	for y := y1; y <= y2; y++ {
		m.definirCelulaSegura(x, y, CelulaChao)
	}
}

func decorarBioma(m *Mapa, salas []sala, rng *rand.Rand) {
	for _, s := range salas {
		// Pocas coesas (clusters 3x2..5x3) de perigo vivo (lava/miasma/gelo) com margem caminhavel nas bordas.
		if s.w >= 7 && s.h >= 5 {
			pw := 3 + rng.IntN(3)
			ph := 2 + rng.IntN(2)
			if pw > s.w-4 {
				pw = maxInt(2, s.w-4)
			}
			if ph > s.h-4 {
				ph = maxInt(2, s.h-4)
			}
			px0 := s.x + 2 + rng.IntN(maxInt(1, s.w-pw-3))
			py0 := s.y + 2 + rng.IntN(maxInt(1, s.h-ph-3))
			for dy := 0; dy < ph; dy++ {
				for dx := 0; dx < pw; dx++ {
					px, py := px0+dx, py0+dy
					if m.pontoReservado(px, py) {
						continue
					}
					m.definirCelulaSegura(px, py, CelulaPerigo)
				}
			}
		}

		// Cristais ou fungos coletaveis (shimmer ultrathink, caminhaveis).
		qtdCristais := 1 + rng.IntN(3)
		for i := 0; i < qtdCristais; i++ {
			cx := s.x + 1 + rng.IntN(maxInt(1, s.w-2))
			cy := s.y + 1 + rng.IntN(maxInt(1, s.h-2))
			if m.pontoReservado(cx, cy) {
				continue
			}
			if m.CelulaEm(cx, cy) == CelulaChao {
				m.definirCelulaSegura(cx, cy, CelulaCristal)
			}
		}

		// Pilares/obstaculos ocasionais preservando passagem livre.
		if s.w >= 10 && s.h >= 7 {
			ox := s.x + 2 + rng.IntN(s.w-4)
			oy := s.y + 2 + rng.IntN(s.h-4)
			if !m.pontoReservado(ox, oy) && m.CelulaEm(ox, oy) == CelulaChao {
				m.definirCelulaSegura(ox, oy, CelulaObstaculo)
			}
		}
	}
}

func (m *Mapa) pontoReservado(x, y int) bool {
	if absInt(x-m.SpawnX) <= 1 && absInt(y-m.SpawnY) <= 1 {
		return true
	}
	if absInt(x-m.BossPonto.X) <= 1 && absInt(y-m.BossPonto.Y) <= 1 {
		return true
	}
	for _, b := range m.Baus {
		if absInt(x-b.X) <= 1 && absInt(y-b.Y) <= 1 {
			return true
		}
	}
	return false
}

func garantirAreaLivre(m *Mapa, cx, cy, raio int) {
	for dy := -raio; dy <= raio; dy++ {
		for dx := -raio; dx <= raio; dx++ {
			x, y := cx+dx, cy+dy
			if m.CelulaEm(x, y) != CelulaBau && m.CelulaEm(x, y) != CelulaPortal {
				m.definirCelulaSegura(x, y, CelulaChao)
			}
		}
	}
}

func (m *Mapa) definirCelulaSegura(x, y int, tipo TipoCelula) {
	if x <= 0 || y <= 0 || x >= m.Largura-1 || y >= m.Altura-1 {
		return
	}
	m.celulas[y*m.Largura+x] = tipo
}

// ValidarConectividade executa Flood-Fill (BFS) a partir do spawn verificando
// 100% de alcancabilidade para todos os baus e para o ponto do Boss.
func ValidarConectividade(m *Mapa) bool {
	if !m.Caminhavel(m.SpawnX, m.SpawnY) {
		return false
	}

	visitado := make([]bool, m.Largura*m.Altura)
	fila := make([]Ponto, 0, 256)

	inicio := Ponto{X: m.SpawnX, Y: m.SpawnY}
	visitado[inicio.Y*m.Largura+inicio.X] = true
	fila = append(fila, inicio)

	dirs := [4]Ponto{{0, -1}, {0, 1}, {1, 0}, {-1, 0}}

	for len(fila) > 0 {
		atual := fila[0]
		fila = fila[1:]

		for _, d := range dirs {
			nx, ny := atual.X+d.X, atual.Y+d.Y
			if nx < 0 || ny < 0 || nx >= m.Largura || ny >= m.Altura {
				continue
			}
			idx := ny*m.Largura + nx
			if visitado[idx] || !m.Caminhavel(nx, ny) {
				continue
			}
			visitado[idx] = true
			fila = append(fila, Ponto{X: nx, Y: ny})
		}
	}

	if !visitado[m.BossPonto.Y*m.Largura+m.BossPonto.X] {
		return false
	}
	for _, b := range m.Baus {
		if !visitado[b.Y*m.Largura+b.X] {
			return false
		}
	}
	return true
}

func garantirConectividade(m *Mapa) {
	origem := Ponto{X: m.SpawnX, Y: m.SpawnY}
	escavarCorredor(m, origem, m.BossPonto, true)
	for _, b := range m.Baus {
		escavarCorredor(m, origem, b, false)
		m.definirCelulaSegura(b.X, b.Y, CelulaBau)
	}
	m.definirCelulaSegura(m.PortalPonto.X, m.PortalPonto.Y, CelulaPortal)
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
