# Carryout Rotor Control (Go Port)

Light-duty two-axis Az/El rotor using portable "Carryout" satellite antenna.

**Original Python Version:** Gabe Emerson / Saveitforparts 2024, Email: gabe@saveitforparts.com  
**Go Port:** Michael Langan 2026

Video demo (Python version): https://youtu.be/GRLNETxWUR8

## Introduction

This code controls a portable satellite antenna over RS-485 using serial commands. 
This is a Go port of the original Python implementation, based roughly on the 
Carryout-Radio-Telescope project, adapted as a satellite tracking rotor.

The `carryout-rotor-go` program acts as an interface between a Winegard Carryout and
Gpredict (or possibly other hamlib / rotctld compatible programs). Commands to get
and set position are converted to Winegard firmware commands. Currently only "p", 
"P <X Y>", and "S" are implemented.

**Why Go?** This port provides:
- Single statically-compiled binary with no dependencies
- Cross-platform support (Linux, Windows, macOS)
- Command-line flags for configuration
- Optional debug output for troubleshooting

Please note that this code is very experimental and amateur. It will likely void 
any warranty your Carryout antenna may have. There are probably better, faster, 
and more efficient ways to implement some functions. Please feel free to fix, 
improve, or add to anything!

## Applications

- Manually aiming a Winegard Carryout antenna at specific coordinates
- Automatically tracking low-earth-orbit satellites with Gpredict
- Tracking satellites on different frequencies (replace stock Ku-band hardware)
- Tracking drones or aircraft (not tested)

## Hardware Requirements

This code has been developed and tested with a Winegard "Carryout" portable
satellite antenna. Specifically, a 2003 version running HandEra HAL 1.00.065
firmware. There are other variations and versions of this hardware, such as the
Carryout G2 and G3. The firmware and commands are very similar across Winegard 
products.

You will need to remove the plastic radome from the top of the antenna to access
the console port and change or modify the receiver feed.

In addition to the antenna, you will need an RS-232 to RS-485 adapter, custom
RJ-25 cable, and USB-to-Serial adapter. I used a "DTECH RS232 to RS485" converter
that includes screw terminals. The DB9 end is connected to my USB serial cable,
and the wiring terminals are connected to an RJ-25 cable (6-conductor phone cord)
as follows:

Looking at the bottom (pin side) of the RJ-25, with end of cable up, the wires
from left to right are:

- Pin 1: GND
- Pin 2: T/R-
- Pin 3: T/R+
- Pin 4: RXD-
- Pin 5: RXD+
- Pin 6: Not connected

(See cable1.jpb and cable2.jpg in the images folder)

Thanks to Kyle from Kismet Emergency Communications for providing the RS-485 info!

You will also need a new antenna feed if you plan to use this system with anything
other than Ku band. I removed the reflector and LNB and replaced them with a 3D-
printed helicone antenna for L-band (https://www.thingiverse.com/thing:6436342).
The helicone is connected to a Nooelec SAWbird+GOES LNA, powered via RTL-SDR 
bias-tee.

The motors *might* be powerful enough to hold a small Yagi or other directional
antenna, but I have not tested this. Adding too much weight or moving the center
of balance too far from the mounting plate might damage the motors or gearing.

## Notes on Power Supply and Auto-Scan Behavior

The Winegard Carryout used for testing had a proprietary 12v DC jack, I replaced 
this with a standard barrel jack. The on-board DC could be stepped down to run an
embedded system or SBC if desired. Power of at least 1A seems best.

When first powered on, the Carryout antenna goes through a series of calibration and
automatic satellite search movements. This can take approximately 10-15 minutes
to complete, depending on DIP switch settings on the control board. It may also 
produce some alarming grinding sounds from the stepper motors and gearing. Winegard
apparently did not bother to install limit switches, and uses motor stall to 
determine drive limits.

Other users have reported that setting all DIP switches to "off" (up) disabled the 
search mode, but that did not work for me. There may be a setting in the firmware to 
disable the search, but I also have not found that (disabling tracking in the "nvs"
firmware submenu also disables the position calibration, which we want to retain for 
accurate aiming).

## Installation

### Prerequisites

- Go 1.21 or later
- RS-485 serial connection to Carryout antenna
- Linux, Windows, or macOS

### Building from Source

```bash
# Clone the repository
git clone https://github.com/yourusername/carryout-rotor-go.git
cd carryout-rotor-go

# Build the binary
go build -o carryout-rotor-go

# Or install to $GOPATH/bin
go install
```

## Usage

### Command-Line Options

```bash
./carryout-rotor-go [options]

Options:
  -port string
        Serial port device (default "/dev/ttyUSB0")
  -listen int
        TCP port to listen on (default 4533)
  -listenip string
        IP address to listen on (default "127.0.0.1")
  -debug
        Enable debug output showing serial communication
```

### Running the Program

Basic usage with defaults:
```bash
./carryout-rotor-go
```

Specify custom serial port:
```bash
./carryout-rotor-go -port /dev/ttyUSB1
```

Enable debug output:
```bash
./carryout-rotor-go -debug
```

Custom listen address and port:
```bash
./carryout-rotor-go -listenip 0.0.0.0 -listen 4533
```

## Setting up / Testing Carryout Console

To connect to a Carryout antenna with RS-485, you will need the cable described above
under Hardware Requirements.

To connect to the serial console on the antenna, run `screen /dev/ttyUSB0 57600` (or 
appropriate port) on Linux, or use a Windows serial terminal to connect to the USB 
device (typically com3 or similar). You will initially get a blank screen. Typing "?"
should return a menu of available commands and submenus. Typing "q" exits the current
submenu and returns to the root menu.

Some submenus of interest include:
- **target**: send antenna to desired azimuth / elevation coordinates
- **motor**: manual motor movements and settings
- **dvb**: Get signal info from the stock LNB (if installed)
- **os**: List and quit running processes, etc

You will probably want to increase the maximum elevation setting for use as a rotor.
This can be found in the nvs submenu, index 102. Once in nvs, enter "e 102" to verify
this is the max elevation setting. Then enter "e 102 90" to set the new max, and
finally enter "s" to save.

Note that the console does not accept backspace, so if you make a mistake while typing,
just hit enter to clear the console. If necessary, close the console or unplug the 
dish to avoid a motor overrun.

## Positioning the Antenna

The Carryout antenna uses a 360-degree clockwise coordinate system, with the coax
/ F connector at approximately 135 degrees. You may have to run some serial console
commands like "target", "g 0 22" to find the 0 or North position. I marked mine
with sharpie once I determined this.

Generally I place the antenna with the "0" position facing due North.

## Using as an Az/El Rotor

Once the dish is connected, powered, and ready on a serial port, run:
```bash
./carryout-rotor-go
```

Or with a different serial port:
```bash
./carryout-rotor-go -port /dev/ttyUSB1
```

The program will:
1. Connect to the serial port
2. Home the motors (this takes a moment)
3. Open a TCP socket on localhost:4533 (the default for Gpredict)
4. Wait for connections from Gpredict

In Gpredict's rotor settings, create a new rotor at 127.0.0.1:4533, 0->180->360, 
with minimum elevation 22 and maximum elevation 90 (the Carryout can't physically 
drop below about 22 degrees elevation, other models may have different limitations). 
See the note in the "Setting Up / Testing" section about increasing the Carryout's 
default max elevation.

Use Gpredict as normal to track a satellite and click "Engage" to connect to
carryout-rotor-go. Clicking "engage" a second time to disengage will close the socket,
the serial connection, and exit the program (otherwise Gpredict crashes).

## Troubleshooting

### Permission Denied on Serial Port

On Linux, you may need to add your user to the `dialout` group:
```bash
sudo usermod -a -G dialout $USER
```
Then log out and log back in.

### Debug Mode

Use the `-debug` flag to see detailed serial communication:
```bash
./carryout-rotor-go -debug
```

This will show all serial traffic between the program and the Carryout antenna.

## License

See [LICENSE](LICENSE) file.

## Credits

- **Original Python Implementation**: Gabe Emerson / Saveitforparts 2024
- **Go Port**: Michael Langan 2026
- **RS-485 Information**: Kyle from Kismet Emergency Communications

## Links

- Python Version: https://github.com/Saveitforparts/CarryoutG2Plus-Rotor
- Video Demo: https://youtu.be/GRLNETxWUR8
