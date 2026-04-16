package main

import (
	"fmt"
)

//  Enum with validation and iteration support

type Planet int

const (
	Mercury Planet = iota + 1
	Venus
	Earth
	Mars
	Jupiter
	Saturn
	Uranus
	Neptune
	// Pluto // Sorry, Pluto :(
)

var planetNames = map[Planet]string{
	Mercury: "Mercury",
	Venus:   "Venus",
	Earth:   "Earth",
	Mars:    "Mars",
	Jupiter: "Jupiter",
	Saturn:  "Saturn",
	Uranus:  "Uranus",
	Neptune: "Neptune",
}

var planetDistances = map[Planet]float64{ // in million km
	Mercury: 57.9,
	Venus:   108.2,
	Earth:   149.6,
	Mars:    227.9,
	Jupiter: 778.5,
	Saturn:  1432.0,
	Uranus:  2867.0,
	Neptune: 4515.0,
}

func (p Planet) String() string {
	if name, ok := planetNames[p]; ok {
		return name
	}
	return "Unknown Planet"
}

func (p Planet) IsValid() bool {
	_, ok := planetNames[p]
	return ok
}

func (p Planet) DistanceFromSun() float64 {
	if dist, ok := planetDistances[p]; ok {
		return dist
	}
	return 0
}

// Get all planet values
func AllPlanets() []Planet {
	return []Planet{
		Mercury,
		Venus,
		Earth,
		Mars,
		Jupiter,
		Saturn,
		Uranus,
		Neptune,
	}
}

// 8. Enum with descriptive information
type LogLevel struct {
	value  int
	name   string
	syslog int
}

var (
	LogDebug = LogLevel{value: 0, name: "DEBUG", syslog: 7}
	LogInfo  = LogLevel{value: 1, name: "INFO", syslog: 6}
	LogWarn  = LogLevel{value: 2, name: "WARN", syslog: 4}
	LogError = LogLevel{value: 3, name: "ERROR", syslog: 3}
	LogFatal = LogLevel{value: 4, name: "FATAL", syslog: 2}
)

var logLevels = []LogLevel{LogDebug, LogInfo, LogWarn, LogError, LogFatal}

func (l LogLevel) String() string {
	return l.name
}

func (l LogLevel) Value() int {
	return l.value
}

func (l LogLevel) SyslogPriority() int {
	return l.syslog
}

func ParseLogLevel(name string) (LogLevel, error) {
	for _, level := range logLevels {
		if level.name == name {
			return level, nil
		}
	}
	return LogDebug, fmt.Errorf("invalid log level: %s", name)
}

func main() {
	// Planet enum with validation
	earth := Earth
	fmt.Printf("Planet: %s\n", earth)
	fmt.Printf("Distance from Sun: %.1f million km\n", earth.DistanceFromSun())
	fmt.Printf("Is valid planet? %v\n", earth.IsValid())

	// Try invalid planet
	invalidPlanet := Planet(100)
	fmt.Printf("\nPlanet 100: %s\n", invalidPlanet)
	fmt.Printf("Is valid? %v\n", invalidPlanet.IsValid())

	// Iterate through all planets
	fmt.Println("\nAll planets and their distances:")
	for _, planet := range AllPlanets() {
		fmt.Printf("  %-10s %.1f million km\n", planet, planet.DistanceFromSun())
	}

	// LogLevel enum
	level := LogInfo
	fmt.Printf("\nLog Level: %s (value: %d, syslog: %d)\n",
		level, level.Value(), level.SyslogPriority())

	parsedLevel, err := ParseLogLevel("ERROR")
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Printf("Parsed level: %s\n", parsedLevel)
	}
}
