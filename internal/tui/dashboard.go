package tui

import (
	"biblioteca/internal/events"
	"fmt"
	"sort"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type tickMsg time.Time

func tickCmd() tea.Cmd {
	return tea.Tick(time.Millisecond*100, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

type Model struct {
	events      <-chan events.Event
	metricsChan <-chan events.MetricsSnapshot
	
	goroutines map[int]*goroutineState
	logs       []events.Event
	metrics    events.MetricsSnapshot
	
	quitting bool
	finished bool
}

type goroutineState struct {
	ID        int
	IsWriter  bool
	State     string
	Message   string
	UpdatedAt time.Time
}

func NewModel(eventsChan <-chan events.Event, metricsChan <-chan events.MetricsSnapshot) Model {
	return Model{
		events:      eventsChan,
		metricsChan: metricsChan,
		goroutines:  make(map[int]*goroutineState),
		logs:        make([]events.Event, 0, 10),
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		tickCmd(),
		m.listenEvents(),
		m.listenMetrics(),
	)
}

type eventsClosedMsg struct{}

func (m Model) listenEvents() tea.Cmd {
	return func() tea.Msg {
		if ev, ok := <-m.events; ok {
			return ev
		}
		return eventsClosedMsg{}
	}
}

func (m Model) listenMetrics() tea.Cmd {
	return func() tea.Msg {
		if metric, ok := <-m.metricsChan; ok {
			return metric
		}
		// If closed, return nothing (it will just be ignored by bubbletea and not loop)
		return nil
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "q" || msg.String() == "ctrl+c" {
			m.quitting = true
			return m, tea.Quit
		}
	
	case tickMsg:
		return m, tickCmd()
		
	case events.Event:
		m.updateGoroutine(msg)
		if msg.Type != events.EventTypeWait && msg.Type != events.EventTypeStart && msg.Type != events.EventTypeFinish {
			m.logs = append([]events.Event{msg}, m.logs...)
			if len(m.logs) > 5 {
				m.logs = m.logs[:5]
			}
		}
		return m, m.listenEvents()
		
	case events.MetricsSnapshot:
		m.metrics = msg
		return m, m.listenMetrics()
		
	case eventsClosedMsg:
		m.finished = true
		return m, nil
	}
	
	return m, nil
}

func (m *Model) updateGoroutine(ev events.Event) {
	if _, exists := m.goroutines[ev.GoroutineID]; !exists {
		m.goroutines[ev.GoroutineID] = &goroutineState{
			ID:       ev.GoroutineID,
			IsWriter: ev.IsWriter,
		}
	}
	
	g := m.goroutines[ev.GoroutineID]
	g.Message = ev.Message
	g.UpdatedAt = ev.Timestamp
	
	switch ev.Type {
	case events.EventTypeStart:
		g.State = "Iniciando"
	case events.EventTypeWait:
		g.State = "Esperando"
	case events.EventTypeRead:
		g.State = "Lendo"
	case events.EventTypeWrite:
		g.State = "Escrevendo"
	case events.EventTypeFinish:
		g.State = "Finalizado"
	}
}

func (m Model) View() string {
	if m.quitting {
		return "Saindo do dashboard...\n"
	}
	
	doc := strings.Builder{}
	
	// Header
	doc.WriteString(styleHeader.Render("📚 BIBLIOTECA CONCORRENTE - Dashboard em Tempo Real"))
	doc.WriteString("\n\n")
	
	// Metrics Panel
	metricsView := m.renderMetrics()
	doc.WriteString(stylePanel.Render(metricsView))
	doc.WriteString("\n")
	
	// Goroutines Panel
	goroutinesView := m.renderGoroutines()
	doc.WriteString(stylePanel.Render(goroutinesView))
	doc.WriteString("\n")
	
	// Sync Panel
	syncView := m.renderSync()
	doc.WriteString(stylePanel.Render(syncView))
	doc.WriteString("\n")
	
	// Logs Panel
	logsView := m.renderLogs()
	doc.WriteString(stylePanel.Render(logsView))
	doc.WriteString("\n")
	
	if m.finished {
		doc.WriteString("\n✅ Simulação Finalizada! Pressione [q] para sair")
	} else {
		doc.WriteString("\n[q] Sair")
	}
	
	return doc.String()
}

func (m Model) renderMetrics() string {
	timeStr := fmt.Sprintf("%02d:%02d.%03d", 
		int(m.metrics.ElapsedTime.Minutes()),
		int(m.metrics.ElapsedTime.Seconds())%60,
		m.metrics.ElapsedTime.Milliseconds()%1000)
		
	col1 := lipgloss.JoinVertical(lipgloss.Left,
		renderMetric("⏱ Tempo", timeStr),
		renderMetric("🧵 Goroutines", fmt.Sprintf("%d", m.metrics.NumGoroutines)),
	)
	
	col2 := lipgloss.JoinVertical(lipgloss.Left,
		renderMetric("📊 Operações", fmt.Sprintf("%d (%.1f ops/s)", m.metrics.TotalOps, m.metrics.OpsPerSecond)),
		renderMetric("💾 Memória", fmt.Sprintf("%.1f MB", m.metrics.MemoryUsageMB)),
	)
	
	col3 := lipgloss.JoinVertical(lipgloss.Left,
		renderMetric("📖 Leituras", fmt.Sprintf("%d", m.metrics.ReadOps)),
		renderMetric("✏️ Escritas", fmt.Sprintf("%d", m.metrics.WriteOps)),
	)
	
	return lipgloss.JoinHorizontal(lipgloss.Top, 
		lipgloss.NewStyle().Width(30).Render(col1),
		lipgloss.NewStyle().Width(40).Render(col2),
		lipgloss.NewStyle().Width(30).Render(col3),
	)
}

func (m Model) renderGoroutines() string {
	var sb strings.Builder
	sb.WriteString(styleHeader.Render("ESTADO DAS GOROUTINES"))
	sb.WriteString("\n")
	
	var ids []int
	for id := range m.goroutines {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	
	for i, id := range ids {
		if i >= 10 { // Limit to 10 for display
			sb.WriteString(styleMetricName.Render(fmt.Sprintf("... mais %d goroutines\n", len(ids)-10)))
			break
		}
		
		g := m.goroutines[id]
		name := "Leitor"
		style := styleThreadReader
		if g.IsWriter {
			name = "Biblio"
			style = styleThreadWriter
		}
		
		if g.State == "Esperando" {
			style = styleThreadWait
		}
		
		stateBar := renderProgressBar(0.5, 10) // Mock progress bar for visualization
		switch g.State {
		case "Esperando":
			stateBar = styleProgressBarEmpty.Render("░░░░░░░░░░")
		case "Finalizado":
			stateBar = styleProgressBarFull.Render("██████████")
		}
		
		line := fmt.Sprintf(" %-7s %2d  %s  %-10s %s", 
			name, id, stateBar, style.Render(g.State), g.Message)
		sb.WriteString(line)
		sb.WriteString("\n")
	}
	
	if len(ids) == 0 {
		sb.WriteString("Aguardando goroutines...\n")
	}
	
	return sb.String()
}

func (m Model) renderSync() string {
	var sb strings.Builder
	sb.WriteString(styleHeader.Render("SINCRONIZAÇÃO"))
	sb.WriteString("\n")
	
	col1 := lipgloss.JoinVertical(lipgloss.Left,
		renderMetric("🔒 Contenções", fmt.Sprintf("%d", m.metrics.Contentions)),
		renderMetric("💀 Deadlocks", func() string {
			if m.metrics.DeadlockDetected {
				return styleThreadWriter.Render("Detectado!")
			}
			return "Não"
		}()),
	)
	
	col2 := lipgloss.JoinVertical(lipgloss.Left,
		renderMetric("⏳ Leitores Esperando", fmt.Sprintf("%d", m.metrics.ActiveReaders)), // actually ActiveReaders means readers holding lock or waiting, using as simple metric
		renderMetric("⏳ Escritores Esperando", fmt.Sprintf("%d", m.metrics.ActiveWriters)),
	)
	
	sb.WriteString(lipgloss.JoinHorizontal(lipgloss.Top,
		lipgloss.NewStyle().Width(30).Render(col1),
		lipgloss.NewStyle().Width(40).Render(col2),
	))
	
	return sb.String()
}

func (m Model) renderLogs() string {
	var sb strings.Builder
	sb.WriteString(styleHeader.Render("ÚLTIMOS EVENTOS"))
	sb.WriteString("\n")
	
	for _, log := range m.logs {
		timeStr := log.Timestamp.Format("15:04:05.000")
		name := "Leitor"
		if log.IsWriter {
			name = "Biblio"
		}
		
		line := fmt.Sprintf("[%s] %s %d %s", 
			styleLogTime.Render(timeStr),
			name, log.GoroutineID,
			styleLogMsg.Render(log.Message))
			
		if log.Duration > 0 {
			line += fmt.Sprintf(" %s", styleMetricName.Render(fmt.Sprintf("(%v)", log.Duration)))
		}
		
		sb.WriteString(line)
		sb.WriteString("\n")
	}
	
	if len(m.logs) == 0 {
		sb.WriteString("Aguardando eventos...\n")
	}
	
	return sb.String()
}
