package miners

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
)

const (
	StrongMinerClass  MinerClass = "strong"
	StrongMinerSalary            = 450
)

type StrongMiner struct {
	id       uuid.UUID
	stamina  *atomic.Int64
	power    *atomic.Int64
	interval time.Duration
}

func NewStrongMiner() *StrongMiner {
	const (
		strongMinerStamina  = 60
		strongMinerPower    = 10
		strongMinerInterval = 1 * time.Second
	)

	stamina := &atomic.Int64{}
	power := &atomic.Int64{}

	stamina.Add(strongMinerStamina)
	power.Add(strongMinerPower)

	return &StrongMiner{
		id:       uuid.New(),
		stamina:  stamina,
		power:    power,
		interval: strongMinerInterval,
	}
}

func (m *StrongMiner) Info() MinerInfo {
	return MinerInfo{
		ID:          m.id,
		Class:       StrongMinerClass,
		StaminaLeft: m.stamina.Load(),
		Power:       m.power.Load(),
	}
}

func (m *StrongMiner) Run(ctx context.Context) <-chan Coal {
	ch := make(chan Coal)
	go func() {
		defer func() {
			close(ch)
			fmt.Println("strong miner stopped working:", m.id)
		}()

		fmt.Println("strong miner started working:", m.id)

		for {
			select {
			case <-ctx.Done():
				return
			case <-time.After(m.interval):
			}

			select {
			case <-ctx.Done():
				return
			case ch <- Coal(m.power.Load()):
				m.power.Add(3)
				if staminaLeft := m.stamina.Add(-1); staminaLeft <= 0 {
					return
				}
			}
		}

	}()

	return ch
}
