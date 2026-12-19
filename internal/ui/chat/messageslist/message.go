package messageslist

import (
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/ayn2op/arikawa/v3/discord"
	md "github.com/ayn2op/arikawa/v3/markdown"
	"github.com/ayn2op/arikawa/v3/state"
	"github.com/ayn2op/discordo/internal/markdown"
	"github.com/ayn2op/discordo/internal/ui/emojis"
	"github.com/ayn2op/tview"
	"github.com/ayn2op/tview/layout"
	"github.com/ayn2op/tview/row"
	"github.com/ayn2op/tview/text"
	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
	"github.com/yuin/goldmark/v2/ast"
)

func (m Model) blocked(user discord.User) bool {
	return m.cfg.HideBlockedUsers && m.state.UserIsBlocked(user.ID)
}

// messageText returns spans as text that fills its width, keeping its wrapped lines until the width changes, as the list measures every message when it draws.
func messageText(spans []text.Span) tview.Widget {
	return text.Rich(spans...).Width(layout.Fill).Wrapping(text.WrappingWordOrGlyph).Paragraph(new(text.Paragraph))
}

func (m Model) renderMessage(message discord.Message, root ast.Node, baseStyle tview.Style, grouped bool) []text.Span {
	builder := new(markdown.Builder)
	m.writeMessage(builder, message, root, baseStyle, grouped)
	// Without a header or content, the message starts with the line break that attachments and embeds start below.
	return trimLeadingLineBreaks(builder.Finish())
}

// trimLeadingLineBreaks returns spans without the line breaks they start with.
func trimLeadingLineBreaks(spans []text.Span) []text.Span {
	for len(spans) > 0 {
		if spans[0].Text = strings.TrimLeft(spans[0].Text, "\n"); spans[0].Text != "" {
			break
		}
		spans = spans[1:]
	}
	return spans
}

func (m Model) writeMessage(builder *markdown.Builder, message discord.Message, root ast.Node, baseStyle tview.Style, grouped bool) {
	if m.blocked(message.Author) {
		builder.Write("Blocked message", baseStyle.Foreground(color.Red).Bold(true))
		return
	}

	switch message.Type {
	case discord.DefaultMessage:
		if message.Reference != nil && message.Reference.Type == discord.MessageReferenceTypeForward {
			m.drawForwardedMessage(builder, message, baseStyle, grouped)
		} else {
			m.drawDefaultMessage(builder, message, root, baseStyle, grouped)
		}
	case discord.GuildMemberJoinMessage:
		m.drawSystemMessage(builder, message, "→", "joined the server.")
	case discord.CallMessage:
		label := "Call started"
		if message.Call.EndedTimestamp != nil {
			label = "Call ended"
		}
		style := tview.MergeStyle(baseStyle, m.cfg.Theme.MessagesList.SystemStyle.Style)
		builder.Write("☏ "+label+" · ", style)
		m.drawAuthor(builder, message, style)
		m.writeSystemTime(builder, message, style)
	case discord.InlinedReplyMessage:
		m.drawDefaultMessage(builder, message, root, baseStyle, false)
	case discord.ChannelPinnedMessage:
		m.drawSystemMessage(builder, message, "⚑", "pinned a message to this channel.")
	default:
		m.drawLayout(builder, message, baseStyle, false, nil)
	}
}

// reactionsView returns the reactions wrapped to the width of the message, with the image of each custom emoji that has one before its name, or nil if there are none.
func (m Model) reactionsView(reactions []discord.Reaction) tview.Widget {
	if len(reactions) == 0 {
		return nil
	}

	theme, cfg := m.cfg.Theme.MessagesList, m.cfg.UI.MessagesList.Reactions
	separatorStyle := theme.MessageStyle.Style
	chips := make([]tview.Widget, len(reactions))
	for index, reaction := range reactions {
		style := theme.ReactionStyle.Style
		if reaction.Me {
			style = theme.OwnReactionStyle.Style
		}

		style = tview.MergeStyle(theme.MessageStyle.Style, style)
		// A reaction with a background of its own is a chip, with a cell of it on either side.
		pad := ""
		if style.GetBackground() != tcell.ColorDefault {
			pad = " "
		}

		emoji, hasImage := m.images[emojis.URLFromID(reaction.Emoji.ID)]
		spans := []text.Span{{Text: m.reactionLabel(reaction, hasImage) + pad, Style: style}}
		// Each reaction but the last ends with the separator, so a line never starts with one.
		if index < len(reactions)-1 {
			spans = append(spans, text.Span{Text: cfg.Separator, Style: separatorStyle})
		}

		var chip tview.Widget = text.Rich(spans...)
		if hasImage {
			chip = row.New(emoji, chip).Spacing(1).Width(layout.Shrink).Height(layout.Shrink)
		}
		if pad != "" {
			chip = row.New(text.New(pad).Style(style), chip).Width(layout.Shrink).Height(layout.Shrink)
		}
		chips[index] = chip
	}

	return row.New(chips...).Height(layout.Shrink).Wrap()
}

// reactionLabel returns the count of reaction, after the name of its emoji unless its image is shown alone.
func (m Model) reactionLabel(reaction discord.Reaction, hasImage bool) string {
	cfg := m.cfg.UI.MessagesList.Reactions
	label := strconv.Itoa(reaction.Count)
	if hasImage && !cfg.ShowEmojiName {
		return label
	}

	name := reaction.Emoji.Name
	if reaction.Emoji.IsCustom() {
		name = cfg.Name(name)
	}

	return name + " " + label
}

func (m Model) formatTimestamp(timestamp discord.Timestamp) string {
	return timestamp.Time().In(time.Local).Format(m.cfg.Timestamps.Format)
}

const editedIndicator = "(edited)"

// drawLayout draws the header of message, unless it is grouped, and its content.
func (m Model) drawLayout(builder *markdown.Builder, message discord.Message, baseStyle tview.Style, grouped bool, content func()) {
	if m.cfg.UI.MessagesList.Compact {
		m.drawCompact(builder, message, baseStyle, grouped, content)
		return
	}

	m.drawCozy(builder, message, baseStyle, grouped, content)
}

// timestampStyle returns the style of timestamps and "(edited)" over baseStyle.
func (m Model) timestampStyle(baseStyle tview.Style) tview.Style {
	return tview.MergeStyle(baseStyle, m.cfg.Theme.MessagesList.TimestampStyle.Style)
}

func (m Model) drawCompact(builder *markdown.Builder, message discord.Message, baseStyle tview.Style, grouped bool, content func()) {
	dimStyle := m.timestampStyle(baseStyle)
	if m.cfg.Timestamps.Enabled {
		builder.Write(m.formatTimestamp(message.Timestamp), dimStyle)
		builder.Write(" ", baseStyle)
	}

	if !grouped {
		m.drawAuthor(builder, message, baseStyle)
		if content != nil {
			builder.Write(" ", baseStyle)
		}
	}
	if content != nil {
		content()
	}

	if message.EditedTimestamp.IsValid() {
		builder.Write(" ", baseStyle)
		builder.Write(editedIndicator, dimStyle)
	}
}

func (m Model) drawCozy(builder *markdown.Builder, message discord.Message, baseStyle tview.Style, grouped bool, content func()) {
	dimStyle := m.timestampStyle(baseStyle)
	if grouped {
		if content != nil {
			content()
		}
		if message.EditedTimestamp.IsValid() {
			builder.Write(" ", baseStyle)
			builder.Write(editedIndicator, dimStyle)
		}
		return
	}

	m.drawAuthor(builder, message, baseStyle)
	if m.cfg.Timestamps.Enabled {
		builder.Write(" ", baseStyle)
		builder.Write(m.formatTimestamp(message.Timestamp), dimStyle)
	}

	if message.EditedTimestamp.IsValid() {
		builder.Write(" ", baseStyle)
		builder.Write(editedIndicator, dimStyle)
	}

	if content != nil {
		builder.NewLine()
		content()
	}
}

func (m Model) drawAuthor(builder *markdown.Builder, message discord.Message, baseStyle tview.Style) {
	builder.Write(m.authorName(message), m.authorStyle(message, baseStyle))
}

// authorName returns the name of the author of message: their nickname in the guild, or else their display name.
func (m Model) authorName(message discord.Message) string {
	if member := m.memberForMessage(message); member != nil && member.Nick != "" {
		return member.Nick
	}
	return message.Author.DisplayOrUsername()
}

// authorStyle returns the style of the name of the author of message, in the color of their highest colored role.
func (m Model) authorStyle(message discord.Message, baseStyle tview.Style) tview.Style {
	style := tview.MergeStyle(baseStyle, m.cfg.Theme.MessagesList.AuthorStyle.Style).Bold(true)
	if member := m.memberForMessage(message); member != nil {
		color, ok := state.MemberColor(member, func(id discord.RoleID) *discord.Role {
			role, _ := m.state.Cabinet.Role(message.GuildID, id)
			return role
		})
		if ok {
			style = style.Foreground(tcell.NewHexColor(int32(color)))
		}
	}
	return style
}

func (m Model) memberForMessage(message discord.Message) *discord.Member {
	// Webhooks do not have nicknames or roles.
	if !message.GuildID.IsValid() || message.WebhookID.IsValid() {
		return nil
	}

	member, err := m.state.Cabinet.Member(message.GuildID, message.Author.ID)
	if err != nil {
		slog.Error("failed to get member from state", "guild_id", message.GuildID, "member_id", message.Author.ID, "err", err)
		return nil
	}
	return member
}

// drawContent renders the message body. root is its parsed content, or nil to parse it here.
func (m Model) drawContent(builder *markdown.Builder, message discord.Message, root ast.Node, baseStyle tview.Style) {
	if root == nil && m.cfg.Markdown.Enabled {
		root = m.parse(message)
	}

	content := m.renderContent(message, root, baseStyle, false)
	if m.cfg.Markdown.Enabled {
		startsWithCodeBlock := false
		if first := root.FirstChild(); first != nil {
			_, startsWithCodeBlock = first.(*ast.CodeBlock)
		}

		// Keep code blocks visually separate from "timestamp + author".
		if startsWithCodeBlock && !builder.LineEmpty() {
			builder.NewLine()
		}

		content = trimLeadingLineBreaks(content)
	}
	builder.WriteSpans(content...)
}

// root is the parsed content of message, or nil to parse it here.
func (m Model) renderContent(message discord.Message, root ast.Node, baseStyle tview.Style, forceMarkdown bool) []text.Span {
	// Keep one rendering path for both normal messages and embed fragments so we preserve mention/link parsing behavior consistently across both.
	if forceMarkdown || m.cfg.Markdown.Enabled {
		if root == nil {
			root = m.parse(message)
		}

		return m.renderer.RenderText([]byte(message.Content), root, baseStyle, m.emojiLine)
	}

	builder := new(markdown.Builder)
	builder.Write(message.Content, baseStyle)
	return builder.Finish()
}

func (m Model) drawSnapshotContent(builder *markdown.Builder, parent discord.Message, snapshot discord.MessageSnapshotMessage, baseStyle tview.Style) {
	// Convert discord.MessageSnapshotMessage to discord.Message with common fields.
	message := discord.Message{
		Type:            snapshot.Type,
		Content:         snapshot.Content,
		Embeds:          snapshot.Embeds,
		Attachments:     snapshot.Attachments,
		Timestamp:       snapshot.Timestamp,
		EditedTimestamp: snapshot.EditedTimestamp,
		Flags:           snapshot.Flags,
		Mentions:        snapshot.Mentions,
		MentionRoleIDs:  snapshot.MentionRoleIDs,
		Stickers:        snapshot.Stickers,
		Components:      snapshot.Components,
		ChannelID:       parent.ChannelID,
		GuildID:         parent.GuildID,
	}
	m.drawContent(builder, message, nil, baseStyle)
}

func (m Model) drawDefaultMessage(builder *markdown.Builder, message discord.Message, root ast.Node, baseStyle tview.Style, grouped bool) {
	content := func() { m.drawContent(builder, message, root, baseStyle) }
	if message.Content == "" {
		content = nil
	}

	m.drawLayout(builder, message, baseStyle, grouped, content)

	attachmentStyle := tview.MergeStyle(baseStyle, m.cfg.Theme.MessagesList.AttachmentStyle.Style)
	// A voice message is shown as its player.
	if isVoiceMessage(message) {
		return
	}

	sizeStyle := m.timestampStyle(baseStyle)
	for _, attachment := range message.Attachments {
		builder.NewLine()
		// The name links to the file in terminals that follow links, such as kitty.
		builder.Write(attachmentIcon+" ", attachmentStyle)
		builder.Write(attachment.Filename, attachmentStyle.Url(attachment.URL))
		if attachment.Size > 0 {
			builder.Write("  "+humanSize(attachment.Size), sizeStyle)
		}
		if m.cfg.UI.MessagesList.Attachments.ShowLinks {
			builder.NewLine()
			builder.Write(attachment.URL, attachmentStyle.Url(attachment.URL))
		}
	}
}

// attachmentIcon goes before the name of an attachment.
const attachmentIcon = "▤"

// humanSize returns size in bytes as Discord writes it, such as "1.8 KB".
func humanSize(size uint64) string {
	const unit = 1024
	if size < unit {
		return strconv.FormatUint(size, 10) + " B"
	}
	value, prefix := float64(size)/unit, 0
	for value >= unit && prefix < 3 {
		value /= unit
		prefix++
	}
	return strconv.FormatFloat(value, 'f', 1, 64) + " " + string("KMGT"[prefix]) + "B"
}

func (m Model) drawForwardedMessage(builder *markdown.Builder, message discord.Message, baseStyle tview.Style, grouped bool) {
	dimStyle := baseStyle.Dim(true)
	m.drawLayout(builder, message, baseStyle, grouped, func() {
		builder.Write(m.cfg.UI.MessagesList.ForwardedIndicator, dimStyle)
		builder.Write(" ", baseStyle)
		m.drawSnapshotContent(builder, message, message.MessageSnapshots[0].Message, baseStyle)
		builder.Write(" ", baseStyle)
		builder.Write("("+m.formatTimestamp(message.MessageSnapshots[0].Message.Timestamp)+")", dimStyle)
		builder.Write(" ", baseStyle)
	})
}

// drawReply writes the line above a reply: the reply indicator, then who wrote what it replies to and the start of it.
func (m Model) drawReply(builder *markdown.Builder, message discord.Message, baseStyle tview.Style) {
	replyStyle := tview.MergeStyle(baseStyle, m.cfg.Theme.MessagesList.ReplyStyle.Style)
	builder.Write(m.cfg.UI.MessagesList.ReplyIndicator, replyStyle)
	builder.Write(" ", baseStyle)

	ref := message.ReferencedMessage
	if ref == nil {
		builder.Write("Original message was deleted", replyStyle.Italic(true))
		return
	}

	ref.GuildID = message.GuildID
	builder.Write("@", m.authorStyle(*ref, replyStyle))
	m.drawAuthor(builder, *ref, replyStyle)
	builder.Write(" ", baseStyle)
	switch {
	case ref.Content != "":
		// The reply line keeps to one row: what was replied to is cut at its first line.
		content, _, _ := strings.Cut(ref.Content, "\n")
		quoted := *ref
		quoted.Content = content
		m.drawContent(builder, quoted, nil, replyStyle)
	case len(ref.Attachments) > 0:
		builder.Write(attachmentIcon+" "+ref.Attachments[0].Filename, replyStyle.Italic(true))
	default:
		builder.Write("Click to see the message", replyStyle.Italic(true))
	}
}

// drawSystemMessage writes a message Discord writes itself: an icon, who it is about, and what happened.
func (m Model) drawSystemMessage(builder *markdown.Builder, message discord.Message, icon, what string) {
	style := tview.MergeStyle(m.cfg.Theme.MessagesList.MessageStyle.Style, m.cfg.Theme.MessagesList.SystemStyle.Style)
	builder.Write(icon+" ", style)
	m.drawAuthor(builder, message, style)
	builder.Write(" "+what, style)
	m.writeSystemTime(builder, message, style)
}

// writeSystemTime writes when a message Discord wrote itself was sent, after it.
func (m Model) writeSystemTime(builder *markdown.Builder, message discord.Message, style tview.Style) {
	if m.cfg.Timestamps.Enabled {
		builder.Write("  "+m.formatTimestamp(message.Timestamp), m.timestampStyle(style))
	}
}

// parse returns the parsed markdown of the content of message, with its mentions resolved from the state.
func (m Model) parse(message discord.Message) ast.Node {
	return md.ParseWithMessage([]byte(message.Content), *m.state.Cabinet, &message)
}
