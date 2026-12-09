package main

import (
    "fmt"
    "sync"
)

func main() {
    var mu sync.RWMutex
    var wg sync.WaitGroup

    balance := 1000

    // Read operation
    wg.Add(1)
    go func() {
        defer wg.Done()

        mu.RLock()
        fmt.Println("Balance:", balance)
        mu.RUnlock()
    }()

    // Write operation
    wg.Add(1)
    go func() {
        defer wg.Done()

        mu.Lock()
        balance += 500
        mu.Unlock()
    }()

    wg.Wait()
}