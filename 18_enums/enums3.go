package main

import "fmt"

//Bitmask Enums (Flags)

// 6. Bitmask enum (flags)
type Permissions int

const (
	Read    Permissions                       = 1 << iota // 1 (0001)
	Write                                                 // 2 (0010)
	Execute                                               // 4 (0100)
	Delete                                                // 8 (1000)
	All     = Read | Write | Execute | Delete             // 15 (1111)
)

func (p Permissions) String() string {
	var result []string

	if p&Read == Read {
		result = append(result, "READ")
	}
	if p&Write == Write {
		result = append(result, "WRITE")
	}
	if p&Execute == Execute {
		result = append(result, "EXECUTE")
	}
	if p&Delete == Delete {
		result = append(result, "DELETE")
	}

	if len(result) == 0 {
		return "NONE"
	}

	return fmt.Sprintf("%s", result)
}

func (p Permissions) Has(perm Permissions) bool {
	return p&perm == perm
}

func (p *Permissions) Add(perm Permissions) {
	*p |= perm
}

func (p *Permissions) Remove(perm Permissions) {
	*p &^= perm // AND NOT
}

func main() {
	// Bitmask enum
	var userPerms Permissions
	userPerms.Add(Read)
	userPerms.Add(Write)

	fmt.Printf("User permissions: %s (%b)\n", userPerms, userPerms)
	fmt.Printf("Has READ? %v\n", userPerms.Has(Read))
	fmt.Printf("Has EXECUTE? %v\n", userPerms.Has(Execute))

	// Add more permissions
	userPerms.Add(Execute)
	fmt.Printf("\nAfter adding EXECUTE: %s\n", userPerms)

	// Remove permission
	userPerms.Remove(Write)
	fmt.Printf("After removing WRITE: %s\n", userPerms)

	// Admin has all permissions
	adminPerms := All
	fmt.Printf("\nAdmin permissions: %s (%b)\n", adminPerms, adminPerms)

	// Check multiple permissions at once
	requiredPerms := Read | Write
	fmt.Printf("User has READ|WRITE? %v\n", userPerms.Has(requiredPerms))
}
