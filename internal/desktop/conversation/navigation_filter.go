package conversation

import (
	"slices"
	"strconv"
	"strings"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/sailry/sailry-harness/internal/desktop/i18n"
	"github.com/sailry/sailry-harness/internal/desktop/icons"
	"github.com/sailry/sailry-harness/internal/desktop/kit"
	"github.com/sailry/sailry-harness/internal/desktop/theme"
)

type navigationMessage struct {
	row, position int
	input         string
	text          string
	attachments   int
}

func navigationMessages(turns []Turn, query string) []navigationMessage {
	query = strings.ToLower(strings.Join(strings.Fields(query), " "))
	var messages []navigationMessage
	add := func(row int, input, text string, attachments int) {
		text = strings.Join(strings.Fields(text), " ")
		if (text != "" || attachments > 0) && strings.Contains(strings.ToLower(text), query) {
			messages = append(messages, navigationMessage{row, len(messages), input, text, attachments})
		}
	}
	for row, turn := range turns {
		if turn.Compaction != nil {
			continue
		}
		if len(turn.Segments) == 0 {
			if turn.Marker == nil && !isSystemParticipant(&turn) {
				add(row, "", turn.User, len(turn.Images)+len(turn.Files))
			}
			continue
		}
		for _, segment := range turn.Segments {
			for _, input := range segment.Inputs {
				if !isSystemParticipant(&Turn{Origin: input.Origin, ExternalSender: input.ExternalSender}) {
					add(row, input.ID, input.User, len(input.Images)+len(input.Files))
				}
			}
		}
	}
	return messages
}

func (u *navigation) messageFilter(c *ui.Context, size ui.Reader[ui.Size], open *ui.Signal[bool]) {
	label := i18n.T(c, "chat_filter_messages")
	top := ui.NewMemo(func() float32 {
		u.transcript.mount.revision.Get()
		height := max(0, size.Get().Height-railHeader)
		return (height-min(height, float32(len(u.turns()))*tickSlot))/2 + 6
	})
	const buttonSize = 32
	toggle := kit.IconButtonPlaced(c, icons.Search, label, buttonSize, false, kit.Right).
		Key("message-filter-toggle").Expanded(open).Hidden(func() bool {
		u.transcript.mount.revision.Get()
		return len(u.turns()) == 0
	}).Style(st.Position(st.Absolute), st.Left(trackPad+tickInset+2.5-buttonSize/2), st.Top(top.Get),
		st.Radius(buttonSize/2)).
		Style(st.Dynamic(func() st.Attr {
			p := theme.Of(c)
			return st.Of(st.TextColor(p.MutedForeground), st.Hover(st.TextColor(p.Foreground)),
				st.When(open.Get(), st.Background(p.Primary.Alpha(.14)), st.TextColor(p.Foreground)))
		})).
		OnClick(func() { open.Set(!open.Peek()) })
	ui.Show(func() bool {
		u.transcript.mount.revision.Get()
		return open.Get() && len(u.turns()) > 0
	}, func() {
		u.messageFilterPanel(c, size, top.Get, func() {
			open.Set(false)
			toggle.Focus()
		})
	})
}

func (u *navigation) messageFilterPanel(c *ui.Context, size ui.Reader[ui.Size], anchorTop func() float32, close func()) {
	const (
		rowHeight    = 46
		maxRows      = 7
		headerHeight = 52
		resultInset  = 6
	)
	query := ui.NewSignal("")
	selected := ui.NewSignal(0)
	matches := ui.NewSignalFunc([]navigationMessage(nil), slices.Equal)
	type filterInput struct {
		revision uint64
		query    string
	}
	ui.Watch(func() filterInput {
		return filterInput{u.transcript.mount.revision.Get(), query.Get()}
	}, func(now, before filterInput) {
		rows := navigationMessages(u.turns(), now.query)
		matches.Set(rows)
		if now.query != before.query || selected.Peek() >= len(rows) {
			selected.Set(0)
		}
	})

	pick := func(i int, message navigationMessage) {
		selected.Set(i)
		u.navigate(message.row)
		if message.input != "" {
			u.transcript.mount.navigationInput.Set(message.input)
		}
	}
	muted := func() st.Color { return theme.Of(c).MutedForeground }
	panel := kit.Floating(c, ui.Column().Key("message-filter")).Style(
		st.Position(st.Absolute), st.Left(railWidth-8), st.Width(384),
		st.Top(func() float32 {
			height := headerHeight + resultInset*2 + float32(max(1, min(maxRows, len(matches.Get())))*rowHeight)
			return min(anchorTop(), max(6, size.Get().Height-height-6))
		}),
		st.MaxHeight(func() float32 { return max(headerHeight, size.Get().Height-12) }),
		st.Radius(func() float32 { return theme.Of(c).RadiusLg }), st.Overflow(st.Clip))
	panel.OnKey(func(key ui.KeyEvent) bool {
		if key.Mods == 0 && key.Key == ui.KeyEscape {
			close()
			return true
		}
		return false
	})
	panel.Children(func() {
		var reveal func(int)
		move := func(delta int) {
			if n := len(matches.Peek()); n > 0 {
				i := min(max(selected.Peek()+delta, 0), n-1)
				selected.Set(i)
				reveal(i)
			}
		}
		ui.Row().Style(st.Height(headerHeight), st.PaddingX(10), st.Gap(4), st.Align(st.Center), st.Shrink(0)).
			Children(func() {
				ui.Row().Style(st.Height(34), st.Grow(1), st.MinWidth(0), st.PaddingX(9), st.Gap(6),
					st.Align(st.Center), st.Radius(func() float32 { return theme.Of(c).Radius }),
					st.Background(func() st.Color { return theme.Of(c).Foreground.Alpha(.055) })).Children(func() {
					label := i18n.T(c, "chat_filter_messages")
					ui.Icon(icons.Search).Style(st.FontSize(14), st.TextColor(muted), st.Shrink(0))
					input := ui.TextInputBase(query).Placeholder(label)
					input.Key("message-filter-input").Label(label).AutoFocus().
						Style(st.FontSize(kit.RowFont), st.Grow(1), st.MinWidth(0),
							st.TextColor(func() st.Color { return theme.Of(c).PopoverForeground }))
					input.OnSubmit(func() {
						rows := matches.Peek()
						if i := selected.Peek(); i < len(rows) {
							pick(i, rows[i])
						}
					})
					input.OnTextKey(func(key ui.TextKey) bool {
						if key.Mods != 0 {
							return false
						}
						switch key.Key {
						case ui.KeyUp:
							move(-1)
						case ui.KeyDown:
							move(1)
						case ui.KeyEscape:
							close()
						default:
							return false
						}
						return true
					})
					ui.Text(func() string {
						current, count := selected.Get()+1, len(matches.Get())
						return strconv.Itoa(min(current, count)) + "/" + strconv.Itoa(count)
					}).Style(st.FontSize(kit.BadgeFont), st.FontFeatures("tnum"), st.TextColor(muted), st.SingleLine(true), st.Shrink(0))
				})
				kit.IconButton(c, icons.ChevronUp, i18n.T(c, "chat_filter_previous"), 32, false).
					Key("previous-message").KeepFocus().Disabled(func() bool { return selected.Get() == 0 }).
					OnClick(func() { move(-1) })
				kit.IconButton(c, icons.ChevronDown, i18n.T(c, "chat_filter_next"), 32, false).
					Key("next-message").KeepFocus().Disabled(func() bool { return selected.Get()+1 >= len(matches.Get()) }).
					OnClick(func() { move(1) })
				kit.IconButton(c, icons.Close, i18n.T(c, "close"), 32, false).Key("close-message-filter").OnClick(close)
			})
		ui.Box().Style(st.Height(1), st.Shrink(0), st.MarginX(10),
			st.Background(func() st.Color { return theme.Of(c).Separator() }))
		list := ui.List(matches, func(message navigationMessage) navigationMessage { return message },
			func(message navigationMessage, row ui.ListRow) {
				title := message.text
				if title == "" {
					title = i18n.T(c, "chat_attachment_count", "count", message.attachments)
				}
				button := kit.Ghost(c, title, false).Style(st.Width(st.Fill), st.Height(rowHeight-2), st.PaddingX(10),
					st.Justify(st.Start),
					st.Dynamic(func() st.Attr {
						return st.When(row.Index() == selected.Get(), st.Background(theme.Of(c).SelectionAccent()))
					})).
					OnClick(func() { pick(row.Index(), message) })
				button.Children(func() {
					ui.Text(title).Style(st.FontSize(kit.RowFont), st.MaxLines(2), st.Ellipsis("…"), st.Shrink(1), st.MinWidth(0))
				})
			}).RowHeight(rowHeight)
		list.Key("message-filter-results").Style(st.Shrink(1), st.MinHeight(0), st.Margin(resultInset, 8),
			st.Height(func() float32 { return float32(min(maxRows, len(matches.Get())) * rowHeight) }))
		reveal = func(i int) { list.ScrollTo(i, 0) }
		ui.Watch(query.Get, func(now, before string) {
			if now != before {
				list.ScrollTo(0, st.Start)
			}
		})
		ui.Show(func() bool { return len(matches.Get()) == 0 }, func() {
			ui.Text(i18n.T(c, "chat_filter_empty")).Style(st.FontSize(kit.RowFont), st.Padding(14, 18), st.TextColor(muted))
		})
	})
}
