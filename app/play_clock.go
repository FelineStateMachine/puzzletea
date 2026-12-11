package app

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

const idleCutoff = 2 * time.Minute

type playClock struct {
	last    time.Time
	pending time.Duration
}

func (c playClock) observe(now time.Time) playClock {
	if !c.last.IsZero() {
		if gap := now.Sub(c.last); gap > 0 {
			c.pending += min(gap, idleCutoff)
		}
	}
	c.last = now
	return c
}

func (c playClock) pause(now time.Time) playClock {
	c = c.observe(now)
	c.last = time.Time{}
	return c
}

func (m model) clockNow() time.Time {
	if m.now != nil {
		return m.now()
	}
	return time.Now()
}

func (m model) trackPlay(msg tea.Msg) model {
	if m.state != gameView || m.session.activeGameID == 0 || m.session.completionSaved {
		return m
	}
	switch msg.(type) {
	case tea.KeyPressMsg, tea.MouseClickMsg:
		m.session.clock = m.session.clock.observe(m.clockNow())
	case tea.BlurMsg:
		m.session.clock = m.session.clock.pause(m.clockNow())
	case tea.FocusMsg:
		m.session.clock.last = m.clockNow()
	}
	return m
}

func (c sessionController) flushPlayTime() {
	pending := c.model.session.clock.pending
	c.model.session.clock.pending = 0
	if pending <= 0 || c.model.session.activeGameID == 0 {
		return
	}
	if err := c.model.store.AddActivePlay(c.model.session.activeGameID, pending); err != nil {
		*c.model = c.model.setErrorf("Could not save play time: %v", err)
	}
}
