package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	docStyle          = lipgloss.NewStyle().Margin(1, 2)
	filterInputStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	styleUpdateBanner = lipgloss.NewStyle().Foreground(lipgloss.Color("178")).Bold(true)
	styleHintBanner   = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true)
)

type Item struct {
	title, desc string
	Value       any
}

func (i Item) Title() string       { return i.title }
func (i Item) Description() string { return i.desc }
func (i Item) FilterValue() string { return i.title + " " + i.desc }

func NewItem(title, desc string, value any) Item {
	return Item{title: title, desc: desc, Value: value}
}

type latestVersionMsg string

type pickModel struct {
	list           list.Model
	allItems       []list.Item
	filter         string
	choice         *Item
	currentVersion string
	latestVersion  string
	checkVersion   func(string) string
	hint           string
}

func (m pickModel) Init() tea.Cmd {
	if m.checkVersion != nil {
		return m.versionCheckCmd
	}
	return nil
}

func (m pickModel) versionCheckCmd() tea.Msg {
	return latestVersionMsg(m.checkVersion(m.currentVersion))
}

func (m pickModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case latestVersionMsg:
		m.latestVersion = string(msg)
		return m, nil
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyRunes:
			m.filter += string(msg.Runes)
			m.list.SetItems(filterItems(m.allItems, m.filter))
			m.list.ResetSelected()
			return m, nil
		case tea.KeySpace:
			m.filter += " "
			m.list.SetItems(filterItems(m.allItems, m.filter))
			m.list.ResetSelected()
			return m, nil
		case tea.KeyBackspace:
			if r := []rune(m.filter); len(r) > 0 {
				m.filter = string(r[:len(r)-1])
				m.list.SetItems(filterItems(m.allItems, m.filter))
				m.list.ResetSelected()
			}
			return m, nil
		case tea.KeyEnter:
			if i, ok := m.list.SelectedItem().(Item); ok {
				m.choice = &i
				return m, tea.Quit
			}
		case tea.KeyEsc:
			if m.filter != "" {
				m.filter = ""
				m.list.SetItems(m.allItems)
				m.list.ResetSelected()
				return m, nil
			}
			return m, tea.Quit
		case tea.KeyCtrlC:
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		h, v := docStyle.GetFrameSize()
		extra := 0
		if m.checkVersion != nil {
			extra++
		}
		if m.hint != "" {
			extra++
		}
		m.list.SetSize(msg.Width-h, msg.Height-v-2-extra)
	}
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m pickModel) View() string {
	var search string
	if m.filter == "" {
		search = filterInputStyle.Render("start typing to filter...")
	} else {
		search = m.filter
	}
	body := docStyle.Render(search + "\n\n" + m.list.View())
	if m.latestVersion != "" {
		body += "\n" + styleUpdateBanner.Render(fmt.Sprintf(
			"  Update available: %s → %s  Run: brew upgrade awssso",
			m.currentVersion, m.latestVersion,
		))
	}
	if m.hint != "" {
		body += "\n" + styleHintBanner.Render("  "+m.hint)
	}
	return body
}

func filterItems(all []list.Item, filter string) []list.Item {
	if filter == "" {
		return all
	}
	lower := strings.ToLower(filter)
	var out []list.Item
	for _, item := range all {
		it := item.(Item)
		if strings.Contains(strings.ToLower(it.title), lower) ||
			strings.Contains(strings.ToLower(it.desc), lower) {
			out = append(out, item)
		}
	}
	return out
}

// Pick shows an interactive list and returns the selected item, or nil if cancelled.
// Pass a non-empty currentVersion and a non-nil checkFn to display an update banner.
// Pass a non-empty hint to display an additional hint banner below the update banner.
func Pick(title string, items []Item, currentVersion string, checkFn func(string) string, hint string) (*Item, error) {
	// openTTY must come before list.New: the list eagerly calls Style.String()
	// on its pagination dots, which fires getColorProfile.Once. If os.Stdout is
	// a pipe (shell wrapper), that bakes in an Ascii profile with no colors.
	tty, err := openTTY()
	if err != nil {
		return nil, err
	}
	defer tty.Close()

	listItems := make([]list.Item, len(items))
	for i, it := range items {
		listItems[i] = it
	}
	l := list.New(listItems, list.NewDefaultDelegate(), 0, 0)
	l.SetShowTitle(false)
	l.SetShowStatusBar(false)
	l.SetShowHelp(false)
	l.SetFilteringEnabled(false)

	m := pickModel{list: l, allItems: listItems, currentVersion: currentVersion, checkVersion: checkFn, hint: hint}
	p := tea.NewProgram(m, tea.WithAltScreen(), tea.WithInput(tty), tea.WithOutput(tty))
	result, err := p.Run()
	if err != nil {
		return nil, err
	}
	final := result.(pickModel)
	return final.choice, nil
}

// Confirm asks a simple yes/no question in the terminal.
func Confirm(prompt string) bool {
	var answer string
	fmt.Printf("%s [y/N]: ", prompt)
	fmt.Scanln(&answer)
	return answer == "y" || answer == "Y" || answer == "yes"
}
