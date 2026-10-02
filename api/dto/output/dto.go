package output_dto

import (
	"MineGame/enterprise"
	"MineGame/enterprise/equipment"
	"MineGame/enterprise/miners"

	"github.com/google/uuid"
)

type EquipmentDTO struct {
	Pickaxe     bool `json:"pickaxe"`
	Ventilation bool `json:"ventilation"`
	Trolleys    bool `json:"trolleys"`
}

func NewEquipmentDTO(equipment equipment.Equipment) EquipmentDTO {
	return EquipmentDTO{
		Pickaxe:     equipment.PickaxeBought(),
		Ventilation: equipment.VentilationBought(),
		Trolleys:    equipment.TrolleysBought(),
	}
}

type MinersByClassDTO map[uuid.UUID]miners.MinerInfo

func NewMinersByClassDTO(m map[uuid.UUID]miners.Miner) MinersByClassDTO {
	info := make(map[uuid.UUID]miners.MinerInfo)

	for id, miner := range m {
		info[id] = miner.Info()
	}

	return info
}

type AllMinersDTO map[miners.MinerClass]MinersByClassDTO

func NewAllMinersDTO(m map[miners.MinerClass]map[uuid.UUID]miners.Miner) AllMinersDTO {
	info := make(map[miners.MinerClass]MinersByClassDTO)

	for minerClass := range m {
		MinersByTypeDTO := NewMinersByClassDTO(m[minerClass])
		info[minerClass] = MinersByTypeDTO
	}

	return info
}

type EnterpriseStatisticsDTO struct {
	Ballance             int64
	TotalEarned          int64
	TotalMinersSatistics map[miners.MinerClass]int
	TotalTime            string
}

func NewEnterpriseStatisticsDTO(statistics enterprise.EnterpriseStatistics) EnterpriseStatisticsDTO {
	return EnterpriseStatisticsDTO{
		Ballance:             statistics.Ballance(),
		TotalEarned:          statistics.TotalEarned(),
		TotalMinersSatistics: statistics.TotalMinersStatistics(),
		TotalTime:            statistics.TimeToComplete(),
	}
}

type MinerSalariesDTO struct {
	SmallMinerSalary  int64 `json:"small_miner_price"`
	NormalMinerSalary int64 `json:"normal_miner_price"`
	StrongMinerSalary int64 `json:"strong_miner_price"`
}

func NewMinersSalaryDTO(
	smallMinerSalary int64,
	normalMinerSalary int64,
	strongMinerSalary int64,
) MinerSalariesDTO {
	return MinerSalariesDTO{
		SmallMinerSalary:  smallMinerSalary,
		NormalMinerSalary: normalMinerSalary,
		StrongMinerSalary: strongMinerSalary,
	}
}

type EquipmentPricesDTO struct {
	PickaxePrice     int64 `json:"pickaxe_price"`
	VentilationPrice int64 `json:"ventilation_price"`
	TrolleysPrice    int64 `json:"trolleys_price"`
}

func NewEquipmentPricesDTO(
	pickaxeProce int64,
	ventilationPrice int64,
	trolleysPrice int64,
) EquipmentPricesDTO {
	return EquipmentPricesDTO{
		PickaxePrice:     pickaxeProce,
		VentilationPrice: ventilationPrice,
		TrolleysPrice:    trolleysPrice,
	}
}
