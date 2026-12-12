package desktop

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log/slog"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/introspect"
	"github.com/godbus/dbus/v5/prop"
)

const (
	itemInterface = "org.kde.StatusNotifierItem"
	itemPath      = dbus.ObjectPath("/StatusNotifierItem")
	menuInterface = "com.canonical.dbusmenu"
	menuPath      = dbus.ObjectPath("/MenuBar")
	watcher       = "org.kde.StatusNotifierWatcher"
)

//go:embed tray.png
var trayPNG []byte

type pixmap struct {
	Width, Height int32
	ARGB          []byte
}

type tooltip struct {
	IconName           string
	Icon               []pixmap
	Title, Description string
}

func trayPixmap(badged bool) []pixmap {
	src, err := png.Decode(bytes.NewReader(trayPNG))
	if err != nil {
		return nil
	}
	img := image.NewNRGBA(src.Bounds())
	draw.Draw(img, img.Bounds(), src, src.Bounds().Min, draw.Src)
	if badged {
		for y := range 13 {
			for x := 19; x < 32; x++ {
				radius := (x-25)*(x-25) + (y-6)*(y-6)
				switch {
				case radius <= 16:
					img.SetNRGBA(x, y, color.NRGBA{R: 158, G: 206, B: 106, A: 255})
				case radius <= 36:
					img.SetNRGBA(x, y, color.NRGBA{R: 21, G: 19, B: 53, A: 255})
				}
			}
		}
	}
	argb := make([]byte, 0, len(img.Pix))
	for i := 0; i < len(img.Pix); i += 4 {
		argb = append(argb, img.Pix[i+3], img.Pix[i], img.Pix[i+1], img.Pix[i+2])
	}
	return []pixmap{{int32(img.Bounds().Dx()), int32(img.Bounds().Dy()), argb}}
}

type tray struct {
	paths paths
	s     *Session
}

func (t tray) Activate(_, _ int32) *dbus.Error {
	if err := t.paths.show(true); err != nil {
		return dbus.MakeFailedError(err)
	}
	return nil
}

func (t tray) SecondaryActivate(x, y int32) *dbus.Error { return t.Activate(x, y) }
func (tray) ContextMenu(_, _ int32) *dbus.Error         { return nil }

func (t tray) Quit() *dbus.Error {
	t.s.send(Quit)
	return nil
}

type menuLayout struct {
	ID         int32
	Properties map[string]dbus.Variant
	Children   []dbus.Variant
}

type menuProps struct {
	ID         int32
	Properties map[string]dbus.Variant
}

type trayMenu struct{ tray }

func menuProperties(id int32) map[string]dbus.Variant {
	switch id {
	case 0:
		return map[string]dbus.Variant{"children-display": dbus.MakeVariant("submenu")}
	case 1:
		return map[string]dbus.Variant{"label": dbus.MakeVariant("Open Discordo")}
	case 2:
		return map[string]dbus.Variant{"label": dbus.MakeVariant("Quit")}
	}
	return map[string]dbus.Variant{}
}

func (trayMenu) GetLayout(id, depth int32, _ []string) (uint32, menuLayout, *dbus.Error) {
	layout := menuLayout{ID: id, Properties: menuProperties(id)}
	if id == 0 && depth != 0 {
		for _, child := range []int32{1, 2} {
			layout.Children = append(layout.Children, dbus.MakeVariant(menuLayout{ID: child, Properties: menuProperties(child)}))
		}
	}
	return 1, layout, nil
}

func (trayMenu) GetGroupProperties(ids []int32, _ []string) ([]menuProps, *dbus.Error) {
	var properties []menuProps
	for _, id := range ids {
		properties = append(properties, menuProps{id, menuProperties(id)})
	}
	return properties, nil
}

func (trayMenu) AboutToShow(_ int32) (bool, *dbus.Error) { return false, nil }

func (m trayMenu) Event(id int32, event string, _ dbus.Variant, _ uint32) *dbus.Error {
	if event == "clicked" {
		switch id {
		case 1:
			if err := m.paths.show(false); err != nil {
				return dbus.MakeFailedError(err)
			}
		case 2:
			return m.Quit()
		}
	}
	return nil
}

func quitSession() error {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return err
	}
	defer conn.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return conn.Object(AppID, itemPath).CallWithContext(ctx, AppID+".Quit", 0).Err
}

func (s *Session) serveTray(p paths) {
	if err := s.runTray(p); err != nil {
		slog.Warn("Discordo tray unavailable", "err", err)
	}
}

func (s *Session) runTray(p paths) error {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return err
	}
	defer conn.Close()
	t := tray{p, s}
	menu := trayMenu{t}
	for _, object := range []struct {
		value any
		path  dbus.ObjectPath
		iface string
	}{{t, itemPath, itemInterface}, {t, itemPath, AppID}, {menu, menuPath, menuInterface}} {
		if err := conn.Export(object.value, object.path, object.iface); err != nil {
			return err
		}
	}
	normal, badged := trayPixmap(false), trayPixmap(true)
	properties, err := prop.Export(conn, itemPath, map[string]map[string]*prop.Prop{
		itemInterface: {
			"Category":            {Value: "Communications"},
			"Id":                  {Value: AppID},
			"Title":               {Value: "Discordo"},
			"Status":              {Value: "Active", Emit: prop.EmitTrue},
			"IconName":            {Value: ""},
			"IconPixmap":          {Value: normal, Emit: prop.EmitTrue},
			"AttentionIconName":   {Value: ""},
			"AttentionIconPixmap": {Value: badged},
			"ItemIsMenu":          {Value: false},
			"Menu":                {Value: menuPath},
			"ToolTip":             {Value: tooltip{Title: "Discordo"}, Emit: prop.EmitTrue},
		},
	})
	if err != nil {
		return err
	}
	menuProperties, err := prop.Export(conn, menuPath, map[string]map[string]*prop.Prop{
		menuInterface: {"Version": {Value: uint32(3)}, "Status": {Value: "normal"}},
	})
	if err != nil {
		return err
	}
	for _, node := range []introspect.Node{
		{Name: string(itemPath), Interfaces: []introspect.Interface{
			introspect.IntrospectData, prop.IntrospectData,
			{Name: itemInterface, Methods: introspect.Methods(t), Properties: properties.Introspection(itemInterface)},
			{Name: AppID, Methods: introspect.Methods(t)},
		}},
		{Name: string(menuPath), Interfaces: []introspect.Interface{
			introspect.IntrospectData, prop.IntrospectData,
			{Name: menuInterface, Methods: introspect.Methods(menu), Properties: menuProperties.Introspection(menuInterface)},
		}},
	} {
		if err := conn.Export(introspect.NewIntrospectable(&node), dbus.ObjectPath(node.Name), introspect.IntrospectData.Name); err != nil {
			return err
		}
	}
	if _, err := conn.RequestName(AppID, dbus.NameFlagDoNotQueue); err != nil {
		return err
	}

	signals := make(chan *dbus.Signal, 4)
	conn.Signal(signals)
	if err := conn.AddMatchSignal(
		dbus.WithMatchSender("org.freedesktop.DBus"),
		dbus.WithMatchInterface("org.freedesktop.DBus"),
		dbus.WithMatchMember("NameOwnerChanged"),
		dbus.WithMatchArg(0, watcher),
	); err != nil {
		return err
	}
	register := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		conn.Object(watcher, "/StatusNotifierWatcher").
			CallWithContext(ctx, watcher+".RegisterStatusNotifierItem", 0, AppID)
	}
	register()

	publish := func() {
		count := s.unread.Load()
		status, icons, label := "Active", normal, "Discordo"
		if count > 0 {
			status, icons = "NeedsAttention", badged
			label = "Discordo · 1 unread conversation"
			if count > 1 {
				label = fmt.Sprintf("Discordo · %d unread conversations", count)
			}
		}
		properties.SetMust(itemInterface, "IconPixmap", icons)
		properties.SetMust(itemInterface, "ToolTip", tooltip{Title: label})
		properties.SetMust(itemInterface, "Status", status)
		conn.Emit(itemPath, itemInterface+".NewStatus", status)
		conn.Emit(itemPath, itemInterface+".NewIcon")
		conn.Emit(itemPath, itemInterface+".NewToolTip")
	}
	for {
		select {
		case <-s.done:
			return nil
		case <-conn.Context().Done():
			return conn.Context().Err()
		case signal := <-signals:
			if signal != nil && len(signal.Body) == 3 && signal.Body[2] != "" {
				register()
			}
		case <-s.update:
			publish()
		}
	}
}
