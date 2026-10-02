package equipment

import "fmt"

type EquipmentType string

const (
	EquipmentTypePickaxe     EquipmentType = "pickaxe"
	EquipmentTypeVentilation EquipmentType = "ventilation"
	EquipmentTypeTrolleys    EquipmentType = "trolleys"
)

const (
	PickaxeCost     int64 = 3000
	VentilationCost       = 15000
	TrolleysCost    int64 = 50000
)

type Equipment struct {
	pickaxe     bool
	ventilation bool
	trolleys    bool
}

func NewEquipment() Equipment {
	return Equipment{}
}

func (e *Equipment) BuyPickaxe() {
	e.pickaxe = true
	fmt.Println("the pickaxe was bought")
}

func (e *Equipment) BuyVentilation() {
	e.ventilation = true
	fmt.Println("the ventilation was bought")
}

func (e *Equipment) BuyTrolleys() {
	e.trolleys = true
	fmt.Println("the trolleys were bought")
}

func (e *Equipment) PickaxeBought() bool {
	return e.pickaxe
}

func (e *Equipment) VentilationBought() bool {
	return e.ventilation
}

func (e *Equipment) TrolleysBought() bool {
	return e.trolleys
}

func (e *Equipment) AllBought() bool {
	return e.PickaxeBought() && e.VentilationBought() && e.TrolleysBought()
}
