package main

import "fmt"

// =============================================================================
// STATE PATTERN — VENDING MACHINE (Go translation of the Java version)
// =============================================================================
//
// WHY THIS PATTERN EXISTS:
// Without it, VendingMachine.selectItem() would be one giant function full of
// "if currentState == NO_COIN { ... } else if currentState == HAS_COIN { ... }"
// branches. Every new state (say, MAINTENANCE_MODE) would mean touching every
// single method and adding another branch everywhere. That violates the
// Open/Closed Principle (O in SOLID): the class isn't closed for modification.
//
// The State pattern's trick: instead of the context asking "what state am I
// in, so what should I do?", it just says "do your thing" to whatever state
// object currently sits in `currentState`. Each state object contains ONLY the
// logic relevant to itself. Adding a new state = adding a new type that
// satisfies the interface — zero changes to existing states. That's Open/Closed
// in practice, and it's also Single Responsibility: each state struct owns
// exactly one state's behavior, nothing more.

// -----------------------------------------------------------------------------
// VendingState — the "abstract class" from the Java code, translated to Go.
// -----------------------------------------------------------------------------
// In Java this was `interface VendingState`, and each concrete state used
// `implements VendingState` explicitly. Go has NO "implements" keyword at all.
// Go uses STRUCTURAL TYPING (aka duck typing, but enforced at compile time):
// if a type has all the methods an interface requires, with matching
// signatures, it satisfies that interface automatically. Nobody declares the
// relationship — the compiler just checks it. This is why you'll never see
// "implements" in idiomatic Go; the UML arrow from NoCoinState -> VendingState
// exists only in your diagram, not in the code.
//
// Every method here returns a VendingState. That return value IS the state
// transition. "Stay in same state" = return yourself. "Transition" = return
// a different state singleton. The context (VendingMachine) just assigns
// whatever comes back to currentState — it never contains transition logic
// itself, which keeps that logic where it belongs: inside each state.
type VendingState interface {
	InsertCoin(m *VendingMachine, coin int) VendingState
	SelectItem(m *VendingMachine) VendingState
	Dispense(m *VendingMachine) VendingState
	ReturnCoin(m *VendingMachine) VendingState
	Refill(m *VendingMachine, quantity int) VendingState
	Name() string
}

// -----------------------------------------------------------------------------
// State singletons
// -----------------------------------------------------------------------------
// The Java version stored one instance of each state AS A FIELD on
// VendingMachine (noCoinState, hasCoinState, ...) with getter methods, purely
// so it could hand out the same shared instance every time instead of
// allocating a new NoCoinState object on every transition. That's a form of
// the Flyweight idea: these state objects carry no per-instance data (no
// fields), so there is zero reason for more than one of each to exist.
//
// In Go we get the same benefit more simply: package-level variables. Since
// these structs are empty (`struct{}`), Go doesn't even allocate real memory
// for them at the pointer level in any meaningful sense — but the real win is
// semantic: it signals "these are shared, stateless singletons" instead of
// tucking them away as private fields on the context, which was really just
// working around Java not having package-level variables in the way Go does.
var (
	noCoinStateInstance   = &NoCoinState{}
	hasCoinStateInstance  = &HasCoinState{}
	dispenseStateInstance = &DispenseState{}
	soldOutStateInstance  = &SoldOutState{}
)

// -----------------------------------------------------------------------------
// VendingMachine — the "Context" in State-pattern terminology.
// -----------------------------------------------------------------------------
// The Context's entire job is:
//  1. Hold a reference to "current state."
//  2. On every public action, delegate to that state and store whatever
//     state comes back.
//
// It does NOT know what NoCoinState or HasCoinState actually do internally —
// that's encapsulation. VendingMachine only knows the VendingState interface.
// This is Dependency Inversion (the D in SOLID) in the same spirit as your
// io.Writer injection: the context depends on an abstraction (the interface),
// not on concrete state types.
type VendingMachine struct {
	currentState VendingState
	itemCount    int
	itemPrice    int
	insertedCoin int
}

// NewVendingMachine is Go's constructor-function convention. Go has no
// constructors as a language feature — "New<Type>" returning a pointer is the
// idiom everyone recognizes, playing the same role java's `new VendingMachine(...)` did.
func NewVendingMachine(itemCount, itemPrice int) *VendingMachine {
	m := &VendingMachine{
		itemCount: itemCount,
		itemPrice: itemPrice,
	}
	// Initial state depends on whether we start with stock — same guard
	// clause as the Java constructor.
	if itemCount > 0 {
		m.currentState = noCoinStateInstance
	} else {
		m.currentState = soldOutStateInstance
	}
	return m
}

// --- Public actions: pure delegation, no branching logic ever appears here ---
// Notice the shape is identical for all five: call the same-named method on
// currentState, passing `m` (itself) so the state can read/mutate the
// machine's data, then store the returned state. This is the one pattern you
// should be able to recite cold in an interview: "the context never asks what
// state it's in — it just asks the state to act, and reassigns based on the
// result."

func (m *VendingMachine) InsertCoin(coin int) {
	m.currentState = m.currentState.InsertCoin(m, coin)
}

func (m *VendingMachine) SelectItem() {
	m.currentState = m.currentState.SelectItem(m)
}

func (m *VendingMachine) Dispense() {
	m.currentState = m.currentState.Dispense(m)
}

func (m *VendingMachine) ReturnCoin() {
	m.currentState = m.currentState.ReturnCoin(m)
}

func (m *VendingMachine) Refill(quantity int) {
	m.currentState = m.currentState.Refill(m, quantity)
}

// PrintStatus is read-only, so it's on the context directly — states don't
// need to know how to print machine status, that's not their responsibility.
func (m *VendingMachine) PrintStatus() {
	fmt.Println("\n--- Vending Machine Status ---")
	fmt.Printf("Items remaining: %d\n", m.itemCount)
	fmt.Printf("Inserted coin: Rs %d\n", m.insertedCoin)
	fmt.Printf("Current state: %s\n\n", m.currentState.Name())
}

// --- Data access methods ---
// The Java version had public getters/setters (getItemCount, setInsertedCoin,
// etc.) so that state objects — which live in *separate classes* — could
// still read/mutate the context's private fields without those fields being
// fully public. Go has no "private to class, public via getter" idiom;
// visibility in Go is per-PACKAGE, not per-type. Since NoCoinState,
// HasCoinState etc. live in the SAME package as VendingMachine here, they
// could technically reach into unexported fields directly. We still expose
// these as methods rather than exported fields for two real reasons:
//  1. It documents intent — "these are the operations states are allowed to
//     perform," not "poke any field you want."
//  2. If VendingMachine ever needs validation (e.g. reject negative coin
//     values) you add it in one method instead of hunting every call site.
func (m *VendingMachine) ItemCount() int           { return m.itemCount }
func (m *VendingMachine) DecrementItemCount()      { m.itemCount-- }
func (m *VendingMachine) IncrementItemCount(n int) { m.itemCount += n }
func (m *VendingMachine) InsertedCoin() int        { return m.insertedCoin }
func (m *VendingMachine) SetInsertedCoin(c int)    { m.insertedCoin = c }
func (m *VendingMachine) AddCoin(c int)            { m.insertedCoin += c }
func (m *VendingMachine) Price() int               { return m.itemPrice }

// =============================================================================
// CONCRETE STATES
// =============================================================================
// Each is an empty struct (`struct{}`) — it carries no data of its own, only
// behavior. That's exactly why the singleton pattern above makes sense: two
// NoCoinState values are indistinguishable, so why allocate more than one?

// --- NoCoinState: waiting for money ---
type NoCoinState struct{}

func (s *NoCoinState) InsertCoin(m *VendingMachine, coin int) VendingState {
	m.SetInsertedCoin(coin)
	fmt.Printf("Coin inserted. Current balance: Rs %d\n", coin)
	return hasCoinStateInstance // transition: money is in, move to HasCoin
}

func (s *NoCoinState) SelectItem(m *VendingMachine) VendingState {
	fmt.Println("Please insert coin first!")
	return noCoinStateInstance // invalid action here — stay put
}

func (s *NoCoinState) Dispense(m *VendingMachine) VendingState {
	fmt.Println("Please insert coin and select item first!")
	return noCoinStateInstance
}

func (s *NoCoinState) ReturnCoin(m *VendingMachine) VendingState {
	fmt.Println("No coin to return!")
	return noCoinStateInstance
}

func (s *NoCoinState) Refill(m *VendingMachine, quantity int) VendingState {
	fmt.Println("Items refilling")
	m.IncrementItemCount(quantity)
	return noCoinStateInstance // refill is legal here, no transition needed
}

func (s *NoCoinState) Name() string { return "NO_COIN" }

// --- HasCoinState: money in, waiting for item selection ---
type HasCoinState struct{}

func (s *HasCoinState) InsertCoin(m *VendingMachine, coin int) VendingState {
	m.AddCoin(coin) // topping up, not replacing — user can insert multiple coins
	fmt.Printf("Additional coin inserted. Current balance: Rs %d\n", m.InsertedCoin())
	return hasCoinStateInstance
}

func (s *HasCoinState) SelectItem(m *VendingMachine) VendingState {
	if m.InsertedCoin() >= m.Price() {
		fmt.Println("Item selected. Dispensing...")
		if change := m.InsertedCoin() - m.Price(); change > 0 {
			fmt.Printf("Change returned: Rs %d\n", change)
		}
		m.SetInsertedCoin(0) // balance consumed, reset before next customer
		return dispenseStateInstance
	}
	needed := m.Price() - m.InsertedCoin()
	fmt.Printf("Insufficient funds. Need Rs %d more.\n", needed)
	return hasCoinStateInstance // not enough money yet — stay, don't lose the coin
}

func (s *HasCoinState) Dispense(m *VendingMachine) VendingState {
	fmt.Println("Please select an item first!")
	return hasCoinStateInstance
}

func (s *HasCoinState) ReturnCoin(m *VendingMachine) VendingState {
	fmt.Printf("Coin returned: Rs %d\n", m.InsertedCoin())
	m.SetInsertedCoin(0)
	return noCoinStateInstance // customer backed out — reset to start
}

func (s *HasCoinState) Refill(m *VendingMachine, quantity int) VendingState {
	fmt.Println("Can't refill in this state")
	return hasCoinStateInstance // business rule: no refilling mid-transaction
}

func (s *HasCoinState) Name() string { return "HAS_COIN" }

// --- DispenseState: item is being handed over ---
type DispenseState struct{}

func (s *DispenseState) InsertCoin(m *VendingMachine, coin int) VendingState {
	fmt.Printf("Please wait, already dispensing item. Coin returned: Rs %d\n", coin)
	return dispenseStateInstance
}

func (s *DispenseState) SelectItem(m *VendingMachine) VendingState {
	fmt.Println("Already dispensing item. Please wait.")
	return dispenseStateInstance
}

func (s *DispenseState) Dispense(m *VendingMachine) VendingState {
	fmt.Println("Item dispensed!")
	m.DecrementItemCount()
	if m.ItemCount() > 0 {
		return noCoinStateInstance // stock left — ready for the next customer
	}
	fmt.Println("Machine is now sold out!")
	return soldOutStateInstance // that was the last one
}

func (s *DispenseState) ReturnCoin(m *VendingMachine) VendingState {
	fmt.Println("Cannot return coin while dispensing item!")
	return dispenseStateInstance
}

func (s *DispenseState) Refill(m *VendingMachine, quantity int) VendingState {
	fmt.Println("Can't refill in this state")
	return dispenseStateInstance
}

func (s *DispenseState) Name() string { return "DISPENSING" }

// --- SoldOutState: no stock ---
type SoldOutState struct{}

func (s *SoldOutState) InsertCoin(m *VendingMachine, coin int) VendingState {
	fmt.Printf("Machine is sold out. Coin returned: Rs %d\n", coin)
	return soldOutStateInstance
}

func (s *SoldOutState) SelectItem(m *VendingMachine) VendingState {
	fmt.Println("Machine is sold out!")
	return soldOutStateInstance
}

func (s *SoldOutState) Dispense(m *VendingMachine) VendingState {
	fmt.Println("Machine is sold out!")
	return soldOutStateInstance
}

func (s *SoldOutState) ReturnCoin(m *VendingMachine) VendingState {
	fmt.Println("Machine is sold out. No coin inserted.")
	return soldOutStateInstance
}

func (s *SoldOutState) Refill(m *VendingMachine, quantity int) VendingState {
	fmt.Println("Items refilling")
	m.IncrementItemCount(quantity)
	return noCoinStateInstance // restocked — back to accepting customers
}

func (s *SoldOutState) Name() string { return "SOLD_OUT" }

// =============================================================================
// main — same walkthrough scenario as the Java version
// =============================================================================
func main() {
	fmt.Println("=== Water Bottle VENDING MACHINE ===")

	itemCount := 2
	itemPrice := 20

	machine := NewVendingMachine(itemCount, itemPrice)
	machine.PrintStatus()

	fmt.Println("1. Trying to select item without coin:")
	machine.SelectItem()
	machine.PrintStatus()

	fmt.Println("2. Inserting coin:")
	machine.InsertCoin(10)
	machine.PrintStatus()

	fmt.Println("3. Selecting item with insufficient funds:")
	machine.SelectItem()
	machine.PrintStatus()

	fmt.Println("4. Adding more coins:")
	machine.InsertCoin(10)
	machine.PrintStatus()

	fmt.Println("5. Selecting item now:")
	machine.SelectItem()
	machine.PrintStatus()

	fmt.Println("6. Dispensing item:")
	machine.Dispense()
	machine.PrintStatus()

	fmt.Println("7. Buying last item:")
	machine.InsertCoin(20)
	machine.SelectItem()
	machine.Dispense()
	machine.PrintStatus()

	fmt.Println("8. Trying to use sold out machine:")
	machine.InsertCoin(5)

	fmt.Println("9. Refilling sold out machine:")
	machine.Refill(2)
	machine.PrintStatus()
}
