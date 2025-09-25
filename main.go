package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Slot struct {
	carNumber string
}

type ParkingLot struct {
	size int
	slots []*Slot
}

func createParkingLot(n int) *ParkingLot {
	p := &ParkingLot{}
	p.size = n
	p.slots = make([]*Slot, n)
	return p
}

func park(p *ParkingLot, car string) {
	for i := 0; i < p.size; i++ {
		if p.slots[i] == nil {
			p.slots[i] = &Slot{carNumber: car}
			fmt.Println("Allocated slot number:", i+1)
			return
		}
	}
	fmt.Println("Sorry, parking lot is full")
}

func leave(p *ParkingLot, car string, hours int) {
	for i := 0; i < p.size; i++ {
		if p.slots[i] != nil && p.slots[i].carNumber == car {
			cost := 10
			if hours > 2 {
				cost += (hours - 2) * 10
			}
			fmt.Println("Registration number", car, "with Slot Number", i+1, "is free with Charge $"+strconv.Itoa(cost))
			p.slots[i] = nil
			return
		}
	}
	fmt.Println("Registration number", car, "not found")
}

func status(p *ParkingLot) {
	fmt.Println("Slot No. Registration No.")
	for i := 0; i < p.size; i++ {
		if p.slots[i] != nil {
			fmt.Println(i+1, p.slots[i].carNumber)
		}
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Please give input file")
		return
	}

	file, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Println("Can't open file:", err)
		return
	}
	defer file.Close()

	var lot *ParkingLot
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Split(line, " ")

		if parts[0] == "create_parking_lot" {
			num, _ := strconv.Atoi(parts[1])
			lot = createParkingLot(num)
		} else if parts[0] == "park" {
			park(lot, parts[1])
		} else if parts[0] == "leave" {
			h, _ := strconv.Atoi(parts[2])
			leave(lot, parts[1], h)
		} else if parts[0] == "status" {
			status(lot)
		}
	}
}