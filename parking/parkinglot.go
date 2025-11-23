package parking

import "fmt"

const (
	baseCharge              = 10
	baseHours               = 2
	additionalChargePerHour = 10
)

type Slot struct {
	Number   int
	Vehicle  *Vehicle
	Occupied bool
}

type ParkingLot struct {
	capacity int
	slots    []Slot
}

func NewParkingLot(capacity int) *ParkingLot {
	fmt.Printf("Created a parking lot with %d slots\n", capacity)

	slots := make([]Slot, capacity)
	for i := 0; i < capacity; i++ {
		slots[i] = Slot{
			Number:   i + 1,
			Occupied: false,
		}
	}

	return &ParkingLot{
		capacity: capacity,
		slots:    slots,
	}
}

func (p *ParkingLot) Park(registrationNumber string) {
	for i := 0; i < p.capacity; i++ {
		if !p.slots[i].Occupied {
			p.slots[i].Occupied = true
			p.slots[i].Vehicle = &Vehicle{RegistrationNumber: registrationNumber}
			fmt.Printf("Allocated slot number: %d\n", p.slots[i].Number)
			return
		}
	}

	fmt.Println("Sorry, parking lot is full")
}

func (p *ParkingLot) Leave(registrationNumber string, hours int) {
	for i := 0; i < p.capacity; i++ {
		if p.slots[i].Occupied && p.slots[i].Vehicle.RegistrationNumber == registrationNumber {
			slotNumber := p.slots[i].Number

			p.slots[i].Occupied = false
			p.slots[i].Vehicle = nil

			charge := baseCharge
			if hours > baseHours {
				charge += (hours - baseHours) * additionalChargePerHour
			}

			fmt.Printf("Registration number %s with Slot Number %d is free with Charge $%d\n", registrationNumber, slotNumber, charge)
			return
		}
	}

	fmt.Printf("Registration number %s not found\n", registrationNumber)
}

func (p *ParkingLot) Status() {
	fmt.Println("Slot No.  Registration No.")
	for _, slot := range p.slots {
		if slot.Occupied {
			fmt.Printf("%-8d  %s\n", slot.Number, slot.Vehicle.RegistrationNumber)
		}
	}
}
