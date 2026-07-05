package main

// import (
// 	"fmt"
// 	"sync"
// )

// type IVendingMachine interface {
// 	InsertCoin(m *VendingMachine, coins int) IVendingMachine
// 	Dispense(m *VendingMachine) IVendingMachine
// 	SelectItem(m *VendingMachine, qty int) IVendingMachine
// 	Name() string
// }

// var (
// 	noCoinStateInstance   = &NoCoinState{}
// 	HasCoinStateInstance  = &HasCoinState{}
// 	DispenseStateInstance = &Dispense{}
// )

// type VendingMachine struct {
// 	mu           sync.Mutex
// 	coins        int
// 	items        int
// 	price        int
// 	currentState IVendingMachine
// }

// func NewVendingMachine(items, price int) *VendingMachine {
// 	m := &VendingMachine{
// 		items:        items,
// 		price:        price,
// 		currentState: noCoinStateInstance,
// 	}
// 	return m

// }

// func (vm *VendingMachine) InsertCoin(coins int) {
// 	vm.mu.Lock()
// 	defer vm.mu.Unlock()
// 	vm.currentState = vm.currentState.InsertCoin(vm, coins)

// }

// func (vm *VendingMachine) SelectItem(qty int) {
// 	vm.mu.Lock()
// 	defer vm.mu.Unlock()
// 	vm.currentState = vm.currentState.SelectItem(vm, qty)
// }

// func (vm *VendingMachine) Dispense() {
// 	vm.mu.Lock()
// 	defer vm.mu.Unlock()
// 	vm.currentState = vm.currentState.Dispense(vm)
// }

// func (m *VendingMachine) PrintStatus() {
// 	fmt.Println("\n--- Vending Machine Status ---")
// 	fmt.Printf("Items remaining: %d\n", m.items)
// 	fmt.Printf("Inserted coin: Rs %d\n", m.coins)
// 	fmt.Printf("Current state: %s\n\n", m.currentState.Name())
// }

// type NoCoinState struct {
// }

// func (nc *NoCoinState) InsertCoin(vm *VendingMachine, coins int) IVendingMachine {
// 	vm.coins += coins
// 	fmt.Printf("Inserted %v coins,current balance : %v\n", coins, vm.coins)
// 	return HasCoinStateInstance
// }

// func (nc *NoCoinState) SelectItem(vm *VendingMachine, qty int) IVendingMachine {
// 	fmt.Printf("Enter coins before selecting item\n")
// 	return noCoinStateInstance
// }
// func (nc *NoCoinState) Dispense(vm *VendingMachine) IVendingMachine {
// 	fmt.Printf("Enter coins before Dispensing\n")
// 	return noCoinStateInstance
// }

// func (nc *NoCoinState) Name() string { return "NO_COIN" }

// type HasCoinState struct {
// }

// func (nc *HasCoinState) InsertCoin(vm *VendingMachine, coins int) IVendingMachine {
// 	vm.coins += coins
// 	fmt.Printf("%v coins topped up, current balance :%v\n", vm.coins)
// 	return HasCoinStateInstance
// }

// func (nc *HasCoinState) SelectItem(vm *VendingMachine, qty int) IVendingMachine {
// 	if vm.coins >= qty*vm.price {
// 		fmt.Printf("%v item selected, dispensing...\n", qty)
// 		vm.items -= qty
// 		return DispenseStateInstance
// 	}
// 	fmt.Printf("Not enough coins for selected items\n")
// 	return HasCoinStateInstance

// }
// func (nc *HasCoinState) Dispense(vm *VendingMachine) IVendingMachine {
// 	fmt.Printf("Please select an item first\n")
// 	return HasCoinStateInstance
// }

// func (s *HasCoinState) Name() string { return "HAS_COIN" }

// type Dispense struct {
// }

// func (nc *Dispense) InsertCoin(vm *VendingMachine, coins int) IVendingMachine {
// 	fmt.Printf("Please wait, already dispensing item\n")
// 	return DispenseStateInstance
// }

// func (nc *Dispense) SelectItem(vm *VendingMachine, qty int) IVendingMachine {
// 	fmt.Printf("Please wait, already dispensing item\n")
// 	return DispenseStateInstance
// }
// func (nc *Dispense) Dispense(vm *VendingMachine) IVendingMachine {
// 	fmt.Printf("Item dispensed\n")
// 	if vm.coins <= 0 {
// 		vm.coins = 0
// 		return noCoinStateInstance
// 	}
// 	return HasCoinStateInstance
// }
// func (s *Dispense) Name() string { return "DISPENSE" }

// func main() {
// 	m := NewVendingMachine(10, 10)
// 	// m.PrintStatus()
// 	m.InsertCoin(20)
// 	m.SelectItem(1)
// 	// m.PrintStatus()
// 	m.Dispense()

// }
