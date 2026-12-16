package i18n

import (
	"os"
	"strings"
)

type Text struct {
	Name           string
	TooSmall       string
	Counts         string
	Changed        string
	Updating       string
	UpdatedSeconds string
	UpdatedMinutes string

	FetchBusy     string
	Fetching      string
	FetchDone     string
	NoEditors     string
	FileMissing   string
	NotADirectory string

	ReposTitle        string
	FilterPlaceholder string
	FilterCount       string
	FilterHint        string
	LegendChanges     string
	LegendUnpushed    string
	LegendToPull      string
	LegendClean       string

	Branch           string
	Detached         string
	NoBranchInfo     string
	NoCommitsYet     string
	NoRemote         string
	Against          string
	FilesTitle       string
	CommitFilesTitle string
	Loading          string
	CommitNoFiles    string
	NoLocalChanges   string
	ChipLocal        string
	ChipCommit       string
	Staged           string
	Unstaged         string
	Conflicted       string
	Untracked        string
	CommitsTitle     string
	NoCommits        string

	DiffTitle        string
	Binary           string
	NoContentChanges string
	Hunk             [2]string
	File             [2]string
	StateStaged      string
	StateUnstaged    string
	StateConflicted  string
	StateUntracked   string

	HelpTitle      string
	EditorTitle    string
	OpenWith       string
	LanguageTitle  string
	ChooseLanguage string

	Move          string
	Select        string
	Open          string
	Cancel        string
	CloseHelp     string
	ClearFilter   string
	Accept        string
	Filter        string
	Editor        string
	Fetch         string
	ViewDiff      string
	ToggleMode    string
	Commit        string
	ViewCommit    string
	Scroll        string
	HunkNav       string
	HalfPage      string
	Panel         string
	GoToPanel     string
	Refresh       string
	Help          string
	Quit          string
	HelpFilter    string
	HelpClear     string
	HelpMove      string
	HelpEdges     string
	HelpPanels    string
	HelpGoTo      string
	HelpEnter     string
	HelpToggle    string
	HelpHunks     string
	HelpHalfPage  string
	HelpEditor    string
	HelpPickAgain string
	HelpLanguage  string
	HelpCopy      string
	HelpSearch    string
	HelpNextMatch string
	HelpFetch     string
	Copy          string
	Copied        string
	Search        string
	NextMatch     string
	SearchCount   string
	NoMatches     string
	HelpRefresh   string

	Now       string
	Units     [6]string
	Today     string
	Yesterday string
	Months    [12]string
	DayFirst  bool
}

var english = Text{
	Name:           "English",
	TooSmall:       "Terminal too small: bwe needs %d×%d cells.",
	Counts:         "%d repos · %d worktrees",
	Changed:        "● %d with changes",
	Updating:       "updating…",
	UpdatedSeconds: "updated %d s ago",
	UpdatedMinutes: "updated %d min ago",

	FetchBusy:     "A fetch is already running",
	Fetching:      "Fetching %s…",
	FetchDone:     "Fetch finished in %s",
	NoEditors:     "No supported editor is installed",
	FileMissing:   "The file does not exist in the worktree",
	NotADirectory: "%s is not a directory",

	ReposTitle:        "1 Repos",
	FilterPlaceholder: "type to filter",
	FilterCount:       "%d of %d",
	FilterHint:        "The filter matches repo, worktree and branch names. The parent repo is dimmed for context.",
	LegendChanges:     " changes",
	LegendUnpushed:    " unpushed",
	LegendToPull:      " to pull",
	LegendClean:       " clean",

	Branch:           "branch ",
	Detached:         "HEAD detached at ",
	NoBranchInfo:     "no branch information",
	NoCommitsYet:     " · no commits",
	NoRemote:         " · no remote reference",
	Against:          " against %s",
	FilesTitle:       "2 Changed files · %d",
	CommitFilesTitle: "2 Files · commit %s",
	Loading:          "Loading…",
	CommitNoFiles:    "The commit changes no files",
	NoLocalChanges:   "No local changes",
	ChipLocal:        "[ local · %d ]",
	ChipCommit:       "[ commit %s ]",
	Staged:           "Staged",
	Unstaged:         "Unstaged",
	Conflicted:       "Conflicted",
	Untracked:        "Untracked",
	CommitsTitle:     "3 Commits",
	NoCommits:        "No commits",

	DiffTitle:        "4 Diff",
	Binary:           "Binary file",
	NoContentChanges: "No content changes",
	Hunk:             [2]string{"hunk", "hunks"},
	File:             [2]string{"file", "files"},
	StateStaged:      "staged",
	StateUnstaged:    "unstaged",
	StateConflicted:  "conflicted",
	StateUntracked:   "untracked",

	HelpTitle:      "Help",
	EditorTitle:    "Editor",
	OpenWith:       "Open with",
	LanguageTitle:  "Language",
	ChooseLanguage: "Interface language",

	Move:          "move",
	Select:        "select",
	Open:          "open",
	Cancel:        "cancel",
	CloseHelp:     "close help",
	ClearFilter:   "clear filter",
	Accept:        "accept",
	Filter:        "filter",
	Editor:        "editor",
	Fetch:         "fetch",
	ViewDiff:      "view diff",
	ToggleMode:    "local / commit",
	Commit:        "commit",
	ViewCommit:    "view commit files",
	Scroll:        "scroll",
	HunkNav:       "hunk",
	HalfPage:      "half page",
	Panel:         "panel",
	GoToPanel:     "go to panel",
	Refresh:       "refresh",
	Help:          "help",
	Quit:          "quit",
	HelpFilter:    "filter repos and worktrees",
	HelpClear:     "clear the filter",
	HelpMove:      "move or scroll",
	HelpEdges:     "first and last",
	HelpPanels:    "next and previous panel",
	HelpGoTo:      "go to a panel",
	HelpEnter:     "open: files, diff or commit files",
	HelpToggle:    "switch between local changes and commit",
	HelpHunks:     "next and previous hunk of the diff",
	HelpHalfPage:  "half a page of the diff",
	HelpEditor:    "open in the editor",
	HelpPickAgain: "choose another editor",
	HelpLanguage:  "change the language",
	HelpCopy:      "copy the branch, the file path or the commit hash",
	HelpSearch:    "search in the diff (from the diff panel)",
	HelpNextMatch: "next and previous match",
	Copy:          "copy",
	Copied:        "Copied %s",
	Search:        "search",
	NextMatch:     "next / previous",
	SearchCount:   "%d of %d",
	NoMatches:     "no matches",
	HelpFetch:     "fetch the selected repo",
	HelpRefresh:   "refresh everything",

	Now:       "now",
	Units:     [6]string{"min", "h", "d", "w", "mo", "y"},
	Today:     "today",
	Yesterday: "yesterday",
	Months:    [12]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"},
}

var spanish = Text{
	Name:           "Español",
	TooSmall:       "Terminal demasiado pequeña: bwe necesita %d×%d celdas.",
	Counts:         "%d repos · %d worktrees",
	Changed:        "● %d con cambios",
	Updating:       "actualizando…",
	UpdatedSeconds: "actualizado hace %d s",
	UpdatedMinutes: "actualizado hace %d min",

	FetchBusy:     "Ya hay un fetch en curso",
	Fetching:      "Fetch en %s…",
	FetchDone:     "Fetch completado en %s",
	NoEditors:     "No hay editores soportados instalados",
	FileMissing:   "El archivo no existe en el worktree",
	NotADirectory: "%s no es una carpeta",

	ReposTitle:        "1 Repos",
	FilterPlaceholder: "escribe para filtrar",
	FilterCount:       "%d de %d",
	FilterHint:        "El filtro busca en el nombre del repo, del worktree y de la rama. El repo padre se muestra atenuado para dar contexto.",
	LegendChanges:     " cambios",
	LegendUnpushed:    " sin subir",
	LegendToPull:      " por bajar",
	LegendClean:       " limpio",

	Branch:           "rama ",
	Detached:         "HEAD separado en ",
	NoBranchInfo:     "sin información de la rama",
	NoCommitsYet:     " · sin commits",
	NoRemote:         " · sin referencia remota",
	Against:          " sobre %s",
	FilesTitle:       "2 Archivos cambiados · %d",
	CommitFilesTitle: "2 Archivos · commit %s",
	Loading:          "Cargando…",
	CommitNoFiles:    "El commit no cambia archivos",
	NoLocalChanges:   "Sin cambios locales",
	ChipLocal:        "[ locales · %d ]",
	ChipCommit:       "[ commit %s ]",
	Staged:           "Preparados",
	Unstaged:         "Sin preparar",
	Conflicted:       "En conflicto",
	Untracked:        "Sin seguimiento",
	CommitsTitle:     "3 Commits",
	NoCommits:        "Sin commits",

	DiffTitle:        "4 Diff",
	Binary:           "Archivo binario",
	NoContentChanges: "Sin cambios de contenido",
	Hunk:             [2]string{"bloque", "bloques"},
	File:             [2]string{"archivo", "archivos"},
	StateStaged:      "preparado",
	StateUnstaged:    "sin preparar",
	StateConflicted:  "en conflicto",
	StateUntracked:   "sin seguimiento",

	HelpTitle:      "Ayuda",
	EditorTitle:    "Editor",
	OpenWith:       "Abrir con",
	LanguageTitle:  "Idioma",
	ChooseLanguage: "Idioma de la interfaz",

	Move:          "mover",
	Select:        "elegir",
	Open:          "abrir",
	Cancel:        "cancelar",
	CloseHelp:     "cerrar ayuda",
	ClearFilter:   "borrar filtro",
	Accept:        "aceptar",
	Filter:        "filtrar",
	Editor:        "editor",
	Fetch:         "fetch",
	ViewDiff:      "ver diff",
	ToggleMode:    "locales / commit",
	Commit:        "commit",
	ViewCommit:    "ver archivos del commit",
	Scroll:        "desplazar",
	HunkNav:       "bloque",
	HalfPage:      "media página",
	Panel:         "panel",
	GoToPanel:     "ir a panel",
	Refresh:       "refrescar",
	Help:          "ayuda",
	Quit:          "salir",
	HelpFilter:    "filtrar repos y worktrees",
	HelpClear:     "borrar el filtro",
	HelpMove:      "mover o desplazar",
	HelpEdges:     "inicio y fin",
	HelpPanels:    "siguiente y anterior panel",
	HelpGoTo:      "ir a un panel",
	HelpEnter:     "abrir: archivos, diff o archivos del commit",
	HelpToggle:    "alternar cambios locales y commit",
	HelpHunks:     "bloque siguiente y anterior del diff",
	HelpHalfPage:  "media página del diff",
	HelpEditor:    "abrir en el editor",
	HelpPickAgain: "elegir otro editor",
	HelpLanguage:  "cambiar el idioma",
	HelpCopy:      "copiar la rama, la ruta del archivo o el hash del commit",
	HelpSearch:    "buscar en el diff (desde el panel del diff)",
	HelpNextMatch: "coincidencia siguiente y anterior",
	Copy:          "copiar",
	Copied:        "Copiado: %s",
	Search:        "buscar",
	NextMatch:     "siguiente / anterior",
	SearchCount:   "%d de %d",
	NoMatches:     "sin coincidencias",
	HelpFetch:     "fetch del repo seleccionado",
	HelpRefresh:   "refrescar todo",

	Now:       "ahora",
	Units:     [6]string{"min", "h", "d", "sem", "mes", "a"},
	Today:     "hoy",
	Yesterday: "ayer",
	Months:    [12]string{"ene", "feb", "mar", "abr", "may", "jun", "jul", "ago", "sep", "oct", "nov", "dic"},
	DayFirst:  true,
}

var Languages = []*Text{&english, &spanish}

// Detect follows the locale precedence of POSIX: LC_ALL, then LC_MESSAGES, then LANG.
func Detect() *Text {
	for _, name := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if value := os.Getenv(name); value != "" {
			if strings.HasPrefix(value, "es") {
				return &spanish
			}
			return &english
		}
	}
	return &english
}
