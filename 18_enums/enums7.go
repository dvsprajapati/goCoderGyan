package main

import (
	"fmt"
	"strings"
)

// Best Practice 1: Always include String() method
type Priority int

const (
	PriorityLow Priority = iota
	PriorityNormal
	PriorityHigh
	PriorityCritical
)

func (p Priority) String() string {
	switch p {
	case PriorityLow:
		return "Low"
	case PriorityNormal:
		return "Normal"
	case PriorityHigh:
		return "High"
	case PriorityCritical:
		return "Critical"
	default:
		return "Unknown"
	}
}

// Best Practice 2: Validate input
func ParsePriority(s string) (Priority, error) {
	switch strings.ToLower(s) {
	case "low":
		return PriorityLow, nil
	case "normal", "medium":
		return PriorityNormal, nil
	case "high":
		return PriorityHigh, nil
	case "critical", "urgent":
		return PriorityCritical, nil
	default:
		return PriorityNormal, fmt.Errorf("invalid priority: %s", s)
	}
}

// Best Practice 3: Provide AllValues() function
func AllPriorities() []Priority {
	return []Priority{
		PriorityLow,
		PriorityNormal,
		PriorityHigh,
		PriorityCritical,
	}
}

// Best Practice 4: Use iota with expressions
type FilePermission int

const (
	ReadOnly  FilePermission         = 1 << iota // 1
	WriteOnly                                    // 2
	ReadWrite = ReadOnly | WriteOnly             // 3
	Execute                                      // 4
	AllPerms  = ReadWrite | Execute              // 7
)

// Best Practice 5: Document enum values
type LogCategory int

const (
	// System logs for infrastructure events
	CategorySystem LogCategory = iota

	// Application logs for business logic
	CategoryApplication

	// Security logs for auth/access events
	CategorySecurity

	// Audit logs for compliance
	CategoryAudit

	// Performance logs for metrics
	CategoryPerformance
)

func (lc LogCategory) String() string {
	return [...]string{
		"SYSTEM",
		"APPLICATION",
		"SECURITY",
		"AUDIT",
		"PERFORMANCE",
	}[lc]
}

func main() {
	// Demonstrate best practices
	priority := PriorityHigh
	fmt.Printf("Priority: %s\n", priority)

	// Parse from string
	parsedPriority, err := ParsePriority("critical")
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Printf("Parsed priority: %s\n", parsedPriority)
	}

	// Iterate all values
	fmt.Println("\nAll priority levels:")
	for _, p := range AllPriorities() {
		fmt.Printf("  %s\n", p)
	}

	// File permissions
	fmt.Printf("\nReadWrite permission: %b\n", ReadWrite)
	fmt.Printf("AllPerms: %b\n", AllPerms)

	// Documented enum
	fmt.Println("\nLog Categories:")
	for i := CategorySystem; i <= CategoryPerformance; i++ {
		fmt.Printf("  %s\n", i)
	}
}
