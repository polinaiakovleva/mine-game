package enterprise

import (
	"MineGame/enterprise/miners"
	"sync/atomic"
	"time"
)

type EnterpriseStatistics struct {
	ballance    *atomic.Int64
	totalEarned *atomic.Int64

	totalMinersStatistics map[miners.MinerClass]int

	createdTime   time.Time
	completedTime *time.Time
}

func NewEnterpriseStatistics() *EnterpriseStatistics {
	return &EnterpriseStatistics{
		ballance:              &atomic.Int64{},
		totalEarned:           &atomic.Int64{},
		totalMinersStatistics: make(map[miners.MinerClass]int),
		createdTime:           time.Now(),
	}
}

func (e EnterpriseStatistics) Ballance() int64 {
	return e.ballance.Load()
}

func (e EnterpriseStatistics) TotalEarned() int64 {
	return e.totalEarned.Load()
}

func (e EnterpriseStatistics) TimeToComplete() string {
	if e.completedTime == nil {
		return ""
	}

	return e.completedTime.Sub(e.createdTime).String()
}

func (e EnterpriseStatistics) TotalMinersStatistics() map[miners.MinerClass]int {
	tmp := make(map[miners.MinerClass]int)
	for k, v := range e.totalMinersStatistics {
		tmp[k] = v
	}

	return tmp
}
