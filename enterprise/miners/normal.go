package miners

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
)

const (
	NormalMinerClass  MinerClass = "normal"
	NormalMinerSalary            = 50
)

type NormalMiner struct {
	id       uuid.UUID
	stamina  *atomic.Int64
	power    *atomic.Int64
	interval time.Duration
}

func NewNormalMiner() *NormalMiner {
	const (
		normalMinerStamina  = 45
		normalMinerPower    = 3
		normalMinerInterval = 2 * time.Second
	)

	stamina := &atomic.Int64{}
	power := &atomic.Int64{}

	stamina.Add(normalMinerStamina)
	power.Add(normalMinerPower)

	return &NormalMiner{
		id:       uuid.New(),
		stamina:  stamina,
		power:    power,
		interval: normalMinerInterval,
	}
}

func (m *NormalMiner) Info() MinerInfo {
	return MinerInfo{
		ID:          m.id,
		Class:       NormalMinerClass,
		StaminaLeft: m.stamina.Load(),
		Power:       m.power.Load(),
	}
}

func (m *NormalMiner) Run(ctx context.Context) <-chan Coal {
	ch := make(chan Coal)
	go func() {
		defer func() {
			close(ch)
			fmt.Println("normal miner stopped working:", m.id)
		}()

		fmt.Println("normal miner started working:", m.id)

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
