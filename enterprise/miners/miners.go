package miners

import (
	"context"

	"github.com/google/uuid"
)

type (
	MinerClass string
	Coal       int64
)

type Miner interface {
	Run(ctx context.Context) <-chan Coal
	Info() MinerInfo
}

type MinerInfo struct {
	ID          uuid.UUID
	Class       MinerClass
	StaminaLeft int64
	Power       int64
}
