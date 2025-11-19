package bubbletea_model

import (
	"fmt"
	"strings"
	"path/filepath"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/bubbles/textinput"
)

func Initial_model() model {
	ti             := textinput.New()
	entry_wrappers := make([]DirEntryWrapper, 0)

	m  := model{
		step          : GetSrcStep,
		ti            : ti,
		show_ti       : true,
		entry_wrappers: entry_wrappers,
	}

	update_textinput(&m)
	return m
}

func update_textinput(m *model) {
	m.ti.CharLimit = 1000 
	m.ti.Width = 1000 
	m.ti.Focus()
	m.ti.Reset()

	switch m.step {
	case GetSrcStep:
		m.ti.Placeholder = "Enter the source path"
		m.ti.Validate = func (s string) error {
			if is_path_exists(s) {
				return nil
			}
			return fmt.Errorf("Src: '%s' is not exists...", s)
		}
	case GetDstStep:
		m.ti.Placeholder = "Enter the destination path"
		m.ti.Validate = func (s string) error {
			src_abs_path, err := filepath.Abs(m.src)
			if err != nil {
				return err
			}
			dst_abs_path, err := filepath.Abs(s)
			if err != nil {
				return err
			}

			if strings.Compare(strings.TrimPrefix(dst_abs_path, src_abs_path), dst_abs_path) != 0 {
				return fmt.Errorf("Dst: '%s' cannot be in the same or sub directory of Src: '%s'", s, m.src)
			}

			if is_path_exists(s) {
				return nil
			}

			return fmt.Errorf("Dst: '%s' is not exists...", s)
		}
	case GetOutputDirStep:
		m.ti.Placeholder = "Enter the output directory name"
		m.ti.Validate = func (s string) error {
			if is_output_dir_valid(s) {
				return nil
			}
			return fmt.Errorf("Output Dir: '%s' name is invalid...", s)
		}
	}
}

func check_textinput_err(m *model) error {
	m.err = nil
	if m.ti.Err != nil {
		m.err = m.ti.Err 
	}
	return m.err
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var ti_cmd tea.Cmd
	m.ti, ti_cmd = m.ti.Update(msg)

	switch msg := msg.(type) {
	case error:
		return m, tea.Quit
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		}
	}

	switch m.state {
	case InitialState:
		switch msg := msg.(type) {
		case tea.KeyMsg:
			switch msg.String() {
			case "enter":
				switch m.step {
				case GetSrcStep:
					m.src = m.ti.Value()
					m.step = GetDstStep
					if err := check_textinput_err(&m); err != nil {
						return m, tea.Quit
					}
				case GetDstStep:
					m.dst = m.ti.Value()
					m.step = GetOutputDirStep
					if err := check_textinput_err(&m); err != nil {
						return m, tea.Quit
					}
				case GetOutputDirStep:
					m.dir = m.ti.Value()
					m.state = ProcessState
					m.step  = CreateDirsStep
					m.ti.Blur()
					m.show_ti = false
					if err := check_textinput_err(&m); err != nil {
						return m, tea.Quit
					}
				}
				update_textinput(&m)
			}
		}
	case ProcessState:
		switch m.step {
		case CreateDirsStep:
			if err := list_files_and_dirs(m.src, &m.entry_wrappers); err != nil {
				m.err = err
				return m, tea.Quit
			}
			if err := create_dirs(m.dst, m.dir); err != nil {
				m.err = err
				return m, tea.Quit
			}
			m.step = CopyFilesStep
		case CopyFilesStep:
			if m.entry_index >= len(m.entry_wrappers) {
				m.step = FinalStep
				return m, tea.Quit
			}
			err := copy_file_or_directory(&m.entry_index, &m.entry_wrappers, m.src, m.dst, m.dir)
			if err != nil {
				m.entry_wrappers[m.entry_index-1].errs = append(m.entry_wrappers[m.entry_index-1].errs, err) 
				return m, tea.Quit
			}
		}
	}

	return m, ti_cmd 
}

func (m model) View() string {
	s := ""
	s += fmt.Sprintf("%s", title_style.Render("File Catgorizer"))

	if strings.Compare(m.src, "") != 0 {
		s += fmt.Sprintf("\n\n%s: '%s'", key_style.Render("Src"), value_style.Render(m.src))
	}
	if strings.Compare(m.dst, "") != 0 {
		s += fmt.Sprintf("\n%s: '%s'", key_style.Render("Dst"), value_style.Render(m.dst))
	}
	if strings.Compare(m.dir, "") != 0 {
		s += fmt.Sprintf("\n%s: '%s'", key_style.Render("Dir"), value_style.Render(m.dir))
	}

	if m.show_ti && m.err == nil {
		return fmt.Sprintf("%s\n\n%s\n\n(press ctrl+c to quit)\n", s, m.ti.View())
	}

	if m.state == ProcessState {
		switch m.step {
		case CopyFilesStep:
			s += "\n\nDirectories are created..."
			s += "\nFiles are Copyping..."
			s += fmt.Sprintf("\nProgress: %d%%", (m.entry_index/len(m.entry_wrappers)) * 100)

			if true && m.entry_index > 0 {
				for _, err := range (m.entry_wrappers[m.entry_index-1]).errs {
					s += err_style.Render(fmt.Sprintf("\nErr: %s", err))
				}
			}
		case FinalStep:
			s += "\n\nDirectories are created..."
			s += "\nFiles are Copied..."

			for _, entry_wrapper := range m.entry_wrappers {
				s += fmt.Sprintf("\n%s is copyied...", entry_wrapper.entry.Name())
			}

			s += "\n\n"

			for _, entry_wrapper := range m.entry_wrappers {
				for _, err := range entry_wrapper.errs {
					s += err_style.Render(fmt.Sprintf("\nErr: %s", err))
				}
			}
		}
	}

	if m.err != nil {
		s += err_style.Render(fmt.Sprintf("\n\nErr: %s\n", m.err.Error()))
	} else {
		s += "\n\n(press ctrl+c to quit)"
	}

	return fmt.Sprintf("%s\n", s)
}
