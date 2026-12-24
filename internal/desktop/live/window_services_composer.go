package live

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/sailry/sailry-harness/internal/desktop/composer"
	"github.com/sailry/sailry-harness/internal/desktop/viewmodel"
)

func (h *windowViewHost) bindComposerDictation(c *ui.Context, rawState, rawCtx any) func(any, int) {
	if !h.open() || h.runtime == nil {
		return nil
	}
	comp, ok := rawState.(*composer.State)
	if !ok || comp == nil {
		return nil
	}
	ctx, ok := rawCtx.(*composer.Context)
	if !ok || ctx == nil {
		return nil
	}
	root := h.runtime.localRuntime()
	if root == nil || root.App == nil {
		return nil
	}
	var tmp composer.Context
	root.App.BindComposerControls(&tmp)
	hasDictation := false
	for _, ctrl := range tmp.EndControls {
		if ctrl.ID != composer.DictationID {
			continue
		}
		hasDictation = true
		if !slices.ContainsFunc(ctx.EndControls, func(existing composer.EndControl) bool { return existing.ID == ctrl.ID }) {
			ctx.EndControls = append(ctx.EndControls, ctrl)
		}
	}
	if !hasDictation {
		return nil
	}
	runtime := h.runtime
	target := ""
	if runtime.controller != nil {
		target = runtime.controller.Target().String()
	}
	return func(rawDict any, rawCmd int) {
		if !h.open() {
			return
		}
		d, ok := rawDict.(*composer.Dictation)
		if !ok || d == nil {
			return
		}
		cmd := composer.DictationCommand(rawCmd)
		if cmd >= composer.StartVoiceChat {
			return
		}
		actions := &conversationActions{
			r:    runtime,
			c:    c,
			comp: comp,
			cv: &viewmodel.Conversation{
				ID:   "__native_composer__",
				Node: target,
			},
		}
		actions.Dictate(d, cmd)
	}
}
