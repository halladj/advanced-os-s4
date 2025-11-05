package main

import (
	"fmt"
	"sync"
)

func main() {
	bc := NewBlockchain()

	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 3; j++ {
				data := fmt.Sprintf("Miner %d - Block %d", id, j)
				bc.AddBlock(data)
			}
		}(i)
	}
	wg.Wait()

	fmt.Println("Blockchain created:")
	for _, block := range bc.blocks {
		fmt.Printf("[%d] %s | PrevHash: %.8s | Hash: %.8s\n",
			block.Index, block.Data, block.PrevHash, block.Hash)
	}

	fmt.Println("Chain valid?", bc.IsValid())
}
