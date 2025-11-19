package bubbletea_model

import (
	"os"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/bubbles/textinput"
)

var (
	title_style   lipgloss.Style = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#253af5"))
	key_style     lipgloss.Style = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#52f268"))
	value_style   lipgloss.Style = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#fff"))
	err_style     lipgloss.Style = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#db2c2c"))
)

type Step int

const (
	GetSrcStep Step = iota
	GetDstStep
	GetOutputDirStep
	CreateDirsStep
	CopyFilesStep
	FinalStep
)

type State int

const (
	InitialState State = iota  // path setting state
	ProcessState               // files move/copy state
)

type model struct {
	src            string
	dst            string
	dir            string
	step           Step
	state          State
	ti             textinput.Model
	show_ti        bool
	entry_wrappers []DirEntryWrapper
	entry_index    int
	err            error
}

type DirEntryWrapper struct {
	entry      os.DirEntry
	errs       []error 
	is_copied  bool
}

type ExtDir struct {
	dir string
	ext string
	sub []ExtDir
}

var extAndDirs = []ExtDir{
    {
        dir : "JAVASCRIPT",
        ext : "js",
    },
    {
        dir : "PYTHON",
        ext : "py",
    },
    {
        dir : "HTML",
        ext : "html",
    },
    {
        dir : "SQL",
        ext : "sql",
    },
    {
        dir : "YAML",
        ext : "yml",
    },
    {
        dir : "ZIP",
        ext : "zip",
    },
    {
        dir : "DEB",
        ext : "deb",
    },
    {
        dir : "TAR",
        ext : "tar",
    },
    {
        dir : "GZ",
        ext : "gz",
    },
    {
        dir : "EXE",
        ext : "exe",
    },
    {
        dir : "ISO",
        ext : "iso",
    },
    {
        dir : "TEXT",
        ext : "txt",
    },
    {
        dir : "PDF",
        ext : "pdf",
    },
    {
        dir : "MS_WORD_DOCS",
        ext : "docx",
    },
    {
        dir : "MS_EXCEL_DOCS",
        ext : "xlsx",
    },
    {
        dir : "DIRECTORIES",
        ext : "directory",
    },
    {
        dir : "OTHERS",
        ext : "",
    },
    {
        dir : "AUDIOS",
        ext : "",
        sub : []ExtDir{
            {
                dir : "WAV",
                ext : "wav",
            },
            {
                dir : "MP3",
                ext : "mp3",
            },
        },
    },
    {
        dir : "VIDEOS",
        ext : "",
        sub : []ExtDir{
            {
                dir : "MP4",
                ext : "mp4",
            },
            {
                dir : "AVI",
                ext : "avi",
            },
        },
    },
    {
        dir : "IMAGES",
        ext : "",
        sub : []ExtDir{
            {
                dir : "JPEG",
                ext : "jpeg",
            },
            {
                dir : "PNG",
                ext : "png",
            },
            {
                dir : "JPG",
                ext : "jpg",
            },
        },
    },
}



