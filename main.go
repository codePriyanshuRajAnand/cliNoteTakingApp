package main

import (
	"fmt"
	"log"
	"os"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	vaultDir    string
	cursorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("14"))
	docStyle    = lipgloss.NewStyle().Margin(1, 2)
)

type item struct {
	title, desc string
}

func (i item) Title() string       { return i.title }
func (i item) Description() string { return i.desc }
func (i item) FilterValue() string { return i.title }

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
	list                list.Model
	showList            bool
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

	noteList := listFiles()
	finalList := list.New(noteList, list.NewDefaultDelegate(), 0, 0)
	finalList.Title = "All available Notes 📝"
	finalList.Styles.Title = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#f2dbdbff")).
		Background(lipgloss.Color("14")).
		Padding(0, 1)

	return model{
		newFileInput:        ti,
		newFileInputVisible: false,
		noteTextArea:        ta,
		list:                finalList,
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		h, v := docStyle.GetFrameSize()
		m.list.SetSize(msg.Width-h, msg.Height-v-5)
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit

		case "ctrl+l":
			m.showList = true
			noteList := listFiles()
			m.list.SetItems(noteList)
			return m, nil

		case "ctrl+n":
			m.newFileInputVisible = true
			return m, nil

		case "ctrl+d":
			if m.showList {
				item, ok := m.list.SelectedItem().(item)
				if ok {
					filepath := fmt.Sprintf("%s/%s", vaultDir, item.title)
					err := os.Remove(filepath)
					if err != nil {
						log.Fatalf("Unable to delete the file, %s", err.Error())
					}
					m.showList = false
				}
				return m, nil
			}
			return m, nil

		case "esc":
			if m.newFileInputVisible {
				m.newFileInputVisible = false
			}
			if m.showList {
				if m.list.FilterState() == list.Filtering {
					break
				}
				m.showList = false
			}
			if m.currenFile != nil {
				m.noteTextArea.SetValue("")
				m.currenFile = nil
			}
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
			if m.showList {
				item, ok := m.list.SelectedItem().(item)
				if ok {
					filepath := fmt.Sprintf("%s/%s", vaultDir, item.title)
					content, err := os.ReadFile(filepath)
					if err != nil {
						log.Fatalf("Unable to retrieve the note %s", item.title)
						return m, nil
					}
					m.noteTextArea.SetValue(string(content))
					f, err := os.OpenFile(filepath, os.O_RDWR, 0644)

					if err != nil {
						log.Fatalf("Unable to open note %s getting error \"%s\"", item.title, err.Error())
					}
					m.currenFile = f
					m.showList = false
				}
				return m, nil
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
	if m.showList {
		m.list, cmd = m.list.Update(msg)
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
	help := helpStyle.Render("Ctrl+N: new file . Ctrl+L: list . Esc: back . Ctrl+S: save . Ctrl+C: Quit . Ctrl+D: Delete")
	view := ""
	if m.newFileInputVisible {
		view = m.newFileInput.View()
	}

	if m.currenFile != nil {
		view = m.noteTextArea.View()
	}
	if m.showList {
		view = m.list.View()
	}
	return fmt.Sprintf("\n%s\n\n%s\n\n%s\n", wlcmMsg, view, help)
}

func listFiles() []list.Item {
	items := make([]list.Item, 0)
	entries, err := os.ReadDir(vaultDir)
	if err != nil {
		log.Fatal("Unable to read notes...")
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			info, err := entry.Info()
			if err != nil {
				continue
			}
			modTime := info.ModTime().Format("2006-12-30 13:11:09")
			items = append(items, item{
				title: info.Name(),
				desc:  fmt.Sprintf("Modified: %s", modTime),
			})
		}
	}
	return items
}

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}

}
