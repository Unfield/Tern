// Package uikit makes the site's Tern UI pages: the components, grouped,
// each with its live demo's source (src/lib/demos), the props read from
// the component's own source, and what docs/ui.md says about its
// accessibility.
package uikit

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/Unfield/Tern/website/internal/docs"
)

// ErrNotFound is returned for a component the site doesn't show.
var ErrNotFound = errors.New("uikit: no such component")

// Component is a component in the overview.
type Component struct {
	Name     string `json:"name"`
	Slug     string `json:"slug"`
	Category string `json:"category"`
	Summary  string `json:"summary"`
	// New marks components added in the release being prepared.
	New bool `json:"new,omitempty"`
}

// Category is a group of components.
type Category struct {
	Name       string      `json:"name"`
	About      string      `json:"about"`
	Components []Component `json:"components"`
}

// Prop is one of a component's props.
type Prop struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Default  string `json:"default,omitempty"`
	Doc      string `json:"doc,omitempty"`
	Required bool   `json:"required,omitempty"`
}

// Page is a component's page.
type Page struct {
	Component
	// AccessHTML is what docs/ui.md says about its accessibility.
	AccessHTML string `json:"accessHtml,omitempty"`
	Props      []Prop `json:"props"`
	// Extends names the HTML element whose attributes it also takes.
	Extends string `json:"extends,omitempty"`
	// Demo is the demo's source, and DemoHTML the same highlighted.
	Demo     string `json:"demo"`
	DemoHTML string `json:"demoHtml"`
	Import   string `json:"import"`
	// ImportHTML is Import highlighted.
	ImportHTML string     `json:"importHtml"`
	Source     string     `json:"source"`
	Prev       *Component `json:"prev,omitempty"`
	Next       *Component `json:"next,omitempty"`
}

var categories = []struct {
	name, about string
	items       [][3]string // name, summary, "new"
}{
	{"Inputs", "Form controls that post as ordinary fields and are wired to Field's label, description and error.", [][3]string{
		{"Button", "Actions, links that look like buttons, and a loading state that keeps focus."},
		{"ButtonGroup", "Buttons joined into one labelled group."},
		{"Input", "A text field with Tern's look, refilled after a failed post."},
		{"InputGroup", "Text or buttons inside an input's border."},
		{"Textarea", "A multi-line text field."},
		{"PasswordInput", "A password field with a show button that password managers still understand."},
		{"NumberInput", "A native number field with step buttons and a unit.", "new"},
		{"Select", "A native select, styled."},
		{"SelectMenu", "A select-only combobox for options with descriptions and groups."},
		{"Combobox", "A text field that filters options, or searches a server as you type."},
		{"FilterBar", "Faceted filters as chips, posted as a GET query.", "new"},
		{"TagsInput", "Several values under one name, posted as []string.", "new"},
		{"Checkbox", "A native checkbox with a description and an indeterminate state."},
		{"RadioGroup", "A fieldset of native radio buttons."},
		{"Switch", "An on/off switch that posts on or off."},
		{"Toggle", "A button that stays pressed."},
		{"ToggleGroup", "One or several choices from a row of buttons."},
		{"Slider", "One value or a range, with the keyboard and the pointer."},
		{"Rating", "Stars as a radio group, with half stars and a read-only mode.", "new"},
		{"ColorPicker", "A color from swatches, a hex field or a saturation and hue area, posted as #rrggbb.", "new"},
		{"DatePicker", "A date or a range, typed or picked from a calendar."},
		{"TimePicker", "A time of day from columns of hours and minutes, posted as 14:30.", "new"},
		{"DateRangePicker", "A range of days from presets such as Last 7 days, or from a calendar.", "new"},
		{"Calendar", "The ARIA date grid, for a day or a range."},
		{"CronInput", "A cron expression, described in words with its next runs, as the jobs package reads it.", "new"},
		{"InputOTP", "One-time codes drawn as boxes, filled from a text message."},
		{"FileUpload", "A drop zone around a native file input, with previews and checks.", "new"},
		{"KeyValueEditor", "Environment variables and other pairs, with masked values and .env pasting.", "new"},
		{"Field", "A label, description and error wired to the control inside."},
		{"FieldRow", "Fields and a button in one row, at one height, wrapping on phones.", "new"},
		{"Label", "A label for layouts without Field."},
		{"Form", "Checks Go's validation rules as the user types, and shows the server's errors."},
		{"SearchBox", "A search form that works without JavaScript and suggests results with it."},
		{"Command", "A command palette with groups, keywords, shortcuts and ⌘K."},
	}},
	{"Overlays", "Dialogs, menus and popovers in the top layer, so no container clips them.", [][3]string{
		{"Dialog", "A modal dialog that keeps what was typed when the backdrop is clicked."},
		{"AlertDialog", "A confirmation that starts on Cancel."},
		{"Sheet", "A dialog against an edge of the screen."},
		{"Drawer", "A bottom sheet that closes when dragged down."},
		{"Popover", "A non-modal panel opened by a button."},
		{"HoverCard", "A preview on hover or focus."},
		{"Tooltip", "A short description on hover and focus."},
		{"Menu", "A menu button with submenus, checkboxes, radio items and shortcuts."},
		{"ContextMenu", "A menu on right-click, long press or the menu key."},
		{"Menubar", "An application menu bar."},
		{"Toaster", "Notifications, announced to screen readers, that pause on hover."},
	}},
	{"Layout", "Structure for pages and panels.", [][3]string{
		{"Page", "A page's frame: title, breadcrumbs, actions and a width, with its sections stacked.", "new"},
		{"Section", "A panel of a page with a heading, actions that wrap, a footer, and a danger tone.", "new"},
		{"KeyValueList", "Labels and values, such as IDs with a copy button, stacked on phones.", "new"},
		{"Card", "A surface with a heading, actions and a footer."},
		{"Tabs", "The ARIA tabs pattern."},
		{"Accordion", "Sections that open and close under headings."},
		{"Collapsible", "One section that opens and closes."},
		{"Stepper", "Progress through a wizard, with Back and Next and jumps back to done steps.", "new"},
		{"Checklist", "An onboarding checklist that counts what's done and points to what's next.", "new"},
		{"NavigationMenu", "Site navigation with dropdown panels."},
		{"Breadcrumb", "Where a page sits, with long trails folded."},
		{"Pagination", "Pages as links or buttons."},
		{"Resizable", "Two panels with a handle between them."},
		{"ScrollArea", "A labelled scrolling region the keyboard can reach."},
		{"AspectRatio", "Content kept at a ratio."},
		{"Separator", "A line between content."},
		{"Item", "A row with media, a title, a description and actions."},
		{"Empty", "What a page shows when there's nothing yet."},
	}},
	{"Feedback", "State, progress and messages.", [][3]string{
		{"Alert", "A message in a tone, announced when it appears."},
		{"Banner", "A notice across the page that stays dismissed on later visits.", "new"},
		{"Badge", "A short label in a tone."},
		{"StatusDot", "A state with its label, never color alone.", "new"},
		{"RelativeTime", "“3 minutes ago”, kept up to date, with the exact time on hover and focus.", "new"},
		{"Duration", "A length of time: 380 ms, 4.2 s, 1m 42s.", "new"},
		{"Progress", "Progress, known or not."},
		{"UsageMeter", "Quota usage, with near and over limit said in words.", "new"},
		{"Spinner", "Something is loading."},
		{"Skeleton", "A placeholder while content loads."},
		{"Avatar", "A picture or initials."},
		{"Kbd", "A key or a shortcut."},
		{"Highlight", "Search matches, marked."},
	}},
	{"Data", "Tables and charts that work with the keyboard and have their data as a table.", [][3]string{
		{"Table", "A semantic table from columns and rows."},
		{"DataTable", "Sorting, search, selection and pages, in the browser or on the server."},
		{"LineChart", "Series over time, with a readout on hover and the arrow keys."},
		{"AreaChart", "A line chart with its area filled."},
		{"BarChart", "Bars, grouped, stacked or horizontal."},
		{"DonutChart", "Parts of a whole."},
		{"Stat", "A number with its change and a trend."},
		{"Sparkline", "A trend in a line of text."},
		{"Heatmap", "Activity by day over a year, as a keyboard grid.", "new"},
	}},
	{"Developer tools", "For dashboards that show developers their own systems.", [][3]string{
		{"CodeBlock", "Code highlighted on the server, with line numbers, marked lines and copying.", "new"},
		{"CopyButton", "Copies text and says so to screen readers.", "new"},
		{"Diff", "The lines that changed between two texts.", "new"},
		{"LogViewer", "Streaming logs with ANSI colors, search and following new lines.", "new"},
		{"VirtualList", "Thousands of rows of any height, rendering only those in view, keeping your place as rows are added above.", "new"},
		{"Timeline", "The steps of a process, with the current one marked.", "new"},
		{"Tree", "The ARIA tree view, for files and nested resources.", "new"},
		{"CodeEditor", "Editing code, on CodeMirror, that posts like a textarea.", "new"},
		{"JsonViewer", "A JSON value as a tree that opens level by level, with copying of values and paths.", "new"},
		{"TraceWaterfall", "The spans of a trace on a shared time axis, nested by parent.", "new"},
		{"Snippet", "A shell command with copying, and tabs for its variants such as package managers.", "new"},
		{"Terminal", "A command line with history, streaming output and ANSI colors.", "new"},
	}},
	{"Apps", "Larger parts of app screens: boards, chats, inboxes, calendars and mobile lists.", [][3]string{
		{"Kanban", "Cards in columns, moved by dragging, by the keyboard or from their menu.", "new"},
		{"ChatThread", "A long conversation with replies, reactions and read markers, loading older messages as you scroll up.", "new"},
		{"Composer", "A message field with @mentions and other suggestions, attachments, and reply and edit modes.", "new"},
		{"NotificationInbox", "Read and unread notifications, inline or behind a bell with a count.", "new"},
		{"EventCalendar", "Events in month, week and day views, with overlaps side by side.", "new"},
		{"SwipeRow", "A list row with actions behind it, also in its menu.", "new"},
		{"PullToRefresh", "A list that refreshes when pulled down, or from a button.", "new"},
	}},
}

// Slug is a component's address: DataTable is data-table.
func Slug(name string) string {
	var b strings.Builder
	for i, r := range name {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				b.WriteByte('-')
			}
			r += 'a' - 'A'
		}
		b.WriteRune(r)
	}
	return b.String()
}

// Categories lists every component the site shows, by category.
func Categories() []Category {
	out := make([]Category, len(categories))
	for i, c := range categories {
		out[i] = Category{Name: c.name, About: c.about}
		for _, it := range c.items {
			out[i].Components = append(out[i].Components, Component{Name: it[0], Slug: Slug(it[0]), Category: c.name, Summary: it[1], New: it[2] == "new"})
		}
	}
	return out
}

func all() []Component {
	var out []Component
	for _, c := range Categories() {
		out = append(out, c.Components...)
	}
	return out
}

// Slugs lists every component page.
func Slugs() []string {
	var out []string
	for _, c := range all() {
		out = append(out, c.Slug)
	}
	return out
}

// Get is a component's page.
func Get(slug string) (*Page, error) {
	list := all()
	for i, c := range list {
		if c.Slug != slug {
			continue
		}
		from := "@ternkit/tern/ui"
		if c.Name == "CodeEditor" {
			// Apart from the rest, so only apps that edit code bundle CodeMirror.
			from = "@ternkit/tern/ui/editor"
		}
		p := &Page{Component: c, Import: "import { " + c.Name + " } from '" + from + "';"}
		if i > 0 {
			p.Prev = &list[i-1]
		}
		if i < len(list)-1 {
			p.Next = &list[i+1]
		}
		src, err := os.ReadFile(filepath.Join(docs.Root, "packages", "tern", "src", "ui", c.Name+".svelte"))
		if err != nil {
			return nil, err
		}
		p.Props, p.Extends = Props(string(src), func(name string) string {
			b, _ := os.ReadFile(filepath.Join(docs.Root, "packages", "tern", "src", "ui", name+".svelte"))
			return string(b)
		})
		demo, err := os.ReadFile(filepath.Join("src", "lib", "demos", c.Name+".svelte"))
		if err != nil {
			return nil, err
		}
		p.Demo = strings.TrimRight(string(demo), "\n")
		p.DemoHTML = docs.Highlight("svelte", p.Demo)
		p.ImportHTML = docs.Highlight("ts", p.Import)
		p.Source = docs.RepoURL + "/blob/main/packages/tern/src/ui/" + c.Name + ".svelte"
		a, err := accessibility()
		if err != nil {
			return nil, err
		}
		if t := a[c.Name]; t != "" {
			p.AccessHTML = inlineHTML(strings.ToUpper(t[:1]) + t[1:])
		}
		return p, nil
	}
	return nil, ErrNotFound
}

var (
	accessOnce sync.Once
	accessMap  map[string]string
	accessErr  error
	rowRe      = regexp.MustCompile("(?m)^\\| (`[^|]+) \\| (.+) \\|$")
	nameRe     = regexp.MustCompile("`([A-Z][A-Za-z]+)`")
)

// accessibility reads the component tables in docs/ui.md: each component
// named in a row's first cell gets the row's second cell. A row that names
// a component first wins over one that mentions it later.
func accessibility() (map[string]string, error) {
	accessOnce.Do(func() {
		b, err := os.ReadFile(filepath.Join(docs.Root, "docs", "ui.md"))
		if err != nil {
			accessErr = err
			return
		}
		first := map[string]bool{}
		accessMap = map[string]string{}
		for _, m := range rowRe.FindAllStringSubmatch(string(b), -1) {
			for i, n := range nameRe.FindAllStringSubmatch(m[1], -1) {
				name := n[1]
				if _, ok := accessMap[name]; ok && (first[name] || i > 0) {
					continue
				}
				accessMap[name] = m[2]
				first[name] = i == 0
			}
		}
	})
	return accessMap, accessErr
}
