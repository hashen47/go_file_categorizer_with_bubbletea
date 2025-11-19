package app

import (
	"os"
	"fmt"
	tea "github.com/charmbracelet/bubbletea"
	bm "github.com/hashen47/go_file_categorizer_with_bubbletea/internal/bubbletea_model"
)

func Run() {
	p := tea.NewProgram(bm.Initial_model())
	if _, err := p.Run(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

