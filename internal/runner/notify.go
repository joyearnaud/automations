package runner

import (
	"context"
	"time"

	"github.com/joyearnaud/automations/internal/i18n"
	"github.com/joyearnaud/automations/internal/notify"
	"github.com/joyearnaud/automations/internal/registry"
	"github.com/joyearnaud/automations/internal/state"
)

// SetNotifier sets what posts the notifications of the scheduled runs. nil,
// the default, posts nothing: the interface, whose manual runs never
// notify, keeps the bare Runner New builds.
func (r *Runner) SetNotifier(n notify.Notifier) { r.notifier = n }

// Notifier is what SetNotifier set; nil when the runs post nothing.
func (r *Runner) Notifier() notify.Notifier { return r.notifier }

// post sends n to the notifier, when there is one. A failure is one line of
// the log, the slug first, and nothing else: the outcome of a run never
// depends on a banner.
func (r *Runner) post(ctx context.Context, slug string, n notify.Notification) {
	if r.notifier == nil {
		return
	}
	if err := r.notifier.Notify(ctx, n); err != nil {
		r.logf("%s: %s", slug, r.T("tick.notifyFailed", err))
	}
}

// notifiable says whether a finished run announces its end: every outcome
// of a launched run, but a precheck that skipped it — nothing started.
func notifiable(status string) bool {
	switch status {
	case state.StatusCompleted, state.StatusFailed, state.StatusTimeout, state.StatusInterrupted:
		return true
	}
	return false
}

// startedNotification announces the launch of the agent: what runs and
// under which ceiling, at the local time of the automation (the meta's
// clock is in its timezone).
func (r *Runner) startedNotification(a registry.Automation, m state.RunMeta) notify.Notification {
	_, _, clock := i18n.DateFormat(r.language())
	return notify.Notification{
		Title:    a.Name,
		Subtitle: r.T("notify.start.subtitle", m.StartedAt.Format(clock)),
		Message:  r.T("notify.start.message", r.agentLabel(a), a.TimeoutMinutes),
	}
}

// finishedNotification says how the run ended: the status and, when the run
// lasted, how long; then the verdict of the report (state.Verdict: its first
// non-empty line) or, without one, the reason, and both for a partial report.
func (r *Runner) finishedNotification(a registry.Automation, m state.RunMeta, report []byte) notify.Notification {
	subtitle := state.Glyph(m.Status) + " " + r.T("status."+m.Status)
	if m.DurationSeconds > 0 {
		subtitle += " · " + i18n.Delay(r.language(), time.Duration(m.DurationSeconds)*time.Second)
	}
	msg := m.Error
	if line := state.Verdict(report); line != "" {
		msg = line
		if m.Error != "" {
			msg += " — " + m.Error
		}
	}
	return notify.Notification{Title: a.Name, Subtitle: subtitle, Message: msg}
}

// missedNotification announces a slot recorded as missed: when it was due,
// in the schedule's location, and how late the clock is; then the catch-up
// window the lateness exceeded, when there is one (grace_minutes = 0: none
// is named).
func (r *Runner) missedNotification(a registry.Automation, slot time.Time, late, grace time.Duration) notify.Notification {
	lang := r.language()
	short, _, clock := i18n.DateFormat(lang)
	msg := r.T("notify.missed.message", slot.Format(short), slot.Format(clock), i18n.Delay(lang, late))
	if grace > 0 {
		msg += r.T("notify.missed.grace", i18n.Delay(lang, grace))
	}
	return notify.Notification{
		Title:    a.Name,
		Subtitle: state.Glyph(state.StatusMissed) + " " + r.T("notify.missed.subtitle"),
		Message:  msg,
	}
}

// agentLabel names what the run launches, as the registry says it.
func (r *Runner) agentLabel(a registry.Automation) string {
	var label string
	switch a.Agent {
	case registry.AgentCommand:
		return r.T("notify.agent.command")
	case registry.AgentPi:
		label = r.T("notify.agent.pi")
	default:
		label = r.T("notify.agent.other", a.Agent)
	}
	if a.Model != "" {
		label += " (" + a.Model + ")"
	}
	return label
}
