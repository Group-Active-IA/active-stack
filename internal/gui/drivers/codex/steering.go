package codex

import (
	"context"
	"errors"

	"github.com/Group-Active-IA/active-stack/internal/gui/drivers"
)

func (c *conversation) ActiveTurnID() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.turn == nil || c.turn.interrupting || c.turn.compaction || c.closing || c.ctx.Err() != nil {
		return ""
	}
	return c.turn.id
}

func (c *conversation) Steer(ctx context.Context, expectedTurn string, msg drivers.Message) error {
	if expectedTurn == "" || len(expectedTurn) > 128 {
		return drivers.ErrInvalid
	}
	if c.ActiveTurnID() != expectedTurn {
		return drivers.ErrTurnChanged
	}
	call, input, err := c.prepareTurnInput(ctx, msg)
	if err != nil {
		return err
	}
	if call.compact {
		return drivers.ErrInvalid
	}
	c.mu.Lock()
	if c.closing || c.ctx.Err() != nil {
		c.mu.Unlock()
		return drivers.ErrClosed
	}
	if c.turn == nil || c.turn.id != expectedTurn || c.turn.interrupting {
		c.mu.Unlock()
		return drivers.ErrTurnChanged
	}
	turn := c.turn
	thread := c.thread
	c.mu.Unlock()

	var reply struct{ TurnID string }
	params := map[string]any{"threadId": thread, "expectedTurnId": expectedTurn, "input": input}
	if err := c.request(ctx, "turn/steer", params, &reply); err != nil {
		var rejected *rpcFailure
		if c.ActiveTurnID() != expectedTurn || (errors.As(err, &rejected) && rejected.Code == -32600) {
			return drivers.ErrTurnChanged
		}
		return err
	}
	if reply.TurnID != expectedTurn {
		return drivers.ErrProtocol
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if turn.interrupting {
		return drivers.ErrTurnChanged
	}
	if !c.closing && c.ctx.Err() == nil {
		c.emit(drivers.Event{Type: "user.message", Text: shownTurnInput(msg), Reason: "steerAccepted"})
		for _, skill := range call.skills {
			c.emit(drivers.Event{Type: "tool.used", Text: "Skill", Reason: skill.name})
		}
	}
	return nil
}

var _ drivers.SteeringSession = (*conversation)(nil)
