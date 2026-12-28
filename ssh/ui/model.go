package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/colorprofile"
	"golang.org/x/time/rate"

	tea "charm.land/bubbletea/v2"

	"github.com/MacroPower/macropower.github.io/ssh/content"
	"github.com/MacroPower/macropower.github.io/ssh/visitor"
)

// The smallest window that the app draws in.
const (
	minWidth  = 60
	minHeight = 20
)

// screen is one entry of the navigation stack. See [dashboard], [table],
// [reader], [dialog], and [shell] for implementations.
type screen interface {
	crumb() string // the breadcrumb
	view() string  // the entry of [views] that the screen belongs to, or ""
	resource() *resource
	hints() []hint

	// Layout sets the size of the body. An open bar takes bar rows from it.
	layout(w, h, bar int)
	// Draw returns the lines of the body, which starts at row y.
	draw(m *model, y int) []string

	// Key handles a key press, and reports false for a key that the screen
	// does not use.
	key(m *model, k string) (tea.Cmd, bool)
	// Wheel scrolls. The pointer is at column x and row y of the body.
	wheel(m *model, x, y, by int)
}

// searcher is a [screen] that the filter bar works on. See [table] and
// [reader] for implementations.
type searcher interface {
	screen
	query() string
	begin() // starts a search at the current place
	search(q string)
}

// model is one session.
type model struct {
	encore  *encore       // nil when no clip plays
	encores *rate.Limiter // shared by the sessions
	gallery *gallery      // shared by the sessions

	site    *content.Site
	now     time.Time
	home    *dashboard
	kube    *cluster
	books   *library
	bar     *bar                // nil when closed
	reduce  func(string) string // see [reducer]
	flash   string
	visitor visitor.Facts
	facts   []fact // see [headerFacts]
	stack   []screen
	read    map[*content.Post]bool // the posts that the visitor opened
	areas   []area                 // what the pointer can click, from the last draw
	trail   trail                  // the earlier screens in memory

	w, h     int
	flashID  int
	held     int // how many places in the gallery this session has
	flashBad bool
	tmux     bool // whether the terminal is tmux
	scaled   bool // whether the CV has a second replica, see [model.scale]
	progress bool // whether the terminal gets a progress bar
	nested   bool // whether the environment names tmux or GNU screen
	sharp    bool // whether the terminal shows pictures in full
	profile  colorprofile.Profile
}

// area is a rectangle that runs do on a click.
type area struct {
	do         func() tea.Cmd
	x, y, w, h int
}

type flashDone int

// App shows one site to every session. The sessions share the site, which they
// do not change, and the posts that they render. It is safe for concurrent use.
//
// Create instances with [New].
type App struct {
	site    *content.Site
	books   *library
	encores *rate.Limiter
	gallery *gallery
}

// New creates a new [App] that shows site.
func New(site *content.Site) *App {
	return &App{site: site, books: newLibrary(), encores: newEncores(), gallery: newGallery()}
}

// Model returns the [tea.Model] of a new session of the visitor that v
// describes. The model shows a [visitor.RoundTrip] when it gets one. Its
// PostsRead method returns how many posts the visitor read. Call its Close
// method when the session ends. For one hidden login name, the model plays only
// the clip and then quits. Its Refusal method returns why the clip did not play.
func (a *App) Model(v visitor.Facts) tea.Model {
	m := newModel(a.site, a.books, time.Now())
	m.encores, m.gallery = a.encores, a.gallery
	m.meet(v)

	if wantsCameo(v) {
		return newCameo(m)
	}

	return m
}

func newModel(site *content.Site, books *library, now time.Time) *model {
	home := newDashboard(site, now)

	m := &model{
		site: site, now: now, home: home, books: books, stack: []screen{home},
		encores: newEncores(), gallery: newGallery(), kube: newCluster(now),
		read: map[*content.Post]bool{},
	}
	m.setProfile(colorprofile.TrueColor)
	m.meet(visitor.Facts{})

	return m
}

// meet sets the visitor that the header describes.
func (m *model) meet(v visitor.Facts) { m.visitor, m.facts = v, headerFacts(m.site, v, 0) }

func (m *model) setProfile(p colorprofile.Profile) { m.profile, m.reduce = p, reducer(p) }

// PostsRead returns how many different posts the visitor opened to read.
func (m *model) PostsRead() int { return len(m.read) }

// Init implements [tea.Model]. It asks for the name of the terminal, which
// decides whether the terminal gets a progress bar and sharp pictures.
func (m *model) Init() tea.Cmd { return tea.RequestTerminalVersion }

// Update implements [tea.Model].
func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := m.handle(msg)
	m.syncPods()
	m.layout()
	m.sharpen()

	return m, cmd
}

func (m *model) handle(msg tea.Msg) tea.Cmd {
	// These arrive only once, so the app also takes them while a clip plays.
	switch msg := msg.(type) {
	case visitor.RoundTrip:
		m.facts = headerFacts(m.site, m.visitor, msg)

		return nil

	case tea.TerminalVersionMsg:
		m.progress = readsProgress(msg.Name)

		// Inside tmux, Bubble Tea can start a tmux process to find out more.
		if atLeast(sharpTerminals, msg.Name) && !m.nested {
			return tea.RequestImageSupport
		}

		return nil

	case tea.ImageSupportMsg:
		m.sharp = msg.Protocol == tea.ImageProtocolKitty
		if !m.sharp {
			m.blur()
		}

		return nil

	case podDue:
		return m.kube.step(msg)
	}

	if m.encore != nil {
		return m.handleEncore(msg)
	}

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height

	case tea.ColorProfileMsg:
		m.setProfile(msg.Profile)

	case tea.EnvMsg:
		m.tmux = strings.HasPrefix(msg.Getenv("TERM"), "tmux")
		m.nested = msg.Getenv("TMUX") != "" || msg.Getenv("STY") != ""

	case flashDone:
		if int(msg) == m.flashID {
			m.flash = ""
		}

	case tea.MouseWheelMsg:
		if m.small() {
			return nil
		}

		switch msg.Button {
		case tea.MouseWheelUp:
			m.top().wheel(m, msg.X, msg.Y-m.bodyY(), -1)
		case tea.MouseWheelDown:
			m.top().wheel(m, msg.X, msg.Y-m.bodyY(), 1)
		default:
			// The app does not scroll sideways.
		}

	case tea.MouseClickMsg:
		if msg.Button == tea.MouseLeft {
			return m.clicked(msg.X, msg.Y)
		}

	case tea.PasteMsg:
		if s, ok := m.top().(*shell); ok {
			s.paste(msg.Content)
		} else if m.bar != nil {
			m.bar.set(m.bar.input + strings.Map(visitor.Printable, msg.Content))
		}

	case tea.KeyPressMsg:
		k := keyName(msg)
		s, inShell := m.top().(*shell)

		switch {
		case k == "ctrl+c" && !inShell, m.small() && (k == "q" || k == "ctrl+c"):
			return tea.Quit
		case m.small():
		case inShell:
			s.press(m, k, msg.Text)
		case m.bar != nil:
			return m.barKey(k, msg.Text)
		default:
			return m.key(k)
		}
	}

	return nil
}

// keyName gives "N" for both forms in which terminals send shift and n.
func keyName(k tea.KeyPressMsg) string {
	s := k.String()
	if l, ok := strings.CutPrefix(s, "shift+"); ok && len(l) == 1 {
		return strings.ToUpper(l)
	}

	return s
}

func (m *model) top() screen { return m.stack[len(m.stack)-1] }

// focused reports whether s takes the keys. A bar or a dialog takes them from
// the screen below it.
func (m *model) focused(s screen) bool { return m.bar == nil && m.top() == s }

func (m *model) push(s screen) {
	m.stack, m.flash = append(m.stack, s), ""
	m.layout()
}

func (m *model) pop() { m.stack, m.flash = m.stack[:len(m.stack)-1], "" }

// layout sizes every screen, so that a reader below the top one also keeps its
// place when the window changes.
func (m *model) layout() {
	if m.small() {
		return
	}

	for _, s := range m.stack {
		s.layout(m.w, m.bodyH(), m.barH())
	}
}

func (m *model) small() bool { return m.w < minWidth || m.h < minHeight }

// wide reports whether the header shows in full. A text to read gets those
// rows instead, and so does each screen that opens from it.
func (m *model) wide() bool {
	for _, s := range m.stack {
		if r, ok := s.(*reader); ok && r.kind == readKind {
			return false
		}
	}

	return m.w >= headerMinWidth && m.h >= 28
}

func (m *model) headerH() int {
	if m.wide() {
		return headerRows + 1
	}

	return 1
}

func (m *model) barH() int {
	if m.bar == nil {
		return 0
	}

	return 3
}

func (m *model) bodyY() int { return m.headerH() + m.barH() }

// footerH counts the breadcrumbs, the row of keys that a one-row header needs,
// and the row for messages that a tall window has.
func (m *model) footerH() int {
	n := 1
	if !m.wide() {
		n++
	}

	if m.tall() {
		n++
	}

	return n
}

func (m *model) tall() bool { return m.h > 30 }

func (m *model) bodyH() int { return m.h - m.bodyY() - m.footerH() }

// click registers an area of the screen that is being drawn. The first area
// that holds the pointer gets the click.
func (m *model) click(x, y, w, h int, do func() tea.Cmd) {
	m.areas = append(m.areas, area{x: x, y: y, w: w, h: h, do: do})
}

func (m *model) clicked(x, y int) tea.Cmd {
	for _, a := range m.areas {
		if x >= a.x && x < a.x+a.w && y >= a.y && y < a.y+a.h {
			m.bar = nil

			return a.do()
		}
	}

	return nil
}

func (m *model) say(format string, a ...any) tea.Cmd {
	m.flashID++
	m.flash, m.flashBad = fmt.Sprintf(format, a...), false
	id := m.flashID

	return tea.Tick(3*time.Second, func(time.Time) tea.Msg { return flashDone(id) })
}

func (m *model) complain(format string, a ...any) tea.Cmd {
	cmd := m.say(format, a...)
	m.flashBad = true

	return cmd
}

func (m *model) copyURL(u string) tea.Cmd {
	u = strings.TrimPrefix(u, mailto)

	return tea.Batch(tea.SetClipboard(u), m.say("Copied %s", content.DisplayURL(u)))
}

// open shows one of the [views], with only home behind it.
func (m *model) open(view string) tea.Cmd { return m.openFiltered(view, "") }

// table returns a table with what this session added to it.
func (m *model) table(view string) *table {
	switch view {
	case podsView:
		return podsTable(m.kube, m.site)
	case secretsView:
		return secretsTable(m.kube)
	}

	t := newTable(view, m.site, m.now)
	if view == "cv" && m.scaled {
		t.addReplica(replicaResource(m.site))
	}

	return t
}

// openFiltered shows one of the [views], the events, the pods, or the Secrets,
// with only home behind it. The filter applies to its rows.
func (m *model) openFiltered(view, filter string) tea.Cmd {
	m.stack = m.stack[:1]
	if view == views[0] {
		return nil
	}

	t := m.table(view)
	t.search(filter)
	m.push(t)

	n, noun := len(t.visible()), t.noun[1]
	if n == 1 {
		noun = t.noun[0]
	}

	return m.say("Viewing %d %s", n, noun)
}

// show opens a resource in the way that suits it.
func (m *model) show(r *resource) tea.Cmd {
	switch {
	case r.post != nil:
		m.read[r.post] = true
		m.push(postReader(m.books, r, m.profile >= colorprofile.ANSI))

	case r.project != nil, r.kind == secretKind:
		m.push(describeReader(r))
	case r.logs != nil:
		m.push(logsReader(r))
	case r.view() == "cv":
		cv := cvReader(m.books, m.site, m.now)
		m.push(cv)

		for i, h := range cv.page.heads {
			if h.Text == r.section {
				cv.goTo(i)
			}
		}

	default:
		return m.copyURL(r.url)
	}

	return nil
}

func (m *model) back() tea.Cmd {
	if s, ok := m.top().(searcher); ok && s.query() != "" {
		s.begin()
		s.search("")

		return nil
	}

	if len(m.stack) == 1 {
		return m.say("Press q to quit")
	}

	m.pop()

	return nil
}

func (m *model) key(k string) tea.Cmd {
	if v := viewOf(k); v != "" {
		return m.open(v)
	}

	if cmd, ok := m.top().key(m, k); ok {
		return cmd
	}

	switch k {
	case "q":
		return tea.Quit
	case "esc", "left", "h", "backspace":
		return m.back()
	case "?":
		return m.toggle(openHelp)
	case "ctrl+a":
		return m.toggle(openAliases)
	case ":":
		m.openBar(':')
	case "/":
		m.openBar('/')
	case "c":
		return m.copy()
	case "d":
		m.inspect(describeKind, describeReader)
	case "y":
		m.inspect(yamlKind, yamlReader)
	case "x":
		m.decode()
	case "ctrl+k":
		if m.top().resource() != nil {
			return m.attempt(deleteCommand, "")
		}
	}

	return nil
}

// viewOf is the view behind a number key.
func viewOf(k string) string {
	if len(k) == 1 && k[0] >= '0' && int(k[0]-'0') < len(views) {
		return views[k[0]-'0']
	}

	return ""
}

// The screens that open on top of any other screen.
func openHelp() screen    { return helpReader() }
func openAliases() screen { return aliasesTable() }

// reach opens a screen, or returns to it when it is on the stack. So the stack
// cannot grow without limit.
func (m *model) reach(open func() screen) {
	s := open()
	for i, x := range m.stack {
		if x.resource() == nil && x.crumb() == s.crumb() {
			m.stack, m.flash = m.stack[:i+1], ""

			return
		}
	}

	m.push(s)
}

// toggle reaches a screen, or leaves it when it is this one.
func (m *model) toggle(open func() screen) tea.Cmd {
	here := m.top()
	m.reach(open)

	if m.top() == here {
		m.pop()
	}

	return nil
}

// copy puts the YAML on the clipboard when the screen shows YAML, and the URL
// of the resource everywhere else.
func (m *model) copy() tea.Cmd {
	r, ok := m.top().(*reader)
	if ok && r.kind == yamlKind {
		styled := r.res.yaml(unfolded)
		lines := make([]string, len(styled))

		for i, l := range styled {
			lines[i] = plainText(l)
		}

		return tea.Batch(tea.SetClipboard(strings.Join(lines, "\n")+"\n"), m.say("Copied the YAML of %s", r.res.path()))
	}

	switch res := m.top().resource(); {
	case res == nil:
		return nil
	case res.url == "":
		return m.complain("%s has no URL.", res.path())
	default:
		return m.copyURL(res.url)
	}
}

// inspect describes the resource of the current screen or shows its YAML. The
// two replace each other, and the logs of a pod.
func (m *model) inspect(kind readerKind, open func(*resource) *reader) {
	res := m.top().resource()
	if res == nil {
		return
	}

	if r, ok := m.top().(*reader); ok {
		if r.kind == kind {
			return
		}

		if r.kind != readKind {
			m.pop()
		}
	}

	m.push(open(res))
}
