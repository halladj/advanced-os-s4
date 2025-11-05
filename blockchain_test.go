package main

import "testing"

func TestBlockchainIntegrity(t *testing.T) {
	bc := NewBlockchain()
	bc.AddBlock("First block")
	bc.AddBlock("Second block")

	if !bc.IsValid() {
		t.Errorf("Expected blockchain to be valid")
	}
}

func TestConcurrentAdd(t *testing.T) {
	bc := NewBlockchain()

	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func(i int) {
			bc.AddBlock("Block from miner")
			done <- true
		}(i)
	}

	for i := 0; i < 10; i++ {
		<-done
	}

	if !bc.IsValid() {
		t.Errorf("Blockchain invalid after concurrent additions")
	}
}
