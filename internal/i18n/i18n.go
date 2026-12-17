package i18n

import (
	"os"
	"strings"
)

type Text struct {
	Code           string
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

	EditorTitle    string
	OpenWith       string
	FileManager    string
	DefaultApp     string
	LanguageTitle  string
	ChooseLanguage string
	ThemeTitle     string
	ChooseTheme    string

	Move        string
	Select      string
	Open        string
	Cancel      string
	ClearFilter string
	Accept      string
	Filter      string
	Editor      string
	Fetch       string
	ViewDiff    string
	LeaveCommit string
	Commit      string
	ViewCommit  string
	Scroll      string
	HunkNav     string
	HalfPage    string
	Panel       string
	GoToPanel   string
	Refresh     string
	Help        string
	Quit        string
	Copy        string
	Copied      string
	Search      string
	NextMatch   string
	SearchCount string
	NoMatches   string
	Run         string

	PaletteTitle       string
	PalettePlaceholder string
	CmdFilter          string
	CmdSearch          string
	CmdNextMatch       string
	CmdPrevMatch       string
	CmdClear           string
	CmdDown            string
	CmdUp              string
	CmdFirst           string
	CmdLast            string
	CmdNextPanel       string
	CmdPrevPanel       string
	CmdGoRepos         string
	CmdGoFiles         string
	CmdGoCommits       string
	CmdGoDiff          string
	CmdOpen            string
	CmdOnlyChanged     string
	OnlyChanged        string
	CmdSort            string
	Sort               string
	ByActivity         string
	ByName             string
	CmdPR              string
	NeedGh             string
	OpeningPR          string
	CmdNextHunk        string
	CmdPrevHunk        string
	CmdHalfDown        string
	CmdHalfUp          string
	CmdEditor          string
	CmdPickEditor      string
	CmdCopy            string
	CmdLanguage        string
	CmdTheme           string
	CmdFetch           string
	CmdRefresh         string
	CmdQuit            string

	Now       string
	Units     [6]string
	Today     string
	Yesterday string
	Months    [12]string
	DayFirst  bool
}

var english = Text{
	Code:           "en",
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

	ReposTitle:        "Repos",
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
	FilesTitle:       "Changed files · %d",
	CommitFilesTitle: "Files · commit %s",
	Loading:          "Loading…",
	CommitNoFiles:    "The commit changes no files",
	NoLocalChanges:   "No local changes",
	Staged:           "Staged",
	Unstaged:         "Unstaged",
	Conflicted:       "Conflicted",
	Untracked:        "Untracked",
	CommitsTitle:     "Commits",
	NoCommits:        "No commits",

	DiffTitle:        "Diff",
	Binary:           "Binary file",
	NoContentChanges: "No content changes",
	Hunk:             [2]string{"hunk", "hunks"},
	File:             [2]string{"file", "files"},
	StateStaged:      "staged",
	StateUnstaged:    "unstaged",
	StateConflicted:  "conflicted",
	StateUntracked:   "untracked",

	EditorTitle:    "Editor",
	OpenWith:       "Open with",
	FileManager:    "File manager",
	DefaultApp:     "Default app",
	LanguageTitle:  "Language",
	ChooseLanguage: "Interface language",
	ThemeTitle:     "Theme",
	ChooseTheme:    "Colors of the interface",

	Move:        "move",
	Select:      "select",
	Open:        "open",
	Cancel:      "cancel",
	ClearFilter: "clear filter",
	Accept:      "accept",
	Filter:      "filter",
	Editor:      "editor",
	Fetch:       "fetch",
	ViewDiff:    "view diff",
	LeaveCommit: "back to local changes",
	Commit:      "commit",
	ViewCommit:  "view commit files",
	Scroll:      "scroll",
	HunkNav:     "hunk",
	HalfPage:    "half page",
	Panel:       "panel",
	GoToPanel:   "go to panel",
	Refresh:     "refresh",
	Help:        "commands",
	Quit:        "quit",
	Copy:        "copy",
	Copied:      "Copied %s",
	Search:      "search",
	NextMatch:   "next / previous",
	SearchCount: "%d of %d",
	NoMatches:   "no matches",
	Run:         "run",

	PaletteTitle:       "Commands",
	PalettePlaceholder: "type to find a command",
	CmdFilter:          "Filter repos and worktrees",
	CmdSearch:          "Search the diff",
	CmdNextMatch:       "Next match",
	CmdPrevMatch:       "Previous match",
	CmdClear:           "Clear the search, leave the commit or clear the filter",
	CmdDown:            "Move down",
	CmdUp:              "Move up",
	CmdFirst:           "Go to the first item",
	CmdLast:            "Go to the last item",
	CmdNextPanel:       "Next panel",
	CmdPrevPanel:       "Previous panel",
	CmdGoRepos:         "Go to Repos",
	CmdGoFiles:         "Go to Files",
	CmdGoCommits:       "Go to Commits",
	CmdGoDiff:          "Go to Diff",
	CmdOpen:            "Open the selection",
	CmdOnlyChanged:     "Show only repos with changes, or all",
	OnlyChanged:        "with changes",
	CmdSort:            "Sort repos by activity or by name",
	Sort:               "sort",
	ByActivity:         "by activity",
	ByName:             "by name",
	CmdPR:              "Open the pull request of the branch in the browser",
	NeedGh:             "Install gh to open pull requests",
	OpeningPR:          "Opening the pull request of %s…",
	CmdNextHunk:        "Next hunk",
	CmdPrevHunk:        "Previous hunk",
	CmdHalfDown:        "Half a page down in the diff",
	CmdHalfUp:          "Half a page up in the diff",
	CmdEditor:          "Open in the editor",
	CmdPickEditor:      "Choose another editor",
	CmdCopy:            "Copy the branch, file path or commit hash",
	CmdLanguage:        "Change the language",
	CmdTheme:           "Choose the theme",
	CmdFetch:           "Fetch the selected repo",
	CmdRefresh:         "Refresh everything",
	CmdQuit:            "Quit",

	Now:       "now",
	Units:     [6]string{"min", "h", "d", "w", "mo", "y"},
	Today:     "today",
	Yesterday: "yesterday",
	Months:    [12]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"},
}

var spanish = Text{
	Code:           "es",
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

	ReposTitle:        "Repos",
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
	FilesTitle:       "Archivos cambiados · %d",
	CommitFilesTitle: "Archivos · commit %s",
	Loading:          "Cargando…",
	CommitNoFiles:    "El commit no cambia archivos",
	NoLocalChanges:   "Sin cambios locales",
	Staged:           "Preparados",
	Unstaged:         "Sin preparar",
	Conflicted:       "En conflicto",
	Untracked:        "Sin seguimiento",
	CommitsTitle:     "Commits",
	NoCommits:        "Sin commits",

	DiffTitle:        "Diff",
	Binary:           "Archivo binario",
	NoContentChanges: "Sin cambios de contenido",
	Hunk:             [2]string{"bloque", "bloques"},
	File:             [2]string{"archivo", "archivos"},
	StateStaged:      "preparado",
	StateUnstaged:    "sin preparar",
	StateConflicted:  "en conflicto",
	StateUntracked:   "sin seguimiento",

	EditorTitle:    "Editor",
	OpenWith:       "Abrir con",
	FileManager:    "Explorador de archivos",
	DefaultApp:     "Aplicación predeterminada",
	LanguageTitle:  "Idioma",
	ChooseLanguage: "Idioma de la interfaz",
	ThemeTitle:     "Tema",
	ChooseTheme:    "Colores de la interfaz",

	Move:        "mover",
	Select:      "elegir",
	Open:        "abrir",
	Cancel:      "cancelar",
	ClearFilter: "borrar filtro",
	Accept:      "aceptar",
	Filter:      "filtrar",
	Editor:      "editor",
	Fetch:       "fetch",
	ViewDiff:    "ver diff",
	LeaveCommit: "volver a cambios locales",
	Commit:      "commit",
	ViewCommit:  "ver archivos del commit",
	Scroll:      "desplazar",
	HunkNav:     "bloque",
	HalfPage:    "media página",
	Panel:       "panel",
	GoToPanel:   "ir a panel",
	Refresh:     "refrescar",
	Help:        "comandos",
	Quit:        "salir",
	Copy:        "copiar",
	Copied:      "Copiado: %s",
	Search:      "buscar",
	NextMatch:   "siguiente / anterior",
	SearchCount: "%d de %d",
	NoMatches:   "sin coincidencias",
	Run:         "ejecutar",

	PaletteTitle:       "Comandos",
	PalettePlaceholder: "escribe para buscar un comando",
	CmdFilter:          "Filtrar repos y worktrees",
	CmdSearch:          "Buscar en el diff",
	CmdNextMatch:       "Coincidencia siguiente",
	CmdPrevMatch:       "Coincidencia anterior",
	CmdClear:           "Borrar la búsqueda, salir del commit o borrar el filtro",
	CmdDown:            "Bajar",
	CmdUp:              "Subir",
	CmdFirst:           "Ir al primer elemento",
	CmdLast:            "Ir al último elemento",
	CmdNextPanel:       "Panel siguiente",
	CmdPrevPanel:       "Panel anterior",
	CmdGoRepos:         "Ir a Repos",
	CmdGoFiles:         "Ir a Archivos",
	CmdGoCommits:       "Ir a Commits",
	CmdGoDiff:          "Ir a Diff",
	CmdOpen:            "Abrir la selección",
	CmdOnlyChanged:     "Mostrar solo los repos con cambios, o todos",
	OnlyChanged:        "con cambios",
	CmdSort:            "Ordenar los repos por actividad o por nombre",
	Sort:               "ordenar",
	ByActivity:         "por actividad",
	ByName:             "por nombre",
	CmdPR:              "Abrir en el navegador el pull request de la rama",
	NeedGh:             "Instala gh para abrir pull requests",
	OpeningPR:          "Abriendo el pull request de %s…",
	CmdNextHunk:        "Bloque siguiente",
	CmdPrevHunk:        "Bloque anterior",
	CmdHalfDown:        "Bajar media página en el diff",
	CmdHalfUp:          "Subir media página en el diff",
	CmdEditor:          "Abrir en el editor",
	CmdPickEditor:      "Elegir otro editor",
	CmdCopy:            "Copiar la rama, la ruta del archivo o el hash del commit",
	CmdLanguage:        "Cambiar el idioma",
	CmdTheme:           "Elegir el tema",
	CmdFetch:           "Fetch del repo seleccionado",
	CmdRefresh:         "Refrescar todo",
	CmdQuit:            "Salir",

	Now:       "ahora",
	Units:     [6]string{"min", "h", "d", "sem", "mes", "a"},
	Today:     "hoy",
	Yesterday: "ayer",
	Months:    [12]string{"ene", "feb", "mar", "abr", "may", "jun", "jul", "ago", "sep", "oct", "nov", "dic"},
	DayFirst:  true,
}

var Languages = []*Text{&english, &spanish}

// ByCode returns the language with that code, or nil when there is none.
func ByCode(code string) *Text {
	for _, t := range Languages {
		if t.Code == code {
			return t
		}
	}
	return nil
}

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
