// Package composer exports the Desktop's standalone message composer UI so
// native pages (such as multi-agent rooms) can reuse the native editor, inline
// @/#// reference chips, attachment cards, and toolbar without binding to a
// single Sailry Node session.
package composer

import (
	"github.com/egoist/mygo/ui"
	internal "github.com/sailry/sailry-harness/internal/desktop/composer"
	view "github.com/sailry/sailry-harness/sdk/desktop/view"
)

type (
	State               = internal.State
	Context             = internal.Context
	Actions             = internal.Actions
	Message             = internal.Message
	Model               = internal.Model
	Family              = internal.Family
	Feature             = internal.Feature
	FeatureOption       = internal.FeatureOption
	Role                = internal.Role
	Team                = internal.Team
	Member              = internal.Member
	MemberModel         = internal.MemberModel
	FixedRecipient      = internal.FixedRecipient
	Reference           = internal.Reference
	ReferenceKind       = internal.ReferenceKind
	Attachment          = internal.Attachment
	AttachmentStatus    = internal.AttachmentStatus
	AttachmentCallbacks = internal.AttachmentCallbacks
	TrayNotice          = internal.TrayNotice
	EndControl          = internal.EndControl
	ControlContext      = internal.ControlContext
	Dictation           = internal.Dictation
	DictationCommand    = internal.DictationCommand
	DictationPhase      = internal.DictationPhase
	Mode                = internal.Mode
	Permission          = internal.Permission
	Decision            = internal.Decision
	Answer              = internal.Answer
)

const (
	Page             = internal.Page
	File             = internal.File
	Folder           = internal.Folder
	Agent            = internal.Agent
	Session          = internal.Session
	Location         = internal.Location
	Skill            = internal.Skill
	Plugin           = internal.Plugin
	Prompt           = internal.Prompt
	AttachFiles      = internal.AttachFiles
	Element          = internal.Element
	TeamReference    = internal.TeamReference
	ProjectReference = internal.ProjectReference
	Entity           = internal.Entity
)

const (
	Preparing  = internal.Preparing
	Sending    = internal.Sending
	Publishing = internal.Publishing
	Ready      = internal.Ready
	Failed     = internal.Failed
	Uncertain  = internal.Uncertain
	Removing   = internal.Removing
)

const (
	Idle            = internal.Idle
	PreparingSpeech = internal.PreparingSpeech
	Recording       = internal.Recording
	Transcribing    = internal.Transcribing
)

const (
	ModeCode     = internal.Code
	ModePlan     = internal.Plan
	ModeFlagship = internal.Flagship
)

const (
	PermissionAskFirst      = internal.AskFirst
	PermissionSmartAccess   = internal.SmartAccess
	PermissionProjectAccess = internal.ProjectAccess
	PermissionFullAccess    = internal.FullAccess
)

const (
	StartDictation  = internal.StartDictation
	FinishDictation = internal.FinishDictation
	CancelDictation = internal.CancelDictation
)

const DictationID = internal.DictationID

const MaxAttachments = internal.MaxAttachments

// BindDictation attaches the window's speech dictation control to a standalone
// composer and routes its dictation callbacks into actions.OnDictate.
func BindDictation(c *ui.Context, services view.Services, s *State, ctx *Context, actions *BaseActions) {
	if services.BindComposerDictation == nil || s == nil || ctx == nil || actions == nil {
		return
	}
	handle := services.BindComposerDictation(c, s, ctx)
	if handle == nil {
		return
	}
	actions.OnDictate = func(d *Dictation, cmd DictationCommand) {
		handle(d, int(cmd))
	}
}

// New returns a fresh composer state initialized with model.
func New(model string) *State { return internal.New(model) }

// View draws the standalone native composer surface and pickers.
func View(c *ui.Context, s *State, ctx *Context, actions Actions) {
	internal.View(c, s, ctx, actions)
}

// BaseActions implements Actions with no-op defaults and optional callbacks for
// callers that handle delivery outside a single Sailry session.
type BaseActions struct {
	OnSend        func(Message)
	OnGuide       func(Message)
	OnQueue       func(Message)
	OnStop        func()
	OnUpload      func(*Attachment)
	OnDiscard     func(*Attachment)
	OnDictate     func(*Dictation, DictationCommand)
	OnManageTeams func()
}

func (a BaseActions) Send(m Message) {
	if a.OnSend != nil {
		a.OnSend(m)
	}
}

func (a BaseActions) Guide(m Message) {
	if a.OnGuide != nil {
		a.OnGuide(m)
	}
}

func (a BaseActions) Queue(m Message) {
	if a.OnQueue != nil {
		a.OnQueue(m)
	}
}

func (a BaseActions) Stop() {
	if a.OnStop != nil {
		a.OnStop()
	}
}

func (BaseActions) SendQueued(string)         {}
func (BaseActions) WithdrawGuidance(string)   {}
func (BaseActions) SaveQueued(string, string) {}
func (BaseActions) RemoveQueued(string)       {}
func (BaseActions) MoveQueued(string, string) {}
func (a BaseActions) Upload(att *Attachment) {
	if a.OnUpload != nil {
		a.OnUpload(att)
	}
}
func (a BaseActions) Discard(att *Attachment) {
	if a.OnDiscard != nil {
		a.OnDiscard(att)
	}
}
func (a BaseActions) Dictate(d *Dictation, cmd DictationCommand) {
	if a.OnDictate != nil {
		a.OnDictate(d, cmd)
	}
}
func (BaseActions) Compact()        {}
func (BaseActions) CreateWorktree() {}
func (BaseActions) AddProject()     {}
func (a BaseActions) ManageTeams() {
	if a.OnManageTeams != nil {
		a.OnManageTeams()
	}
}
func (BaseActions) Decide(string, Decision, string)      {}
func (BaseActions) Answer(string, Answer)                {}
func (BaseActions) CancelQuestion(string)                {}
func (BaseActions) DeclineQuestion(string)               {}
func (BaseActions) OpenChange(string)                    {}
func (BaseActions) Badge(string, string)                 {}
func (BaseActions) StopCommand(string)                   {}
func (BaseActions) OpenService(int)                      {}
func (BaseActions) OpenChild(string)                     {}
