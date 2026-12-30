package protocol

import "github.com/sailry/sailry-harness/internal/protocol"

type (
	Reminder                          = protocol.Reminder
	ReminderEntry                     = protocol.ReminderEntry
	ReminderPage                      = protocol.ReminderPage
	ReminderRemoved                   = protocol.ReminderRemoved
	ReminderHistory                   = protocol.ReminderHistory
	ReminderDelivery                  = protocol.ReminderDelivery
	CommandListRemindersPayload       = protocol.CommandListRemindersPayload
	CommandReadReminderPayload        = protocol.CommandReadReminderPayload
	CommandSaveReminderPayload        = protocol.CommandSaveReminderPayload
	CommandRemoveReminderPayload      = protocol.CommandRemoveReminderPayload
	CommandReadReminderHistoryPayload = protocol.CommandReadReminderHistoryPayload
)
