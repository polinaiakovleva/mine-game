package api

import (
	input_dto "MineGame/api/dto/input"
	output_dto "MineGame/api/dto/output"
	"MineGame/enterprise"
	"MineGame/enterprise/equipment"
	"MineGame/enterprise/miners"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

type HTTPHandlers struct {
	enterprise *enterprise.Enterprise

	closeServer func() error
}

func NewHTTPHandlers(e *enterprise.Enterprise) *HTTPHandlers {
	return &HTTPHandlers{
		enterprise: e,
	}
}

func (h *HTTPHandlers) SetCloseServerFunc(f func() error) {
	h.closeServer = f
}

func (h *HTTPHandlers) HandleCreateNewMiner(w http.ResponseWriter, r *http.Request) {
	var minerDTO input_dto.MinerDto
	if err := json.NewDecoder(r.Body).Decode(&minerDTO); err != nil {
		http.Error(
			w,
			NewErrorDTO(err).ToString(),
			http.StatusBadRequest,
		)
		return
	}

	minerClass := miners.MinerClass(minerDTO.MinerClass)

	miner, err := h.enterprise.HireMiner(minerClass)
	if err != nil {
		errDTO := NewErrorDTO(err)

		if errors.Is(err, enterprise.ErrInsufficientFunds) {
			http.Error(w, errDTO.ToString(), http.StatusForbidden)
		} else if errors.Is(err, enterprise.ErrUnknownMinerClass) {
			http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		} else {
			http.Error(w, errDTO.ToString(), http.StatusInternalServerError)
		}
		return
	}

	b, err := json.MarshalIndent(miner.Info(), "", "	")
	if err != nil {
		panic(err)
	}

	if _, err := w.Write(b); err != nil {
		fmt.Println("failed to write http response:", err)
	}
}

func (h *HTTPHandlers) HandleGetMiners(w http.ResponseWriter, r *http.Request) {
	minerClass := r.URL.Query().Get("type")
	if minerClass != "" {
		minersByClass := h.enterprise.GetMinersByClass(miners.MinerClass(minerClass))
		outDTO := output_dto.NewMinersByClassDTO(minersByClass)

		b, err := json.MarshalIndent(outDTO, "", "	")
		if err != nil {
			panic(err)
		}

		if _, err := w.Write(b); err != nil {
			fmt.Println("failed to write http response:", err)
		}
		return
	}

	allMiners := h.enterprise.GetAllMiners()
	outDTO := output_dto.NewAllMinersDTO(allMiners)

	b, err := json.MarshalIndent(outDTO, "", "	")
	if err != nil {
		panic(err)
	}

	if _, err := w.Write(b); err != nil {
		fmt.Println("failed to write http response:", err)
	}
}

func (h *HTTPHandlers) HandleGetMinersSalaries(w http.ResponseWriter, r *http.Request) {
	minersSalariesOutputDTO := output_dto.NewMinersSalaryDTO(
		miners.SmallMinerSalary,
		miners.NormalMinerSalary,
		miners.StrongMinerSalary,
	)

	b, err := json.MarshalIndent(minersSalariesOutputDTO, "", "    ")
	if err != nil {
		panic(err)
	}

	if _, err := w.Write(b); err != nil {
		fmt.Println("failed to write http response:", err)
	}
}

func (h *HTTPHandlers) HandleBuyEquipment(w http.ResponseWriter, r *http.Request) {
	var equipmentInputDTO input_dto.EquipmentDTO
	if err := json.NewDecoder(r.Body).Decode(&equipmentInputDTO); err != nil {
		http.Error(
			w,
			NewErrorDTO(err).ToString(),
			http.StatusBadRequest,
		)
		return
	}

	equipmentType := equipment.EquipmentType(equipmentInputDTO.EquipmentType)
	equipment, err := h.enterprise.BuyEquipment(equipmentType)
	if err != nil {
		errDTO := NewErrorDTO(err)

		if errors.Is(err, enterprise.ErrInsufficientFunds) {
			http.Error(w, errDTO.ToString(), http.StatusForbidden)
		} else if errors.Is(err, enterprise.ErrUnknownEquipmentType) {
			http.Error(w, errDTO.ToString(), http.StatusBadRequest)
		} else {
			http.Error(w, errDTO.ToString(), http.StatusInternalServerError)
		}

		return
	}

	equipmentOutputDTO := output_dto.NewEquipmentDTO(equipment)
	b, err := json.MarshalIndent(equipmentOutputDTO, "", "	")
	if err != nil {
		panic(err)
	}

	if _, err := w.Write(b); err != nil {
		fmt.Println("failed to write http response:", err)
	}
}

func (h *HTTPHandlers) HandleCheckEquipment(w http.ResponseWriter, r *http.Request) {
	equipment := h.enterprise.GetEquipment()
	equipmentOutputDTO := output_dto.NewEquipmentDTO(equipment)

	b, err := json.MarshalIndent(equipmentOutputDTO, "", "	")
	if err != nil {
		panic(err)
	}

	if _, err := w.Write(b); err != nil {
		fmt.Println("failed to write http response:", err)
	}
}

func (h *HTTPHandlers) HandleGetEquipmentPrices(w http.ResponseWriter, r *http.Request) {
	equipmentProcesOutputDTO := output_dto.NewEquipmentPricesDTO(
		equipment.PickaxeCost,
		equipment.VentilationCost,
		equipment.TrolleysCost,
	)

	b, err := json.MarshalIndent(equipmentProcesOutputDTO, "", "	")
	if err != nil {
		panic(err)
	}

	if _, err := w.Write(b); err != nil {
		fmt.Println("failed to write http response:", err)
	}
}

func (h *HTTPHandlers) HandleGetEnterpriseStatistics(w http.ResponseWriter, r *http.Request) {
	statistics := h.enterprise.GetStatiatics()
	statisticsOutputDTO := output_dto.NewEnterpriseStatisticsDTO(statistics)

	b, err := json.MarshalIndent(statisticsOutputDTO, "", "    ")
	if err != nil {
		panic(err)
	}

	if _, err := w.Write(b); err != nil {
		fmt.Println("failed to write http response:", err)
	}
}

func (h *HTTPHandlers) HandleCompleteGame(w http.ResponseWriter, r *http.Request) {
	statistics, err := h.enterprise.Complete()
	if err != nil {
		errDTO := NewErrorDTO(err)

		if errors.Is(err, enterprise.ErrNotAllEquipmentPurchased) {
			http.Error(w, errDTO.ToString(), http.StatusForbidden)
		} else {
			http.Error(w, errDTO.ToString(), http.StatusInternalServerError)
		}

		return
	}

	statisticsOutputDTO := output_dto.NewEnterpriseStatisticsDTO(statistics)
	b, err := json.MarshalIndent(statisticsOutputDTO, "", "    ")
	if err != nil {
		panic(err)
	}

	if _, err := w.Write(b); err != nil {
		fmt.Println("failed to write http response:", err)
	}

	go func() {
		if err := h.closeServer(); err != nil {
			fmt.Println("failed to closehttp server:", err)
		}
	}()
}
