package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const (
	VIDEO_WIDTH  = 1920
	VIDEO_HEIGHT = 1080
)

var (
	focusedStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))
	selectedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("10"))
)

type Entry struct {
	Type  string // "заголовок", "подзаголовок", "основной"
	Text  string
	Start float64
	End   float64
}

type inputState int

const (
	stateChoosingType inputState = iota
	stateEnteringText
	stateEnteringStart
	stateEnteringDuration
)

type model struct {
	state         inputState
	typeOptions   []string
	typeIndex     int
	textInput     textinput.Model
	startInput    textinput.Model
	durationInput textinput.Model
	entries       []Entry
}

func initialModel() model {
	ti := textinput.New()
	ti.Placeholder = "Введите текст"
	ti.CharLimit = 500

	startIn := textinput.New()
	startIn.Placeholder = "0.0"

	durationIn := textinput.New()
	durationIn.Placeholder = "3.0"

	return model{
		state:         stateChoosingType,
		typeOptions:   []string{"заголовок", "подзаголовок", "основной"},
		typeIndex:     0,
		textInput:     ti,
		startInput:    startIn,
		durationInput: durationIn,
	}
}

func (m model) Init() tea.Cmd {
	if m.state == stateChoosingType {
		return nil
	}
	return textinput.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch m.state {
		case stateChoosingType:
			switch msg.String() {
			case "ctrl+q", "esc":
				return m, tea.Quit
			case "up", "k":
				if m.typeIndex > 0 {
					m.typeIndex--
				}
			case "down", "j":
				if m.typeIndex < len(m.typeOptions)-1 {
					m.typeIndex++
				}
			case "enter":
				m.state = stateEnteringText
				m.textInput.Focus()
				return m, textinput.Blink
			}

		case stateEnteringText:
			switch msg.String() {
			case "ctrl+q", "esc":
				return m, tea.Quit
			case "enter":
				if strings.TrimSpace(m.textInput.Value()) == "" {
					return m, nil
				}
				m.state = stateEnteringStart
				m.startInput.Focus()
				return m, textinput.Blink
			default:
				var cmd tea.Cmd
				m.textInput, cmd = m.textInput.Update(msg)
				return m, cmd
			}

		case stateEnteringStart:
			switch msg.String() {
			case "ctrl+q", "esc":
				return m, tea.Quit
			case "enter":
				if _, err := strconv.ParseFloat(m.startInput.Value(), 64); err != nil {
					return m, nil
				}
				m.state = stateEnteringDuration
				m.durationInput.Focus()
				return m, textinput.Blink
			default:
				var cmd tea.Cmd
				m.startInput, cmd = m.startInput.Update(msg)
				return m, cmd
			}

		case stateEnteringDuration:
			switch msg.String() {
			case "ctrl+q", "esc":
				return m, tea.Quit
			case "enter":
				duration, err := strconv.ParseFloat(m.durationInput.Value(), 64)
				if err != nil || duration <= 0 {
					return m, nil
				}
				start, _ := strconv.ParseFloat(m.startInput.Value(), 64)
				entry := Entry{
					Type:  m.typeOptions[m.typeIndex],
					Text:  strings.TrimSpace(m.textInput.Value()),
					Start: start,
					End:   start + duration,
				}
				m.entries = append(m.entries, entry)

				// Сброс
				m.state = stateChoosingType
				m.typeIndex = 0
				m.textInput.SetValue("")
				m.startInput.SetValue("")
				m.durationInput.SetValue("")
			default:
				var cmd tea.Cmd
				m.durationInput, cmd = m.durationInput.Update(msg)
				return m, cmd
			}
		}
	}

	switch m.state {
	case stateEnteringText:
		var cmd tea.Cmd
		m.textInput, cmd = m.textInput.Update(msg)
		return m, cmd
	case stateEnteringStart:
		var cmd tea.Cmd
		m.startInput, cmd = m.startInput.Update(msg)
		return m, cmd
	case stateEnteringDuration:
		var cmd tea.Cmd
		m.durationInput, cmd = m.durationInput.Update(msg)
		return m, cmd
	default:
		return m, nil
	}
}

func (m model) View() string {
	var b strings.Builder
	b.WriteString("🎬 ASS-генератор (стиль из примера)\n\n")

	switch m.state {
	case stateChoosingType:
		b.WriteString("Выберите тип текста:\n\n")
		for i, opt := range m.typeOptions {
			if i == m.typeIndex {
				b.WriteString(selectedStyle.Render("● "+opt) + "\n")
			} else {
				b.WriteString("○ " + opt + "\n")
			}
		}
		b.WriteString("\n" + lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Render("↑/↓ — выбор • Enter — далее"))

	case stateEnteringText:
		b.WriteString("Тип: " + m.typeOptions[m.typeIndex] + "\n\n")
		b.WriteString("Текст:\n" + m.textInput.View())

	case stateEnteringStart:
		b.WriteString("Тип: " + m.typeOptions[m.typeIndex] + "\n")
		b.WriteString("Текст: " + m.textInput.Value() + "\n\n")
		b.WriteString("Время начала (сек):\n" + m.startInput.View())

	case stateEnteringDuration:
		b.WriteString("Тип: " + m.typeOptions[m.typeIndex] + "\n")
		b.WriteString("Текст: " + m.textInput.Value() + "\n")
		b.WriteString("Начало: " + m.startInput.Value() + " сек\n\n")
		b.WriteString("Длительность (сек):\n" + m.durationInput.View())
	}

	b.WriteString("\n\nДобавлено записей: " + strconv.Itoa(len(m.entries)))
	b.WriteString("\n" + lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Render("Ctrl+Q — выйти"))

	return b.String()
}

// --- Генерация точного ASS как в примере ---

func secondsToASSTime(seconds float64) string {
	h := int(seconds / 3600)
	m := int((seconds - float64(h*3600)) / 60)
	s := seconds - float64(h*3600) - float64(m*60)
	return fmt.Sprintf("%d:%02d:%05.2f", h, m, s)
}

func generateASS(entries []Entry, outputPath string) error {
	file, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	defer writer.Flush()

	// ===== Script Info =====
	writer.WriteString("[Script Info]\n")
	writer.WriteString("Title: Beautiful ASS Text\n")
	writer.WriteString("ScriptType: v4.00+\n")
	writer.WriteString("PlayResX: 1920\n")
	writer.WriteString("PlayResY: 1080\n")
	writer.WriteString("ScaledBorderAndShadow: yes\n")
	writer.WriteString("WrapStyle: 0\n")
	writer.WriteString("Collisions: Normal\n")
	writer.WriteString("Timer: 100.0000\n\n")

	// ===== Styles (читаем из внешнего файла styles.txt) =====
	styleFilePath := "styles.txt"
	styleContent, err := os.ReadFile(styleFilePath)
	if err != nil {
		return fmt.Errorf("ошибка чтения файла стилей (%s): %v", styleFilePath, err)
	}

	writer.Write(styleContent)
	if !strings.HasSuffix(string(styleContent), "\n") {
		writer.WriteString("\n")
	}

	// ===== Events =====
	writer.WriteString("[Events]\n")
	writer.WriteString("Format: Layer, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text\n")

	// ===== Группировка по времени =====
	type timeKey struct{ start, end float64 }
	groups := make(map[timeKey][]Entry)
	for _, e := range entries {
		key := timeKey{e.Start, e.End}
		groups[key] = append(groups[key], e)
	}

	var keys []timeKey
	for k := range groups {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		return keys[i].start < keys[j].start
	})

	// ===== Приоритет сортировки =====
	priority := map[string]int{
		"заголовок":    0,
		"подзаголовок": 1,
		"основной":     2,
	}

	// ===== Генерация диалогов =====
	for _, key := range keys {
		group := groups[key]
		sort.Slice(group, func(i, j int) bool {
			return priority[group[i].Type] < priority[group[j].Type]
		})

		for _, entry := range group {
			startStr := secondsToASSTime(entry.Start)
			endStr := secondsToASSTime(entry.End)
			text := strings.ReplaceAll(entry.Text, "\n", "\\N")
			writer.WriteString(fmt.Sprintf("Dialogue: 0,%s,%s,%s,,0,0,0,,%s\n",
				startStr, endStr, entry.Type, text))
		}
	}

	absPath, _ := filepath.Abs(outputPath)
	fmt.Printf("\n✅ Файл сохранён: %s\n", absPath)
	return nil
}

func main() {
	p := tea.NewProgram(initialModel())
	m, err := p.Run()
	if err != nil {
		fmt.Printf("Ошибка: %v\n", err)
		os.Exit(1)
	}

	finalModel := m.(model)
	if len(finalModel.entries) == 0 {
		fmt.Println("Нет данных.")
		return
	}

	fmt.Print("Имя файла (по умолчанию: output.ass): ")
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	name := strings.TrimSpace(scanner.Text())
	if name == "" {
		name = "output.ass"
	}
	if !strings.HasSuffix(name, ".ass") {
		name += ".ass"
	}

	err = generateASS(finalModel.entries, name)
	if err != nil {
		fmt.Printf("Ошибка генерации: %v\n", err)
	}
}
