package main

import "fmt"

// Enum with Custom Values

// 2. Enum with custom starting value
type Status int

const (
	Pending   Status = iota + 100 // 100
	Active                        // 101
	Suspended                     // 102
	Deleted                       // 103
)

func (s Status) String() string {
	return [...]string{"Pending", "Active", "Suspended", "Deleted"}[s-100]
}

// 3. Enum with specific values (not sequential)
type HTTPStatus int

const (
	OK       HTTPStatus = 200
	Created  HTTPStatus = 201
	Accepted HTTPStatus = 202

	BadRequest   HTTPStatus = 400
	Unauthorized HTTPStatus = 401
	Forbidden    HTTPStatus = 403
	NotFound     HTTPStatus = 404

	InternalServerError HTTPStatus = 500
	BadGateway          HTTPStatus = 502
)

func (hs HTTPStatus) String() string {
	switch hs {
	case OK:
		return "OK"
	case Created:
		return "Created"
	case Accepted:
		return "Accepted"
	case BadRequest:
		return "Bad Request"
	case Unauthorized:
		return "Unauthorized"
	case Forbidden:
		return "Forbidden"
	case NotFound:
		return "Not Found"
	case InternalServerError:
		return "Internal Server Error"
	case BadGateway:
		return "Bad Gateway"
	default:
		return fmt.Sprintf("Unknown Status: %d", hs)
	}
}

// Method on enum
func (hs HTTPStatus) IsSuccess() bool {
	return hs >= 200 && hs < 300
}

func (hs HTTPStatus) IsError() bool {
	return hs >= 400
}

func main() {
	// Custom starting value
	userStatus := Active
	fmt.Printf("User status: %s (code: %d)\n", userStatus, userStatus)

	// HTTP Status enum
	respStatus := NotFound
	fmt.Printf("HTTP Status: %s (%d)\n", respStatus, respStatus)
	fmt.Printf("Is success? %v\n", respStatus.IsSuccess())
	fmt.Printf("Is error? %v\n", respStatus.IsError())

	okStatus := OK
	fmt.Printf("\nHTTP Status OK: %s\n", okStatus)
	fmt.Printf("Is success? %v\n", okStatus.IsSuccess())
}
