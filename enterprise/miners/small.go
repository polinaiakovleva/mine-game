package miners

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
)

const (
	SmallMinerClass  MinerClass = "small"
	SmallMinerSalary            = 5
)

type SmallMiner struct {
	id       uuid.UUID
	stamina  *atomic.Int64
	power    *atomic.Int64
	interval time.Duration
}

func NewSmallMiner() *SmallMiner {
	const (
		smallMinerStamina  = 30
		smallMinerPower    = 1
		smallMinerInterval = 3 * time.Second
	)

	stamina := &atomic.Int64{}
	power := &atomic.Int64{}

	stamina.Add(smallMinerStamina)
	power.Add(smallMinerPower)

	return &SmallMiner{
		id:       uuid.New(),
		stamina:  stamina,
		power:    power,
		interval: smallMinerInterval,
	}
}

func (m *SmallMiner) Info() MinerInfo {
	return MinerInfo{
		ID:          m.id,
		Class:       SmallMinerClass,
		StaminaLeft: m.stamina.Load(),
		Power:       m.power.Load(),
	}
}

func (m *SmallMiner) Run(ctx context.Context) <-chan Coal {
	ch := make(chan Coal)
	go func() {
		defer func() {
			close(ch)
			fmt.Println("small miner stopped working:", m.id)
		}()

		fmt.Println("small miner started working:", m.id)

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
				if staminaLeft := m.stamina.Add(-1); staminaLeft <= 0 {
					return
				}
			}
		}

	}()

	return ch
}
