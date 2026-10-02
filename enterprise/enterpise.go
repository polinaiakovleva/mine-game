package enterprise

import (
	"MineGame/enterprise/equipment"
	"MineGame/enterprise/miners"
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Enterprise struct {
	incomeCh chan miners.Coal

	mtx    sync.RWMutex
	miners map[miners.MinerClass]map[uuid.UUID]miners.Miner

	equipment equipment.Equipment

	enterpriseCtx  context.Context
	enterpriseStop context.CancelFunc

	statistics *EnterpriseStatistics
}

func NewEnterprise(ctx context.Context) *Enterprise {
	enterpriseCtx, enterpriseStop := context.WithCancel(ctx)

	e := &Enterprise{
		incomeCh:       make(chan miners.Coal),
		miners:         make(map[miners.MinerClass]map[uuid.UUID]miners.Miner),
		equipment:      equipment.NewEquipment(),
		enterpriseCtx:  enterpriseCtx,
		enterpriseStop: enterpriseStop,

		statistics: NewEnterpriseStatistics(),
	}

	go e.baseIncome()
	go e.collectIncome()

	return e

}

func (e *Enterprise) HireMiner(minerClass miners.MinerClass) (miners.Miner, error) {
	e.mtx.Lock()
	defer e.mtx.Unlock()

	var miner miners.Miner

	switch minerClass {
	case miners.SmallMinerClass:
		if e.statistics.ballance.Load() >= miners.SmallMinerSalary {
			miner = miners.NewSmallMiner()
			e.statistics.ballance.Add(-miners.SmallMinerSalary)
		} else {
			return nil, ErrInsufficientFunds
		}
	case miners.NormalMinerClass:
		if e.statistics.ballance.Load() >= miners.NormalMinerSalary {
			miner = miners.NewNormalMiner()
			e.statistics.ballance.Add(-miners.NormalMinerSalary)
		} else {
			return nil, ErrInsufficientFunds
		}
	case miners.StrongMinerClass:
		if e.statistics.ballance.Load() >= miners.StrongMinerSalary {
			miner = miners.NewStrongMiner()
			e.statistics.ballance.Add(-miners.StrongMinerSalary)
		} else {
			return nil, ErrInsufficientFunds
		}
	default:
		return nil, ErrUnknownMinerClass
	}

	info := miner.Info()

	if e.miners[info.Class] == nil {
		e.miners[info.Class] = make(map[uuid.UUID]miners.Miner)
	}

	e.miners[info.Class][info.ID] = miner

	coalCh := miner.Run(e.enterpriseCtx)

	go func() {
		for v := range coalCh {
			e.incomeCh <- v
		}

		e.mtx.Lock()
		delete(e.miners[info.Class], info.ID)

		if len(e.miners[info.Class]) == 0 {
			delete(e.miners, info.Class)
		}

		e.mtx.Unlock()
	}()

	e.statistics.totalMinersStatistics[minerClass]++

	return miner, nil

}

func (e *Enterprise) GetAllMiners() map[miners.MinerClass]map[uuid.UUID]miners.Miner {
	tmp := make(map[miners.MinerClass]map[uuid.UUID]miners.Miner)

	for class, minersMap := range e.miners {
		tmp[class] = make(map[uuid.UUID]miners.Miner)

		for k, v := range minersMap {
			tmp[class][k] = v
		}
	}
	return tmp
}

func (e *Enterprise) GetMinersByClass(class miners.MinerClass) map[uuid.UUID]miners.Miner {
	tmp := make(map[uuid.UUID]miners.Miner)

	for k, v := range e.miners[class] {
		tmp[k] = v
	}

	return tmp
}

func (e *Enterprise) BuyEquipment(equipmentType equipment.EquipmentType) (equipment.Equipment, error) {
	e.mtx.Lock()
	defer e.mtx.Unlock()

	if equipmentType == equipment.EquipmentTypePickaxe {
		if e.statistics.ballance.Load()-equipment.PickaxeCost >= 0 {
			e.equipment.BuyPickaxe()
			e.statistics.ballance.Add(-equipment.PickaxeCost)
		} else {
			return equipment.Equipment{}, ErrInsufficientFunds
		}
	} else if equipmentType == equipment.EquipmentTypeVentilation {
		if e.statistics.ballance.Load()-equipment.VentilationCost >= 0 {
			e.equipment.BuyVentilation()
			e.statistics.ballance.Add(-equipment.VentilationCost)
		} else {
			return equipment.Equipment{}, ErrInsufficientFunds
		}
	} else if equipmentType == equipment.EquipmentTypeTrolleys {
		if e.statistics.ballance.Load()-equipment.TrolleysCost >= 0 {
			e.equipment.BuyTrolleys()
			e.statistics.ballance.Add(-equipment.TrolleysCost)
		} else {
			return equipment.Equipment{}, ErrInsufficientFunds
		}
	}

	return e.equipment, nil

}

func (e *Enterprise) GetEquipment() equipment.Equipment {
	return e.equipment
}

func (e *Enterprise) Complete() (EnterpriseStatistics, error) {
	if !e.equipment.AllBought() {
		return EnterpriseStatistics{}, ErrNotAllEquipmentPurchased
	}

	e.enterpriseStop()

	now := time.Now()
	e.statistics.completedTime = &now

	return *e.statistics, nil
}

func (e *Enterprise) GetStatiatics() EnterpriseStatistics {
	return *e.statistics
}

func (e *Enterprise) collectIncome() {
	for {
		select {
		case <-e.enterpriseCtx.Done():
			return
		case income := <-e.incomeCh:
			e.statistics.ballance.Add(int64(income))
			fmt.Println("balance:", e.statistics.ballance.Load())

			e.statistics.totalEarned.Add(int64(income))
		}
	}
}

func (e *Enterprise) baseIncome() {
	for {
		select {
		case <-e.enterpriseCtx.Done():
			return
		case <-time.After(1 * time.Second):
		}

		select {
		case <-e.enterpriseCtx.Done():
			return
		case e.incomeCh <- 1:
		}
	}
}
