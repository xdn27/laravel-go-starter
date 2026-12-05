package twofactor

import (
	"fmt"
	"strings"

	"rsc.io/qr"
)

// quietZone is the blank margin, in modules, that scanners need around a QR code.
const quietZone = 4

// QRCodeSVG draws text as a QR code. It always paints a white background, since scanners struggle with
// light-on-dark codes in dark mode.
func QRCodeSVG(text string) (string, error) {
	code, err := qr.Encode(text, qr.M)
	if err != nil {
		return "", err
	}

	size := code.Size + 2*quietZone
	var path strings.Builder
	for y := range code.Size {
		for x := range code.Size {
			if code.Black(x, y) {
				fmt.Fprintf(&path, "M%d %dh1v1h-1z", x+quietZone, y+quietZone)
			}
		}
	}

	return fmt.Sprintf(
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %[1]d %[1]d" shape-rendering="crispEdges" role="img" aria-label="Kode QR untuk aplikasi autentikator"><rect width="%[1]d" height="%[1]d" fill="#fff"/><path fill="#000" d="%[2]s"/></svg>`,
		size, path.String(),
	), nil
}
