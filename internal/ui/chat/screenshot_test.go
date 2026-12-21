package chat

import (
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ayn2op/arikawa/v3/discord"
	"github.com/ayn2op/arikawa/v3/gateway"
	"github.com/ayn2op/discordo/internal/palette"
	"github.com/ayn2op/discordo/internal/ui/chat/guildstree"
	"github.com/ayn2op/tview"
	"github.com/ayn2op/tview/column"
	"github.com/ayn2op/tview/help"
	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/vt"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// screenshotPalette is a Tokyo Night palette in the format Noctalia writes for Luciole, and screenshotANSI the
// terminal colors that go with it.
const screenshotPalette = `[colors]
primary = "#7aa2f7"
on_primary = "#1a1b26"
secondary = "#bb9af7"
tertiary = "#9ece6a"
error = "#f7768e"
on_error = "#1a1b26"
surface = "#1a1b26"
on_surface = "#c0caf5"
on_surface_variant = "#9aa5ce"
surface_container_low = "#1f2131"
surface_container = "#24283b"
surface_container_high = "#2a2f47"
surface_container_highest = "#343a55"
outline_variant = "#3b4261"
`

var screenshotANSI = [16]uint32{
	0x15161e, 0xf7768e, 0x9ece6a, 0xe0af68, 0x7aa2f7, 0xbb9af7, 0x7dcfff, 0xa9b1d6,
	0x414868, 0xf7768e, 0x9ece6a, 0xe0af68, 0x7aa2f7, 0xbb9af7, 0x7dcfff, 0xc0caf5,
}

// TestScreenshot draws the chat with made-up servers, people and messages to the PNG file named by
// DISCORDO_SCREENSHOT, as the README shows it. Nothing reaches Discord: the state is filled by hand.
//
//	DISCORDO_SCREENSHOT=$PWD/docs/screenshot.png go test ./internal/ui/chat -run TestScreenshot
func TestScreenshot(t *testing.T) {
	out := os.Getenv("DISCORDO_SCREENSHOT")
	if out == "" {
		t.Skip("set DISCORDO_SCREENSHOT to the PNG file to write")
	}

	m := newTestModel(t)
	p, err := palette.Parse([]byte(screenshotPalette))
	if err != nil {
		t.Fatal(err)
	}
	if err := m.cfg.ApplyPalette(p); err != nil {
		t.Fatal(err)
	}

	channel := fillScreenshotState(t, m)
	cols, rows := 150, 42
	widget := column.New(m.View(), help.New(m).
		ShortKeyStyle(m.cfg.Theme.Help.ShortKeyStyle.Style).
		ShortDescStyle(m.cfg.Theme.Help.ShortDescStyle.Style).
		CompactModifiers(m.cfg.Help.CompactModifiers).
		ShortSeparator(m.cfg.Help.Separator))
	_ = channel
	if err := writeScreenshot(widget, cols, rows, out); err != nil {
		t.Fatal(err)
	}
}

// fillScreenshotState opens #general of a made-up server and returns it.
func fillScreenshotState(t *testing.T, m *Model) discord.Channel {
	t.Helper()
	me := discord.User{ID: 1, Username: "ricardo", DisplayName: "Ricardo"}
	people := []discord.User{
		{ID: 2, Username: "maya", DisplayName: "Maya"},
		{ID: 3, Username: "theo", DisplayName: "Theo"},
		{ID: 4, Username: "lena", DisplayName: "Lena"},
		{ID: 5, Username: "sam", DisplayName: "Sam"},
	}
	guild := discord.Guild{ID: 10, Name: "Noctalia", OwnerID: me.ID}
	others := []discord.Guild{
		{ID: 30, Name: "Arch Linux"}, {ID: 31, Name: "Go Gophers"}, {ID: 32, Name: "Rust"}, {ID: 33, Name: "Kitty"},
	}
	maintainers := discord.Role{ID: 50, Name: "Maintainers", Color: 0xbb9af7, Hoist: true, Position: 2}
	designers := discord.Role{ID: 51, Name: "Design", Color: 0x7dcfff, Hoist: true, Position: 1}
	everyone := discord.Role{ID: discord.RoleID(guild.ID)}

	category := discord.Channel{ID: 11, GuildID: guild.ID, Name: "Workshop", Type: discord.GuildCategory}
	general := discord.Channel{ID: 12, GuildID: guild.ID, ParentID: category.ID, Name: "general", Type: discord.GuildText,
		Topic: "Themes, templates and the shell", Position: 1}
	channels := []discord.Channel{
		category, general,
		{ID: 13, GuildID: guild.ID, ParentID: category.ID, Name: "showcase", Type: discord.GuildText, Position: 2},
		{ID: 14, GuildID: guild.ID, ParentID: category.ID, Name: "help", Type: discord.GuildText, Position: 3},
		{ID: 15, GuildID: guild.ID, ParentID: category.ID, Name: "releases", Type: discord.GuildAnnouncement, Position: 4},
		{ID: 16, GuildID: guild.ID, Name: "Voice", Type: discord.GuildCategory, Position: 5},
		{ID: 17, GuildID: guild.ID, ParentID: 16, Name: "Lounge", Type: discord.GuildVoice, Position: 6},
		{ID: 18, GuildID: guild.ID, ParentID: 16, Name: "Pairing", Type: discord.GuildVoice, Position: 7},
	}
	dms := []discord.Channel{
		{ID: 20, Type: discord.DirectMessage, DMRecipients: []discord.User{people[0]}},
		{ID: 21, Type: discord.DirectMessage, DMRecipients: []discord.User{people[2]}},
	}

	// Read states come with READY, which the state reads before anything else is set.
	m.state.State.Handler.Call(&gateway.ReadyEvent{User: me, ReadStates: []gateway.ReadState{
		{ChannelID: 13, LastMessageID: 1}, {ChannelID: 14, LastMessageID: 1, MentionCount: 2}, {ChannelID: 21, LastMessageID: 1, MentionCount: 1},
	}})
	channels[2].LastMessageID, channels[3].LastMessageID, dms[1].LastMessageID = 500, 501, 502

	errs := []error{
		m.state.MyselfSet(me, false),
		m.state.GuildSet(&guild, false),
		m.state.RoleSet(guild.ID, &everyone, false),
		m.state.RoleSet(guild.ID, &maintainers, false),
		m.state.RoleSet(guild.ID, &designers, false),
		m.state.MemberSet(guild.ID, &discord.Member{User: me, RoleIDs: []discord.RoleID{maintainers.ID}}, false),
		m.state.MemberSet(guild.ID, &discord.Member{User: people[0], RoleIDs: []discord.RoleID{designers.ID}}, false),
		m.state.MemberSet(guild.ID, &discord.Member{User: people[1], RoleIDs: []discord.RoleID{maintainers.ID}}, false),
		m.state.MemberSet(guild.ID, &discord.Member{User: people[2]}, false),
		m.state.MemberSet(guild.ID, &discord.Member{User: people[3]}, false),
	}
	for i := range others {
		errs = append(errs, m.state.GuildSet(&others[i], false), m.state.RoleSet(others[i].ID, &discord.Role{ID: discord.RoleID(others[i].ID)}, false))
	}
	for i := range channels {
		errs = append(errs, m.state.ChannelSet(&channels[i], false))
	}
	for i := range dms {
		errs = append(errs, m.state.ChannelSet(&dms[i], false))
	}
	for _, presence := range []discord.Presence{
		{User: me, Status: discord.OnlineStatus},
		{User: people[0], Status: discord.OnlineStatus},
		{User: people[1], Status: discord.IdleStatus},
		{User: people[2], Status: discord.DoNotDisturbStatus},
	} {
		errs = append(errs, m.state.PresenceSet(guild.ID, &presence, false), m.state.PresenceSet(discord.NullGuildID, &presence, false))
	}
	if err := errors.Join(errs...); err != nil {
		t.Fatal(err)
	}

	guilds := []gateway.GuildCreateEvent{{Guild: guild}}
	for _, g := range others {
		guilds = append(guilds, gateway.GuildCreateEvent{Guild: g})
	}
	m.loadGuildsTree(&gateway.ReadyEvent{Guilds: guilds})

	// The messages are from today and yesterday, whenever the screenshot is drawn, so the day lines read Today and Yesterday.
	now := time.Now()
	base := time.Date(now.Year(), now.Month(), now.Day(), 9, 41, 0, 0, time.Local)
	at := func(minutes int) discord.Timestamp {
		return discord.NewTimestamp(base.Add(time.Duration(minutes) * time.Minute))
	}
	id := func(n int) discord.MessageID { return discord.MessageID(1_000 + n) }
	message := func(n, minutes int, author discord.User, content string) discord.Message {
		return discord.Message{ID: id(n), ChannelID: general.ID, GuildID: guild.ID, Author: author, Content: content, Timestamp: at(minutes)}
	}

	yesterday := message(1, -24*60, people[1], "Pushed the new Luciole template, it writes `[colors]` for every app now.")
	first := message(2, 0, people[0], "Morning! The terminal apps all pick up the wallpaper colors now!")
	second := message(3, 1, people[0], "Discordo was the last one still in boxes.")
	reply := message(4, 3, me, "It follows `luciole/colors.toml` live now, no restart needed. Try switching the wallpaper.")
	reply.Type = discord.InlinedReplyMessage
	reply.ReferencedMessage = &second
	reply.Reactions = []discord.Reaction{
		{Count: 3, Emoji: discord.Emoji{Name: "♥"}, Me: true},
		{Count: 1, Emoji: discord.Emoji{Name: "★"}},
	}
	mention := message(5, 6, people[2], "<@1> can you share the screenshot for the README? **Square corners** look great.")
	mention.Mentions = []discord.GuildUser{{User: me}}
	link := message(6, 7, people[3], "Release notes are up:")
	link.Embeds = []discord.Embed{{
		Title:       "Noctalia 5.2 released",
		Description: "Faster template rendering and a new Luciole palette.",
		Color:       0x7aa2f7,
		Provider:    &discord.EmbedProvider{Name: "Codeberg"},
	}}
	file := message(7, 9, people[1], "Here is the palette I tested with")
	file.Attachments = []discord.Attachment{{ID: 1, Filename: "tokyo-night.toml", Size: 1843, URL: "https://cdn.example/tokyo-night.toml"}}

	messages := []discord.Message{file, link, mention, reply, second, first, yesterday}
	for i := range messages {
		if err := m.state.MessageSet(&messages[i], false); err != nil {
			t.Fatal(err)
		}
	}

	m.updatePane(paneGuildsTree, guildstree.NavigateMsg{ChannelID: general.ID})
	*m, _ = m.Update(guildstree.ChannelLoadedMsg{Channel: general, Messages: messages, LastRead: id(4)})
	m.setFocus(paneComposer)
	m.addTyper(people[1].ID)
	m.syncPanes()
	return general
}

// writeScreenshot draws widget on a terminal of cols by rows cells and saves it as a PNG image at path.
func writeScreenshot(widget tview.Widget, cols, rows int, path string) error {
	term := vt.NewMockTerm(vt.MockOptSize{X: vt.Col(cols), Y: vt.Row(rows)}, vt.MockOptColors(1<<24))
	screen, err := tcell.NewTerminfoScreenFromTty(term)
	if err != nil {
		return err
	}
	if err := screen.Init(); err != nil {
		return err
	}
	defer screen.Fini()
	widget.Draw(screen, tview.Rectangle{Width: cols, Height: rows})

	faces, err := screenshotFaces()
	if err != nil {
		return err
	}
	metrics := faces[0].Metrics()
	advance, _ := faces[0].GlyphAdvance('M')
	cellW, cellH := advance.Ceil(), (metrics.Ascent+metrics.Descent).Ceil()+3
	pad := 12
	img := image.NewRGBA(image.Rect(0, 0, cols*cellW+2*pad, rows*cellH+2*pad))
	p, _ := palette.Parse([]byte(screenshotPalette))
	defaultBG, defaultFG := rgba(p.Surface), rgba(p.OnSurface)
	draw.Draw(img, img.Bounds(), &image.Uniform{defaultBG}, image.Point{}, draw.Src)

	resolve := func(c tcell.Color, fallback color.RGBA) color.RGBA {
		switch {
		case c == tcell.ColorDefault || !c.Valid():
			return fallback
		case c.IsRGB():
			return rgba(uint32(c.Hex()))
		case c >= tcell.ColorBlack && c <= tcell.ColorWhite:
			return rgba(screenshotANSI[c-tcell.ColorBlack])
		}
		return rgba(uint32(c.Hex()))
	}

	for y := range rows {
		for x := 0; x < cols; x++ {
			str, style, width := screen.Get(x, y)
			width = max(width, 1)
			fg, bg := resolve(style.GetForeground(), defaultFG), resolve(style.GetBackground(), defaultBG)
			attrs := style.GetAttributes()
			if attrs&tcell.AttrReverse != 0 {
				fg, bg = bg, fg
			}
			if attrs&tcell.AttrDim != 0 {
				fg = mixRGBA(fg, bg, 0.45)
			}
			cell := image.Rect(pad+x*cellW, pad+y*cellH, pad+(x+width)*cellW, pad+(y+1)*cellH)
			draw.Draw(img, cell, &image.Uniform{bg}, image.Point{}, draw.Src)
			if !drawBlock(img, cell, str, fg, bg) && str != "" && str != " " {
				face := faces[0]
				if attrs&tcell.AttrBold != 0 {
					face = faces[1]
				}
				drawGlyphs(img, faces, face, cell, metrics.Ascent, str, fg)
			}
			if style.GetUnderlineStyle() != tcell.UnderlineStyleNone {
				draw.Draw(img, image.Rect(cell.Min.X, cell.Max.Y-3, cell.Max.X, cell.Max.Y-2), &image.Uniform{fg}, image.Point{}, draw.Src)
			}
			x += width - 1
		}
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close() //nolint:errcheck
	return png.Encode(f, img)
}

// screenshotFaces returns the regular and bold monospace faces, then fallbacks for symbols they lack.
func screenshotFaces() ([]font.Face, error) {
	dir := os.Getenv("DISCORDO_SCREENSHOT_FONTS")
	if dir == "" {
		dir = "/usr/share/fonts/truetype/dejavu"
	}
	var faces []font.Face
	for _, name := range []string{"DejaVuSansMono.ttf", "DejaVuSansMono-Bold.ttf", "DejaVuSans.ttf"} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return nil, err
		}
		f, err := opentype.Parse(data)
		if err != nil {
			return nil, err
		}
		face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: 13, DPI: 96, Hinting: font.HintingFull})
		if err != nil {
			return nil, err
		}
		faces = append(faces, face)
	}
	return faces, nil
}

func drawGlyphs(img *image.RGBA, faces []font.Face, face font.Face, cell image.Rectangle, ascent fixed.Int26_6, str string, fg color.RGBA) {
	dot := fixed.P(cell.Min.X, cell.Min.Y+1).Add(fixed.Point26_6{Y: ascent})
	for _, r := range str {
		chosen := face
		if _, ok := face.GlyphAdvance(r); !ok {
			for _, fallback := range faces {
				if _, ok := fallback.GlyphAdvance(r); ok {
					chosen = fallback
					break
				}
			}
		}
		drawer := font.Drawer{Dst: img, Src: &image.Uniform{fg}, Face: chosen, Dot: dot}
		drawer.DrawString(string(r))
	}
}

// drawBlock draws the block and powerline glyphs the interface uses as shapes, as fonts leave gaps between them.
func drawBlock(img *image.RGBA, cell image.Rectangle, str string, fg, bg color.RGBA) bool {
	w, h := cell.Dx(), cell.Dy()
	fill := func(r image.Rectangle) { draw.Draw(img, r.Add(cell.Min), &image.Uniform{fg}, image.Point{}, draw.Src) }
	switch str {
	case "█":
		fill(image.Rect(0, 0, w, h))
	case "▀":
		fill(image.Rect(0, 0, w, h/2))
	case "▄":
		fill(image.Rect(0, h/2, w, h))
	case "▌":
		fill(image.Rect(0, 0, w/2, h))
	case "▐":
		fill(image.Rect(w/2, 0, w, h))
	case "▎":
		fill(image.Rect(0, 0, w/4, h))
	case "▏":
		fill(image.Rect(0, 0, max(w/8, 1), h))
	case "\ue0b6", "\ue0b4":
		// Half discs: the rounded ends of a pill.
		r := float64(h) / 2
		for y := range h {
			for x := range w {
				dx := float64(x) + 0.5
				if str == "\ue0b6" {
					dx = float64(w) - dx
				}
				dy := float64(y) + 0.5 - r
				if dx*dx+dy*dy <= r*r {
					img.Set(cell.Min.X+x, cell.Min.Y+y, fg)
				}
			}
		}
	default:
		return drawLines(img, cell, str, fg)
	}
	return true
}

// boxLines maps the box-drawing glyphs to the sides they reach: up, down, left, right, and whether they are heavy.
var boxLines = map[string][5]bool{
	"─": {false, false, true, true, false}, "━": {false, false, true, true, true},
	"│": {true, true, false, false, false}, "┃": {true, true, false, false, true},
	"┌": {false, true, false, true, false}, "┐": {false, true, true, false, false},
	"└": {true, false, false, true, false}, "┘": {true, false, true, false, false},
	"╭": {false, true, false, true, false}, "╮": {false, true, true, false, false},
	"╰": {true, false, false, true, false}, "╯": {true, false, true, false, false},
	"├": {true, true, false, true, false}, "┤": {true, true, true, false, false},
	"┬": {false, true, true, true, false}, "┴": {true, false, true, true, false},
	"┼": {true, true, true, true, false},
}

func drawLines(img *image.RGBA, cell image.Rectangle, str string, fg color.RGBA) bool {
	sides, ok := boxLines[str]
	if !ok {
		return false
	}
	w, h := cell.Dx(), cell.Dy()
	t := 1
	if sides[4] {
		t = 2
	}
	cx, cy := w/2, h/2
	fill := func(r image.Rectangle) { draw.Draw(img, r.Add(cell.Min), &image.Uniform{fg}, image.Point{}, draw.Src) }
	if sides[0] {
		fill(image.Rect(cx, 0, cx+t, cy+t))
	}
	if sides[1] {
		fill(image.Rect(cx, cy, cx+t, h))
	}
	if sides[2] {
		fill(image.Rect(0, cy, cx+t, cy+t))
	}
	if sides[3] {
		fill(image.Rect(cx, cy, w, cy+t))
	}
	return true
}

func rgba(rgb uint32) color.RGBA {
	return color.RGBA{R: uint8(rgb >> 16), G: uint8(rgb >> 8), B: uint8(rgb), A: 0xFF}
}

func mixRGBA(a, b color.RGBA, t float64) color.RGBA {
	m := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t) }
	return color.RGBA{m(a.R, b.R), m(a.G, b.G), m(a.B, b.B), 0xFF}
}
