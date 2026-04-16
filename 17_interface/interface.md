Def: In Go, an interface  is a type that defines a set of method signatures.
any type that implements all the methods defined in the interface is said to satisfy the interface. no explicit declaration needed.

another def: In Go, an interface defines a set of method signatures, and any type that implements those methods automatically satisfies the interface.

What Interfaces Really Are
An interface in Go is a contract that specifies a set of methods. But more fundamentally, it's a data type that can hold any value that implements those methods.


Memory Layout (How Interfaces Work Under the Hood)
An interface value is two words (16 bytes on 64-bit machines):

┌─────────────────────────────────────┐
│         Interface Value             │
├──────────────────┬──────────────────┤
│   Type Pointer   │  Data Pointer    │
│   (itable/type)  │  (actual value)  │
└──────────────────┴──────────────────┘