package logitech_hid

import (
	"testing"
)

func TestConvertBrightness(t *testing.T) {
	glow, _ := ModelForProductID(0xc900)
	beam, _ := ModelForProductID(0xc901)

	tests := []struct {
		model    Model
		input    uint8
		expected []byte
		errMsg   string
	}{
		{glow, 1, extendByteSlice([]byte{0x11, 0xff, 0x04, 0x4c, 0x00, 0x14}), ""},
		{glow, 50, extendByteSlice([]byte{0x11, 0xff, 0x04, 0x4c, 0x00, 0x85}), ""},
		{glow, 100, extendByteSlice([]byte{0x11, 0xff, 0x04, 0x4c, 0x00, 0xfa}), ""},
		{beam, 1, extendByteSlice([]byte{0x11, 0xff, 0x04, 0x4c, 0x00, 0x1e}), ""},
		{beam, 50, extendByteSlice([]byte{0x11, 0xff, 0x04, 0x4c, 0x00, 0xd5}), ""},
		{beam, 100, extendByteSlice([]byte{0x11, 0xff, 0x04, 0x4c, 0x01, 0x90}), ""},
		{glow, 0, nil, "percentage must be greater than 1, was 0"},
		{glow, 101, nil, "percentage must be less than 100, was 101"},
	}

	for _, test := range tests {
		result, err := ConvertBrightness(test.model, test.input)

		if err != nil && err.Error() != test.errMsg {
			t.Errorf(
				"For input %d, expected error message '%s', but got '%s'",
				test.input,
				test.errMsg,
				err.Error(),
			)
		}

		if err == nil && len(result) != len(test.expected) {
			t.Errorf(
				"For input %d, expected byte slice of length %d, but got length %d",
				test.input,
				len(test.expected),
				len(result),
			)
		}

		if err == nil {
			for i := range result {
				if result[i] != test.expected[i] {
					t.Errorf(
						"For input %d, at index %d, expected %x, but got %x",
						test.input,
						i,
						test.expected[i],
						result[i],
					)
				}
			}
		}
	}
}

func TestConvertTemperature(t *testing.T) {
	tests := []struct {
		input    uint16
		expected []byte
		errMsg   string
	}{
		{2700, extendByteSlice([]byte{0x11, 0xff, 0x04, 0x9c, 0x0a, 0x8c}), ""},
		{4000, extendByteSlice([]byte{0x11, 0xff, 0x04, 0x9c, 0x0f, 0xa0}), ""},
		{6500, extendByteSlice([]byte{0x11, 0xff, 0x04, 0x9c, 0x19, 0x64}), ""},
		{2699, nil, "temperature must be greater than 2700, was 2699"},
		{6501, nil, "temperature must be less than 6500, was 6501"},
	}

	for _, test := range tests {
		result, err := ConvertTemperature(test.input)

		if err != nil && err.Error() != test.errMsg {
			t.Errorf(
				"For input %d, expected error message '%s', but got '%s'",
				test.input,
				test.errMsg,
				err.Error(),
			)
		}

		if err == nil && len(result) != len(test.expected) {
			t.Errorf(
				"For input %d, expected byte slice of length %d, but got length %d",
				test.input,
				len(test.expected),
				len(result),
			)
		}

		if err == nil {
			for i := range result {
				if result[i] != test.expected[i] {
					t.Errorf(
						"For input %d, at index %d, expected %x, but got %x",
						test.input,
						i,
						test.expected[i],
						result[i],
					)
				}
			}
		}
	}
}

func TestCalcLumen(t *testing.T) {
	glow, _ := ModelForProductID(0xc900)
	beam, _ := ModelForProductID(0xc901)

	tests := []struct {
		model    Model
		input    uint8
		expected uint16
	}{
		{glow, 1, 20},
		{glow, 50, 133},
		{glow, 100, 250},
		{beam, 1, 30},
		{beam, 50, 213},
		{beam, 100, 400},
	}
	for _, test := range tests {
		result := calcLumen(test.model, test.input)
		if result != test.expected {
			t.Errorf("For %s at %d%%, expected %d, but got %d", test.model.Name, test.input, test.expected, result)
		}
	}
}

func TestModelForProductID(t *testing.T) {
	if _, ok := ModelForProductID(0xc903); ok {
		t.Error("Beam LX should not be supported: it uses a different command byte")
	}
}

func extendByteSlice(a []byte) []byte {
	b := make([]byte, 20)
	copy(b, a)

	return b
}
