package conversation

import (
	"strings"

	"github.com/sailry/sailry-harness/internal/desktop/rail"
)

func navigationMessages(turns []Turn, query string) []rail.Entry {
	query = strings.ToLower(strings.Join(strings.Fields(query), " "))
	var messages []rail.Entry
	add := func(row int, input, text string, attachments int) {
		text = strings.Join(strings.Fields(text), " ")
		if (text != "" || attachments > 0) && strings.Contains(strings.ToLower(text), query) {
			messages = append(messages, rail.Entry{
				Row:         row,
				Position:    len(messages),
				SubID:       input,
				Text:        text,
				Attachments: attachments,
			})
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
