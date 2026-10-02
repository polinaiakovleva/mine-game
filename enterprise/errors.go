package enterprise

import "errors"

var ErrUnknownMinerClass = errors.New("unknowm miner class")
var ErrUnknownEquipmentType = errors.New("unknown equipment type")
var ErrInsufficientFunds = errors.New("insifficient funds")
var ErrNotAllEquipmentPurchased = errors.New("not all equipment is bought")
