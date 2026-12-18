package logitech_hid

// Model holds what differs between Litra products that share the same HID protocol.
type Model struct {
	Name      string
	ProductID uint16
	MinLumen  uint16
	MaxLumen  uint16
}

// Models lists the Litra lights this plugin can drive.
// The Beam LX (0xc903) is left out: it uses a different command byte.
//
//nolint:mnd // Product IDs and lumen ranges are hardware facts, not tunable values.
func Models() []Model {
	return []Model{
		{Name: "Litra Glow", ProductID: 0xc900, MinLumen: 20, MaxLumen: 250},
		{Name: "Litra Beam", ProductID: 0xc901, MinLumen: 30, MaxLumen: 400},
	}
}

// ModelForProductID returns the model with the given USB product ID.
func ModelForProductID(productID uint16) (Model, bool) {
	for _, m := range Models() {
		if m.ProductID == productID {
			return m, true
		}
	}

	return Model{}, false
}
