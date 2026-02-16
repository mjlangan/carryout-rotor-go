// Carryout Rotor Control - Go Port
// Original Python version by Gabe Emerson / Saveitforparts 2024
// Go port by Michael Langan 2026
//
// Controls a Winegard Carryout satellite antenna as an Az/El rotor
// Compatible with Gpredict and other hamlib/rotctld programs

package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"math"
	"net"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.bug.st/serial"
)

var (
	// Command-line flags
	serialPort = flag.String("port", "/dev/ttyUSB0", "Serial port device")
	listenIP   = flag.String("listenip", "127.0.0.1", "IP address to listen on")
	listenPort = flag.Int("listen", 4533, "TCP port to listen on")
	debug      = flag.Bool("debug", false, "Enable debug output showing serial communication")

	// Global position tracking
	currentAz float64 = 0.0
	currentEl float64 = 0.0
)

// waitForAngle waits for the motor to reach the target angle
func waitForAngle(port serial.Port, motorID int, angle float64) error {
	// Validate inputs
	if motorID != 0 && motorID != 1 {
		return fmt.Errorf("motor_id must be 0 or 1")
	}
	if motorID == 0 && (angle < 0 || angle > 360) {
		return fmt.Errorf("motor 0 angle must be 0-360")
	}
	if motorID == 1 && (angle < 18 || angle > 65) {
		return fmt.Errorf("motor 1 angle must be 18-65")
	}

	expected := angle
	anglePattern := regexp.MustCompile(`Angle\s*=\s*([-+]?\d+(?:\.\d+)?)`)

	scanner := bufio.NewScanner(port)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		matches := anglePattern.FindStringSubmatch(line)
		if matches == nil {
			continue
		}

		value, err := strconv.ParseFloat(matches[1], 64)
		if err != nil {
			continue
		}

		if math.Abs(value-expected) < 0.01 {
			return nil
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("scanner error: %w", err)
	}

	return nil
}

// homeMotors homes both motors to their reference positions
func homeMotors(port serial.Port, debugMode bool) error {
	// Send motor menu command
	if _, err := port.Write([]byte("mot\r")); err != nil {
		return fmt.Errorf("failed to enter motor menu: %w", err)
	}

	// Send home all motors command
	if _, err := port.Write([]byte("h *\r")); err != nil {
		return fmt.Errorf("failed to send home command: %w", err)
	}

	homePattern := regexp.MustCompile(`AZ\s*-\s*Angle:\s*1\s*Wrap:\s*0`)

	scanner := bufio.NewScanner(port)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		if debugMode {
			fmt.Printf("Carryout: %s\n", line)
		}

		if homePattern.MatchString(line) {
			return nil
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("scanner error during homing: %w", err)
	}

	return nil
}

func main() {
	flag.Parse()

	log.Printf("Carryout Rotor Control (Go Port) - Starting...")

	// Open serial port
	mode := &serial.Mode{
		BaudRate: 115200,
		DataBits: 8,
		Parity:   serial.NoParity,
		StopBits: serial.OneStopBit,
	}

	port, err := serial.Open(*serialPort, mode)
	if err != nil {
		log.Fatalf("Failed to open serial port %s: %v", *serialPort, err)
	}
	defer port.Close()

	// Set read timeout
	if err := port.SetReadTimeout(1 * time.Second); err != nil {
		log.Fatalf("Failed to set read timeout: %v", err)
	}

	log.Printf("Carryout antenna connected on %s", *serialPort)

	// Clear firmware prompt
	if _, err := port.Write([]byte("q\r")); err != nil {
		log.Fatalf("Failed to send quit command: %v", err)
	}
	if _, err := port.Write([]byte("\r")); err != nil {
		log.Fatalf("Failed to clear prompt: %v", err)
	}

	// Home motors before accepting connections
	log.Printf("Homing motors before accepting connections...")
	if err := homeMotors(port, *debug); err != nil {
		log.Fatalf("Failed to home motors: %v", err)
	}

	// Set initial position (G2+ seems to home to these values)
	currentAz = 0.0
	currentEl = 65.0

	// Set up TCP listener
	listenAddr := fmt.Sprintf("%s:%d", *listenIP, *listenPort)
	listener, err := net.Listen("tcp", listenAddr)
	if err != nil {
		log.Fatalf("Failed to listen on %s: %v", listenAddr, err)
	}
	defer listener.Close()

	log.Printf("Listening for rotor commands on %s", listenAddr)

	// Accept connection
	conn, err := listener.Accept()
	if err != nil {
		log.Fatalf("Failed to accept connection: %v", err)
	}
	defer conn.Close()

	log.Printf("Connection from %s", conn.RemoteAddr())

	// Main command loop
	buffer := make([]byte, 100)
	for {
		n, err := conn.Read(buffer)
		if err != nil {
			log.Printf("Connection closed: %v", err)
			break
		}

		if n == 0 {
			break
		}

		// Parse command
		cmdStr := strings.TrimSpace(string(buffer[:n]))
		cmd := strings.Fields(cmdStr)

		if len(cmd) == 0 {
			continue
		}

		switch cmd[0] {
		case "p":
			// Gpredict is requesting current position
			response := fmt.Sprintf("%.1f\n%.1f\n", currentAz, currentEl)
			if _, err := conn.Write([]byte(response)); err != nil {
				log.Printf("Failed to send position response: %v", err)
				return
			}

		case "P":
			// Gpredict is sending desired position
			if len(cmd) != 3 {
				log.Printf("Invalid P command: expected 3 arguments, got %d", len(cmd))
				continue
			}

			targetAz, err := strconv.ParseFloat(cmd[1], 64)
			if err != nil {
				log.Printf("Invalid azimuth: %v", err)
				continue
			}

			targetEl, err := strconv.ParseFloat(cmd[2], 64)
			if err != nil {
				log.Printf("Invalid elevation: %v", err)
				continue
			}

			fmt.Printf("Move antenna to: %.1f  %.1f\r", targetAz, targetEl)

			// Open the Carryout's MOT menu
			if _, err := port.Write([]byte("mot\r")); err != nil {
				log.Printf("Failed to enter motor menu: %v", err)
				continue
			}

			// Move to target azimuth
			azCmd := fmt.Sprintf("a 0 %.1f\r", targetAz)
			fmt.Printf("Sending: %s", azCmd)
			if _, err := port.Write([]byte(azCmd)); err != nil {
				log.Printf("Failed to send azimuth command: %v", err)
				continue
			}
			if err := waitForAngle(port, 0, targetAz); err != nil {
				log.Printf("Error waiting for azimuth: %v", err)
				continue
			}

			// Move to target elevation
			elCmd := fmt.Sprintf("a 1 %.1f\r", targetEl)
			fmt.Printf("Sending: %s", elCmd)
			if _, err := port.Write([]byte(elCmd)); err != nil {
				log.Printf("Failed to send elevation command: %v", err)
				continue
			}
			if err := waitForAngle(port, 1, targetEl); err != nil {
				log.Printf("Error waiting for elevation: %v", err)
				continue
			}

			// Update current position
			currentAz = targetAz
			currentEl = targetEl

			// Tell Gpredict things went correctly
			response := "RPRT 0\n"
			if _, err := conn.Write([]byte(response)); err != nil {
				log.Printf("Failed to send completion response: %v", err)
				return
			}

			// Go back to Carryout's root menu
			if _, err := port.Write([]byte("q\r")); err != nil {
				log.Printf("Failed to exit motor menu: %v", err)
			}

		case "S":
			// Gpredict says to stop
			log.Printf("Gpredict disconnected, exiting")
			return

		default:
			log.Printf("Unknown command: %s, exiting", cmd[0])
			return
		}
	}
}
