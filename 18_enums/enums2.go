package main

import (
	"fmt"
	"strings"
)

// 4. Rich enum with additional data
type Color struct {
	name string
	hex  string
	rgb  [3]int
}

// Enum values as constants
var (
	Red = Color{
		name: "Red",
		hex:  "#FF0000",
		rgb:  [3]int{255, 0, 0},
	}

	Green = Color{
		name: "Green",
		hex:  "#00FF00",
		rgb:  [3]int{0, 255, 0},
	}

	Blue = Color{
		name: "Blue",
		hex:  "#0000FF",
		rgb:  [3]int{0, 0, 255},
	}

	Black = Color{
		name: "Black",
		hex:  "#000000",
		rgb:  [3]int{0, 0, 0},
	}

	White = Color{
		name: "White",
		hex:  "#FFFFFF",
		rgb:  [3]int{255, 255, 255},
	}
)

// Method on Color
func (c Color) String() string {
	return fmt.Sprintf("%s (%s)", c.name, c.hex)
}

func (c Color) IsDark() bool {
	// Simple brightness calculation
	brightness := (c.rgb[0]*299 + c.rgb[1]*587 + c.rgb[2]*114) / 1000
	return brightness < 128
}

// 5. Enum with constructor validation
type UserRole string

const (
	RoleAdmin  UserRole = "admin"
	RoleEditor UserRole = "editor"
	RoleViewer UserRole = "viewer"
	RoleGuest  UserRole = "guest"
)

func ParseUserRole(s string) (UserRole, error) {
	switch strings.ToLower(s) {
	case string(RoleAdmin):
		return RoleAdmin, nil
	case string(RoleEditor):
		return RoleEditor, nil
	case string(RoleViewer):
		return RoleViewer, nil
	case string(RoleGuest):
		return RoleGuest, nil
	default:
		return "", fmt.Errorf("invalid role: %s", s)
	}
}

func (r UserRole) Permissions() []string {
	switch r {
	case RoleAdmin:
		return []string{"read", "write", "delete", "manage_users"}
	case RoleEditor:
		return []string{"read", "write"}
	case RoleViewer:
		return []string{"read"}
	case RoleGuest:
		return []string{"read_public"}
	default:
		return []string{}
	}
}

func main() {
	// Rich enum example
	fmt.Println("Colors:")
	fmt.Printf("Red: %s, Dark? %v\n", Red, Red.IsDark())
	fmt.Printf("White: %s, Dark? %v\n", White, White.IsDark())

	// String enum with methods
	role, err := ParseUserRole("admin")
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Printf("\nRole: %s\n", role)
		fmt.Printf("Permissions: %v\n", role.Permissions())
	}

	// Try invalid role
	invalidRole, err := ParseUserRole("superuser")
	if err != nil {
		fmt.Printf("\nError parsing role: %v\n", err)
	} else {
		fmt.Printf("Invalid role parsed: %s\n", invalidRole)
	}
}
