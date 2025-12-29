package main

import (
	"fmt"
	"log"
	"os"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	vaultDir    string
	cursorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("14"))
)

func init() {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		log.Fatal("Error getting home directory...", err.Error())
	}

	vaultDir = fmt.Sprintf("%s/.cliNoteTakingApp", homeDir)
}

type model struct {
	newFileInput        textinput.Model
	newFileInputVisible bool
	currenFile          *os.File
	noteTextArea        textarea.Model
	// noteTextAreaVisible bool
}

func initialModel() model {

	err := os.MkdirAll(vaultDir, 0750)
	if err != nil {
		log.Fatal("Unable to initialize storage...", err.Error())
	}

	ti := textinput.New()
	ti.Placeholder = "What would you like to call it?"
	ti.Focus()
	ti.CharLimit = 256
	ti.Width = 256
	ti.PromptStyle = cursorStyle
	ti.Cursor.Style = cursorStyle

	ta := textarea.New()
	ta.Placeholder = "Start typing..."
	ta.Focus()

	return model{
		newFileInput:        ti,
		newFileInputVisible: false,
		noteTextArea:        ta,
		// noteTextAreaVisible: false,
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit

		case "ctrl+n":
			m.newFileInputVisible = true
			return m, nil

		case "ctrl+s":
			if m.currenFile == nil {
				break
			}
			if err := m.currenFile.Truncate(0); err != nil {
				fmt.Println("unable to save file 🙁")
				return m, nil
			}
			if _, err := m.currenFile.Seek(0, 0); err != nil {
				fmt.Println("unable to save file 🙁")
				return m, nil
			}
			_, err := m.currenFile.WriteString(m.noteTextArea.Value())
			if err != nil {
				fmt.Println("unable to save file 🙁", err.Error())
				return m, nil
			}
			if err := m.currenFile.Close(); err != nil {
				fmt.Println("unable to close the file 🙁", err.Error())
				return m, nil
			}
			m.currenFile = nil
			m.noteTextArea.SetValue("")
			return m, nil
		case "enter":
			if m.currenFile != nil {
				break
			}
			filename := m.newFileInput.Value()
			if filename != "" {
				filepath := fmt.Sprintf("%s/%s.md", vaultDir, filename)
				if _, err := os.Stat(filepath); err == nil {
					return m, nil
				}
				f, err := os.Create(filepath)
				if err != nil {
					log.Fatalf("%v", err)
				}
				m.currenFile = f
				m.newFileInputVisible = false
				m.newFileInput.SetValue("")

			}
			return m, nil
		}
	}
	if m.newFileInputVisible {
		m.newFileInput, cmd = m.newFileInput.Update(msg)
	}
	if m.currenFile != nil {
		m.noteTextArea, cmd = m.noteTextArea.Update(msg)
	}
	return m, cmd
}

func (m model) View() string {
	var style = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#050505ff")).
		Background(lipgloss.Color("14")).
		PaddingLeft(4).
		PaddingRight(4)

	var helpStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("0"))

	wlcmMsg := style.Render("Welcome to CLI Note Taking App 📝")
	help := helpStyle.Render("Ctrl+N: new file . Ctrl+L: list . Esc: back/save . Ctrl+S: save . Ctrl+C: Quit")
	view := ""
	if m.newFileInputVisible {
		view = m.newFileInput.View()
	}

	if m.currenFile != nil {
		view = m.noteTextArea.View()
	}
	return fmt.Sprintf("\n%s\n\n%s\n\n%s\n", wlcmMsg, view, help)
}

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}

}
