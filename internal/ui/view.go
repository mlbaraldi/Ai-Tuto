package ui

import (
	"fmt"
	"image/color"
	"strings"

	"tuto/internal/types"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// Style palette — a calm, terminal-native look.
var (
	accent   = lipgloss.Color("63") // soft violet
	accentBg = lipgloss.Color("62")
	subtle   = lipgloss.Color("240")
	danger   = lipgloss.Color("196")
	good     = lipgloss.Color("42")
	warn     = lipgloss.Color("214")

	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("230")).
			Background(accentBg).
			Padding(0, 1)

	headerStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(accent).
			Padding(0, 1)

	statusStyle = lipgloss.NewStyle().Foreground(subtle)

	listItemStyle = lipgloss.NewStyle().Padding(0, 1)

	selectedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("230")).
			Background(accentBg).
			Padding(0, 1)

	detailStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(accent).
			Padding(0, 1).
			MaxWidth(120)

	footerStyle = lipgloss.NewStyle().Foreground(subtle)

	errStyle = lipgloss.NewStyle().Foreground(danger).Bold(true)

	timeStyle = lipgloss.NewStyle().Foreground(subtle).Italic(true)
)

// categoryColor maps a tip category to its accent color.
func categoryColor(c types.TipCategory) color.Color {
	switch c {
	case types.CategorySecurity:
		return danger
	case types.CategoryPerformance:
		return warn
	case types.CategoryBug:
		return lipgloss.Color("208")
	case types.CategoryArchitecture:
		return lipgloss.Color("39")
	case types.CategoryBestPractices:
		return good
	default:
		return good
	}
}

// View implements tea.Model.
func (m *Model) View() tea.View {
	if m.helpVisible {
		return tea.NewView(m.renderHelp())
	}
	body := strings.Builder{}
	body.WriteString(m.renderHeader())
	body.WriteString("\n")
	body.WriteString(m.renderList())
	body.WriteString("\n")
	body.WriteString(m.renderDetail())
	body.WriteString("\n")
	body.WriteString(m.renderFooter())
	return tea.NewView(lipgloss.NewStyle().Width(m.width).Render(body.String()))
}

func (m *Model) renderHeader() string {
	status := statusStyle.Render(m.status.String())
	if m.err != nil {
		status = errStyle.Render("⚠ " + m.err.Error())
	}
	title := titleStyle.Render(" Tuto ")
	model := statusStyle.Render(m.cfg.Model)
	return headerStyle.Render(fmt.Sprintf("%s  %s  %s", title, model, status))
}

func (m *Model) renderList() string {
	if len(m.tips) == 0 {
		placeholder := lipgloss.NewStyle().
			Foreground(subtle).
			Italic(true).
			Render("Nenhuma dica ainda. Edite um arquivo no repositório ou pressione r para pedir uma dica.")
		return placeholder
	}

	var b strings.Builder
	start := m.listStart()
	for i := start; i < len(m.tips) && i < start+m.maxVisible(); i++ {
		tip := m.tips[i]
		selected := i == m.cursor
		line := m.renderListLine(tip, selected)
		if selected {
			line = selectedStyle.Render(line)
		} else {
			line = listItemStyle.Render(line)
		}
		b.WriteString(line)
		if i < len(m.tips)-1 && i < start+m.maxVisible()-1 {
			b.WriteString("\n")
		}
	}
	return b.String()
}

// listStart returns the first visible index so the cursor stays on screen.
func (m *Model) listStart() int {
	visible := m.maxVisible()
	if visible <= 0 {
		return 0
	}
	if m.cursor < visible {
		return 0
	}
	return m.cursor - visible + 1
}

// maxVisible is how many list rows fit given the window height. A small
// heuristic since the detail pane also consumes space.
func (m *Model) maxVisible() int {
	if m.height <= 6 {
		return 1
	}
	n := m.height - 6
	if n > 8 {
		n = 8
	}
	return n
}

func (m *Model) renderListLine(tip types.Tip, selected bool) string {
	marker := " "
	if selected {
		marker = "▸"
	}
	color := categoryColor(tip.Category)
	cat := lipgloss.NewStyle().Foreground(color).Bold(true).Render(tip.Category.Label())
	file := lipgloss.NewStyle().Foreground(subtle).Render(tip.File)
	summary := tip.Summary
	if len(summary) > 70 {
		summary = summary[:67] + "…"
	}
	ts := timeStyle.Render(tip.CreatedAt.Format("15:04"))
	return fmt.Sprintf("%s %s %s  %s  %s", marker, cat, summary, file, ts)
}

func (m *Model) renderDetail() string {
	if len(m.tips) == 0 || m.cursor < 0 || m.cursor >= len(m.tips) {
		return ""
	}
	tip := m.tips[m.cursor]
	color := categoryColor(tip.Category)
	head := lipgloss.NewStyle().
		Bold(true).
		Foreground(color).
		Render("● " + tip.Category.Label() + " — " + tip.Summary)
	meta := timeStyle.Render(fmt.Sprintf("%s · %s · %s", tip.File, tip.Lang, tip.CreatedAt.Format("02/01 15:04")))
	return detailStyle.Render(head + "\n" + meta + "\n\n" + tip.Detail)
}

func (m *Model) renderFooter() string {
	paused := ""
	if m.paused {
		paused = " ⏸"
	}
	return footerStyle.Render("r dica · j/k navegar · d reanalisar · p pausar · c limpar · ? ajuda · q sair" + paused)
}

func (m *Model) renderHelp() string {
	help := detailStyle.Render(strings.Join([]string{
		titleStyle.Render(" Tuto — atalhos "),
		"",
		"  r       pedir dica sobre o último arquivo modificado",
		"  j / k   navegar entre dicas",
		"  d       reanalisar a dica selecionada",
		"  p       pausar/retomar observação automática",
		"  c       limpar a lista de dicas",
		"  ?       alternar esta ajuda",
		"  q       sair",
	}, "\n"))
	return help
}
