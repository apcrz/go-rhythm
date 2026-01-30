// internal/adapters/input/keyboard.go

package input

import (
	"context"
	"fmt"
	"strings"

	"github.com/gvalkov/golang-evdev"
)

type LinuxKeyboard struct {
	devicePath string
}

func NewLinuxKeyboard() (*LinuxKeyboard, error) {
	devices, _ := evdev.ListInputDevices()
	for _, dev := range devices {
		if strings.Contains(strings.ToLower(dev.Name), "keyboard") {
			return &LinuxKeyboard{devicePath: dev.Fn}, nil
		}
	}
	return nil, fmt.Errorf("nenhum teclado encontrado. Tente rodar como root/sudo")
}

func (k *LinuxKeyboard) Stream(ctx context.Context) (<-chan string, error) {
	dev, err := evdev.Open(k.devicePath)
	if err != nil {
		return nil, err
	}

	out := make(chan string)

	go func() {
		defer close(out)
		defer dev.File.Close()

		fmt.Printf("Lendo dispositivo: %s (%s)\n", dev.Name, k.devicePath)

		for {
			select {
			case <-ctx.Done():
				return
			default:
				event, err := dev.ReadOne()
				if err != nil {
					return
				}

				if event.Type == evdev.EV_KEY && event.Value == 1 {
					keyName := evdev.KEY[int(event.Code)]
					
					if keyName == "" {
						keyName = fmt.Sprintf("KEY_%d", event.Code)
					}

					out <- keyName
				}
			}
		}
	}()

	return out, nil
}
