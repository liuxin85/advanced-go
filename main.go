package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"
)

type contextKey string

var UserIDKey contextKey = "userID"

var (
	ErrNotImplemented = errors.New("not implemented")
	ErrTruckNotFound  = errors.New("truck not found")
)

type Truck interface {
	LoadCargo() error
	UnloadCargo() error
}

type NormalTruck struct {
	id    string
	cargo int
}

func (t *NormalTruck) LoadCargo() error {
	t.cargo += 1
	return nil

}
func (t *NormalTruck) UnloadCargo() error {
	t.cargo = 0
	return nil
}

type EletricTruck struct {
	id      string
	cargo   int
	battery float64
}

func (e *EletricTruck) LoadCargo() error {
	e.cargo += 1
	e.battery += -1

	return nil
}
func (e *EletricTruck) UnloadCargo() error {
	e.cargo = 0
	e.battery += -1
	return nil
}

// processTruck handles the loading and unloading of a truck
func processTruck(ctx context.Context, truck Truck) error {

	fmt.Printf("Start processing truck %+v\n", truck)

	ctx, cancel := context.WithTimeout(ctx, time.Second*2)
	defer cancel()

	// simulate a long running process
	delay := time.Second * 1
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(delay):
		break
	}

	if err := truck.LoadCargo(); err != nil {
		return fmt.Errorf("Error loading cargo: %w", err)
	}

	if err := truck.UnloadCargo(); err != nil {
		return fmt.Errorf("Error unload cargo: %w", err)
	}
	fmt.Printf("Finished processing truck %+v \n", truck)
	return nil

}

// processFleet demostrates concurrent processing of multiple trucks
func processFleet(ctx context.Context, trucks []Truck) error {
	var wg sync.WaitGroup
	errorsChan := make(chan error, len(trucks))

	for _, t := range trucks {
		wg.Add(1)

		go func(t Truck) {
			if err := processTruck(ctx, t); err != nil {
				errorsChan <- err
			}
			wg.Done()
		}(t)
	}

	wg.Wait()
	close(errorsChan)

	var errs []error
	for err := range errorsChan {
		log.Printf("Error processing truck: %v\n", err)
		errs = append(errs, err)
	}

	if len(errs) > 0 {
		return fmt.Errorf("feet processing had %d errors", len(errs))
	}

	return nil

}

func main() {

	// Maps
	m := make(map[string]int)

	delete(m, "a")

	ctx := context.Background()

	ctx = context.WithValue(ctx, UserIDKey, 42)

	fleet := []Truck{
		&NormalTruck{id: "NT1", cargo: 0},
		&EletricTruck{id: "ET1", cargo: 0, battery: 100},
		&NormalTruck{id: "NT2", cargo: 0},
		&EletricTruck{id: "ET2", cargo: 0, battery: 100},
		&NormalTruck{id: "NT1", cargo: 0},
	}

	// Process all trucks concurrently
	if err := processFleet(ctx, fleet); err != nil {
		fmt.Printf("Error processing fleet: %v\n", err)
		return
	}

	fmt.Println("All trucks processed successsfully!")

}
