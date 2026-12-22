package config

import (
	"fmt"
	"os"

	"github.com/BurntSushi/toml"
	"github.com/ayn2op/discordo/internal/palette"
	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

// paletteTheme returns the default theme drawn with the colors of p rather than the terminal's ANSI colors.
func paletteTheme(p *palette.Palette) ThemeConfig {
	c := palette.Color
	var (
		plain   = tcell.StyleDefault
		fg      = plain.Foreground(c(p.OnSurface))
		muted   = plain.Foreground(c(p.OnSurfaceVariant))
		line    = plain.Foreground(c(p.OutlineVariant))
		primary = plain.Foreground(c(p.Primary))
		tree    = TreeThemeConfig{
			GraphicsColor: c(p.OutlineVariant).CSS(),
			OnlineStyle:   Style{plain.Foreground(c(p.Tertiary))},
			IdleStyle:     Style{plain.Foreground(color.Yellow)},
			DNDStyle:      Style{plain.Foreground(c(p.Error))},
			OfflineStyle:  Style{muted},
		}
		cursor = Style{plain.Background(c(p.SurfaceContainerHighest)).Foreground(c(p.OnSurface))}
	)

	return ThemeConfig{
		Title:     StyleThemeConfig{Style{fg.Bold(true)}, Style{primary.Bold(true)}},
		Footer:    StyleThemeConfig{Style{muted}, Style{muted}},
		Border:    StyleThemeConfig{Style{line}, Style{primary}},
		Separator: Style{line},
		Composer: StyleThemeConfig{
			Style{fg.Background(c(p.SurfaceContainer))},
			Style{fg.Background(c(p.SurfaceContainerHigh))},
		},
		GuildsTree: GuildsTreeThemeConfig{
			TreeThemeConfig:   tree,
			ChannelStyle:      Style{muted},
			CategoryStyle:     Style{muted.Bold(true)},
			DirectStyle:       Style{muted},
			ActiveStyle:       Style{plain.Foreground(c(p.OnPrimaryContainer)).Background(c(p.PrimaryContainer)).Bold(true)},
			SelectedStyle:     cursor,
			UnreadStyle:       Style{fg.Bold(true)},
			UnreadMarkerStyle: Style{plain.Foreground(c(p.Tertiary)).Bold(true)},
			MentionBadgeStyle: Style{plain.Foreground(c(p.OnError)).Background(c(p.Error)).Bold(true)},
			RailActiveStyle:   Style{plain.Background(c(p.SurfaceContainerHighest))},
			RailCursorStyle:   Style{plain.Background(c(p.PrimaryContainer))},
			RailStyle:         Style{plain.Background(c(p.SurfaceContainerLow))},
			RailDMIconStyle:   Style{primary},
			SpeakingStyle:     Style{plain.Foreground(c(p.Tertiary))},
			VoiceLimitStyle:   Style{muted},
		},
		MembersTree: tree,
		ScrollBar:   ScrollBarThemeConfig{TrackStyle: Style{line}, ThumbStyle: Style{muted}},
		MessagesList: MessagesListThemeConfig{
			AuthorStyle:          Style{fg},
			MentionStyle:         Style{plain.Foreground(c(p.OnPrimaryContainer)).Background(c(p.PrimaryContainer))},
			EmojiStyle:           Style{plain.Foreground(c(p.Tertiary))},
			URLStyle:             Style{primary.Underline(true)},
			AttachmentStyle:      Style{plain.Foreground(c(p.Secondary))},
			ReactionStyle:        Style{fg.Background(c(p.SurfaceContainerHigh))},
			OwnReactionStyle:     Style{plain.Foreground(c(p.OnPrimaryContainer)).Background(c(p.PrimaryContainer)).Bold(true)},
			MessageStyle:         Style{fg},
			DateStyle:            Style{muted.Background(c(p.SurfaceContainerLow))},
			SelectedMessageStyle: Style{plain.Background(c(p.SurfaceContainerHigh))},
			TimestampStyle:       Style{muted},
			ReplyStyle:           Style{muted},
			SystemStyle:          Style{muted.Italic(true)},
			MentionedStyle:       Style{primary.Background(c(palette.Mix(p.Surface, p.Primary, 0.12)))},
			UnreadSeparatorStyle: Style{plain.Foreground(c(p.Error))},
			CodeStyle:            Style{fg.Background(c(p.SurfaceContainerHigh))},
			Embeds: MessagesListEmbedsThemeConfig{
				Style:            Style{plain.Background(c(p.SurfaceContainerLow))},
				ProviderStyle:    Style{muted},
				AuthorStyle:      Style{fg.Bold(true)},
				TitleStyle:       Style{primary.Bold(true)},
				DescriptionStyle: Style{fg},
				FieldNameStyle:   Style{fg.Bold(true)},
				FieldValueStyle:  Style{fg},
				FooterStyle:      Style{muted},
				URLStyle:         Style{primary.Underline(true)},
			},
		},
		Autocomplete: AutocompleteThemeConfig{SelectedStyle: cursor},
		Dialog: DialogThemeConfig{
			Style:           Style{fg.Background(c(p.SurfaceContainer))},
			BackgroundStyle: Style{plain.Dim(true)},
		},
		Help: HelpThemeConfig{
			ShortKeyStyle:  Style{primary.Bold(true)},
			ShortDescStyle: Style{muted},
			FullKeyStyle:   Style{primary.Bold(true)},
			FullDescStyle:  Style{muted},
		},
	}
}

// ApplyPalette sets the theme to the default one for p, or to the ANSI one if p is nil, with the theme of the
// configuration file over it, so styles set there keep winning while the palette changes.
func (cfg *Config) ApplyPalette(p *palette.Palette) error {
	theme := defaultTheme()
	if p != nil {
		theme = paletteTheme(p)
	}

	if cfg.path != "" {
		data, err := os.ReadFile(cfg.path)
		switch {
		case os.IsNotExist(err):
		case err != nil:
			return fmt.Errorf("failed to read config file: %w", err)
		default:
			file := struct {
				Theme *ThemeConfig `toml:"theme"`
			}{&theme}
			if _, err := toml.Decode(string(data), &file); err != nil {
				return fmt.Errorf("failed to decode config: %w", err)
			}
		}
	}

	cfg.Theme = theme
	cfg.Palette = p
	return nil
}
