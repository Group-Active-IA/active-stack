package drivers

import (
	"context"
	"errors"
)

var ErrTurnChanged = errors.New("agent turn is no longer active")

// SteeringSession can deliver input to the turn observed by the client.
type SteeringSession interface {
	ActiveTurnID() string
	Steer(context.Context, string, Message) error
}
