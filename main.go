package main

import (
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

const (
	width        = 50
	height       = 20
	birdX        = 8
	pipeW        = 3
	gapSize      = 5
	gravity      = 62.5  // rows/s^2  (0.4 rows/tick^2 ÷ 0.08^2)
	flapForce    = -25.0 // rows/s (velocity, not acceleration)
	pipeSpeed    = 12.5  // cols/s
	pipeSpawn    = 18
	tickInterval = 33 * time.Millisecond // ~30 FPS
)

type tickMsg time.Time

type pipe struct {
	x      float64
	gapTop int
}

type model struct {
	birdY    float64
	velY     float64
	pipes    []pipe
	score    int
	dead     bool
	started  bool
	rng      *rand.Rand
	lastTick time.Time
}

func newModel() model {
	return model{
		birdY:    float64(height / 2),
		rng:      rand.New(rand.NewSource(time.Now().UnixNano())),
		lastTick: time.Now(),
	}
}

func tick() tea.Cmd {
	return tea.Tick(tickInterval, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m model) Init() tea.Cmd {
	return tick()
}

func (m *model) spawnPipe() {
	gapTop := 2 + m.rng.Intn(height-gapSize-4)
	m.pipes = append(m.pipes, pipe{x: float64(width - 1), gapTop: gapTop})
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case " ", "up", "w":
			if m.dead {
				nm := newModel()
				return nm, tick()
			}
			m.started = true
			m.velY = flapForce
		}

	case tickMsg:
		now := time.Time(msg)
		dt := now.Sub(m.lastTick).Seconds()
		m.lastTick = now

		if !m.started || m.dead {
			return m, tick()
		}

		m.velY += gravity * dt
		m.birdY += m.velY * dt

		// move pipes, collect passed ones
		alive := m.pipes[:0]
		for _, p := range m.pipes {
			p.x -= pipeSpeed * dt
			if p.x+float64(pipeW) > 0 {
				alive = append(alive, p)
			} else {
				m.score++
			}
		}
		m.pipes = alive

		// spawn new pipe
		if len(m.pipes) == 0 || m.pipes[len(m.pipes)-1].x < float64(width-pipeSpawn) {
			m.spawnPipe()
		}

		// ceiling / floor
		if m.birdY < 0 || int(m.birdY) >= height {
			m.dead = true
			return m, tick()
		}

		// pipe collision
		birdRow := int(m.birdY)
		for _, p := range m.pipes {
			px := int(p.x)
			if birdX >= px && birdX < px+pipeW {
				if birdRow < p.gapTop || birdRow >= p.gapTop+gapSize {
					m.dead = true
					return m, tick()
				}
			}
		}

		return m, tick()
	}

	return m, nil
}

func (m model) View() string {
	// build empty grid
	grid := make([][]byte, height)
	for y := range grid {
		grid[y] = []byte(strings.Repeat(" ", width))
	}

	// draw pipes
	for _, p := range m.pipes {
		px := int(p.x)
		for x := px; x < px+pipeW; x++ {
			if x < 0 || x >= width {
				continue
			}
			for y := 0; y < height; y++ {
				if y < p.gapTop || y >= p.gapTop+gapSize {
					grid[y][x] = '#'
				}
			}
		}
	}

	// draw bird
	birdRow := int(m.birdY)
	if birdRow >= 0 && birdRow < height && birdX < width {
		if m.dead {
			grid[birdRow][birdX] = 'X'
		} else {
			// simple wing based on velocity
			if m.velY < 0 {
				grid[birdRow][birdX] = '^'
			} else {
				grid[birdRow][birdX] = 'v'
			}
		}
	}

	var sb strings.Builder
	border := "+" + strings.Repeat("-", width) + "+"

	fmt.Fprintf(&sb, " Score: %d\n", m.score)
	sb.WriteString(border + "\n")
	for _, row := range grid {
		sb.WriteByte('|')
		sb.Write(row)
		sb.WriteString("|\n")
	}
	sb.WriteString(border + "\n")

	switch {
	case !m.started:
		sb.WriteString(" SPACE / UP / W  to flap  |  Q to quit\n")
		sb.WriteString(" Press SPACE to start!\n")
	case m.dead:
		fmt.Fprintf(&sb, " Game Over! Score: %d\n", m.score)
		sb.WriteString(" Press SPACE to restart  |  Q to quit\n")
	default:
		sb.WriteString(" SPACE / UP / W to flap  |  Q to quit\n")
	}

	return sb.String()
}

func main() {
	p := tea.NewProgram(newModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
