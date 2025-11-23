package main

import (
	"bufio"
	"fmt"
	"os"
	"parkinglot/parking"
	"strconv"
	"strings"
)

func printHelp() {
	fmt.Println("\nAvailable Commands:")
	fmt.Println("  create_parking_lot {capacity} - Creates a new parking lot with a given capacity.")
	fmt.Println("  park {car_number} - Parks a car and allocates a slot.")
	fmt.Println("  leave {car_number} {hours} - A car leaves the parking lot after a number of hours.")
	fmt.Println("  status - Shows the current status of the parking lot.")
	fmt.Println("  help - Shows this help message.")
	fmt.Println("  exit - Exits the application.")
	fmt.Println("")
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	var parkingLot *parking.ParkingLot

	fmt.Println("Parking Lot Command Line Interface")
	fmt.Println("--------------------------------")

	printHelp()

	for {
		fmt.Print("> ")
		scanner.Scan()
		line := scanner.Text()

		parts := strings.Fields(line)

		if len(parts) == 0 {
			continue
		}

		command := strings.ToLower(parts[0])

		switch command {
		case "exit":
			fmt.Println("Exiting program.")
			return

		case "create_parking_lot":
			if len(parts) < 2 {
				fmt.Println("Error: Missing capacity. Usage: create_parking_lot {capacity}")
				continue
			}
			capacity, err := strconv.Atoi(parts[1])
			if err != nil {
				fmt.Printf("Error: Invalid capacity '%s'. It must be a number.\n", parts[1])
				continue
			}
			if capacity <= 0 {
				fmt.Println("Error: Parking lot capacity must be greater than 0.")
				continue
			}
			parkingLot = parking.NewParkingLot(capacity)

		case "park":
			if parkingLot == nil {
				fmt.Println("Error: Parking lot is not created yet. Use 'create_parking_lot' first.")
				continue
			}
			if len(parts) < 2 {
				fmt.Println("Error: Missing registration number. Usage: park {car_number}")
				continue
			}
			parkingLot.Park(parts[1])

		case "leave":
			if parkingLot == nil {
				fmt.Println("Error: Parking lot is not created yet. Use 'create_parking_lot' first.")
				continue
			}
			if len(parts) < 3 {
				fmt.Println("Error: Missing arguments. Usage: leave {car_number} {hours}")
				continue
			}
			hours, err := strconv.Atoi(parts[2])
			if err != nil {
				fmt.Printf("Error: Invalid hours '%s'. It must be a number.\n", parts[2])
				continue
			}
			if hours <= 0 {
				fmt.Println("Error: Parking duration (hours) must be greater than 0.")
				continue
			}
			parkingLot.Leave(parts[1], hours)

		case "status":
			if parkingLot == nil {
				fmt.Println("Error: Parking lot is not created yet. Use 'create_parking_lot' first.")
				continue
			}
			parkingLot.Status()

		case "help":
			printHelp()

		default:
			fmt.Printf("Unknown command: '%s'. Type 'help' to see available commands.\n", command)
		}
	}
}
