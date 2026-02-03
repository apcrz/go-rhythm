// internal/adapters/input/keyboard.go

package input

import (
	"context"
	"fmt"
	"strings"

	"github.com/apcrz/go-rhythm/internal/core/ports"
	"github.com/gvalkov/golang-evdev"
)

type LinuxKeyboard struct {
	devices []*evdev.InputDevice
}

func NewLinuxKeyboard() (*LinuxKeyboard, error) {
	evDevices, _ := evdev.ListInputDevices()
	var found []*evdev.InputDevice

	for _, dev := range evDevices {
		if strings.Contains(strings.ToLower(dev.Name), "keyboard") {
			d, err := evdev.Open(dev.Fn)
			if err == nil {
				found = append(found, d)
			}
		}
	}

	if len(found) == 0 {
		return nil, fmt.Errorf("nenhum teclado encontrado. Tente rodar como root")
	}
	return &LinuxKeyboard{devices: found}, nil
}

func (k *LinuxKeyboard) Stream(ctx context.Context) (<-chan ports.KeyEvent, error) {
	out := make(chan ports.KeyEvent)

	for _, dev := range k.devices {
		go func(d *evdev.InputDevice) {
			defer d.File.Close()
			fmt.Printf("Monitorando: %s\n", d.Name)

			for {
				select {
				case <-ctx.Done():
					return
				default:
					event, err := d.ReadOne()
					if err != nil {
						return
					}
					if event.Type == evdev.EV_KEY && event.Value == 1 {
						keyName := evdev.KEY[int(event.Code)]
						out <- ports.KeyEvent{
							Key:    keyName,
							Device: d.Name,
						}
					}
				}
			}
		}(dev)
	}
	return out, nil
}

func (k *LinuxKeyboard) GetDeviceNames() []string {
	var names []string
	for _, d := range k.devices {
		names = append(names, d.Name)
	}
	return names
}