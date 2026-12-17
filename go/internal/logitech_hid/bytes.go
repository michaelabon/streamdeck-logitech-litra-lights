package logitech_hid

import (
	"encoding/binary"
	"fmt"
)

// Logitech expects to receive 20 bytes when given a command.
const byteLength = 20

func ConvertLightsOn() (b []byte) {
	b = make([]byte, byteLength)
	copy(b, []byte{0x11, 0xff, 0x04, 0x1c, 0x01})

	return
}

func ConvertLightsOff() (b []byte) {
	b = make([]byte, byteLength)
	copy(b, []byte{0x11, 0xff, 0x04, 0x1c, 0x00})

	return
}

const (
	minPercentage = 1
	maxPercentage = 100
)

// ConvertBrightness
//
// Expects 1-100, scaled onto the model's lumen range.
func ConvertBrightness(model Model, percentage uint8) ([]byte, error) {
	if percentage < minPercentage {
		return nil, fmt.Errorf("percentage must be greater than 1, was %d", percentage)
	}
	if percentage > maxPercentage {
		return nil, fmt.Errorf("percentage must be less than 100, was %d", percentage)
	}

	b := make([]byte, byteLength)
	copy(b, []byte{0x11, 0xff, 0x04, 0x4c})
	binary.BigEndian.PutUint16(b[4:6], calcLumen(model, percentage))

	return b, nil
}

const (
	minTemperature = 2700
	maxTemperature = 6500
)

// ConvertTemperature
//
// Expects 2700-6500
func ConvertTemperature(temperature uint16) ([]byte, error) {
	if temperature < minTemperature {
		return nil, fmt.Errorf("temperature must be greater than 2700, was %d", temperature)
	}
	if temperature > maxTemperature {
		return nil, fmt.Errorf("temperature must be less than 6500, was %d", temperature)
	}

	b := make([]byte, byteLength)
	b[0] = 0x11
	b[1] = 0xff
	b[2] = 0x04
	b[3] = 0x9c

	b[4] = byte(temperature >> 8) //nolint:mnd // Split temperature into two bytes
	b[5] = byte(temperature)

	return b, nil
}

func calcLumen(model Model, percentage uint8) uint16 {
	span := float64(model.MaxLumen - model.MinLumen)

	return model.MinLumen + uint16(float64(percentage-1)/99.0*span)
}
