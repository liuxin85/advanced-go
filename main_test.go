package main

import (
	"log"
	"testing"
)

func TestMain(t *testing.T) {
	t.Run("processTruck", func(t *testing.T) {
		t.Run("should load and unlaod a truck cargo", func(t *testing.T) {
			nt := &NormalTruck{id: "1", cargo: 54}
			et := &EletricTruck{id: "2"}

			err := processTruck(nt)
			if err != nil {
				log.Fatalf("Error processing truck: %s", err)
			}

			err = processTruck(et)
			if err != nil {
				log.Fatalf("Error processing truck: %s", err)
			}

			// asserting
			if nt.cargo != 0 {
				t.Fatal("Normal truck cargo should be 0")
			}

		})
	})
}
