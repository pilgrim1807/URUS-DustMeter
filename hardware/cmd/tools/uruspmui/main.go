package main

import (
	"context"
	"embed"
	"flag"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/pkg/browser"
	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"
	sp "go.bug.st/serial"

	"urus.city/projects/hardware/common/adapters/serial"
	"urus.city/projects/hardware/engine/data"
	"urus.city/projects/hardware/engine/source"
	"urus.city/projects/hardware/sensors/modbus"
	"urus.city/projects/hardware/sensors/urus/uruspm"
)

// Version variable to be set via linker
var Version = "Development build(no stamp specified)"

//go:embed assets
var assetsFS embed.FS // a directory with static files (html, js, css, etc...)

type pollableSource interface {
	Poll(context.Context) (data.Values, error)
}

func main() {
	fmt.Printf("App version: %v\n", Version)

	useMock := flag.Bool("mock", false, "use mocked data instead of a real device")
	flag.Parse()

	err := run(*useMock)
	if err != nil {
		log.Panicf(err.Error())
	}
}

func run(mock bool) error {
	var upm pollableSource

	if !mock {
		portName, err := selectSerialPort()
		if err != nil {
			return errors.Wrapf(err, "select port")
		}

		log.Infof("Using URUSPM at port '%v'", portName)

		upm, err = initUrusPM(portName)
		if err != nil {
			return errors.Wrapf(err, "init urus pm")
		}
	} else {
		log.Infof("Using mocked data!")
		upm = newUPMMock()
	}

	err := runServer(upm)
	if err != nil {
		return errors.Wrapf(err, "run server")
	}

	return nil
}

func selectSerialPort() (string, error) {
	ports, err := sp.GetPortsList()
	if err != nil {
		return "", errors.Wrapf(err, "list ports")
	}

	if len(ports) == 0 {
		return "", fmt.Errorf("no serial ports found")
	}

	fmt.Println("Please select serial port:")
	fmt.Println()

	for i, port := range ports {
		fmt.Printf("[%v] %v\n", i+1, port)
	}

	fmt.Println()

	selectedPort := ""

	for selectedPort == "" {
		fmt.Printf("[%v-%v]: ", 1, len(ports))
		var inp string
		_, err := fmt.Scanln(&inp)
		if err != nil && !strings.Contains(err.Error(), "unexpected newline") {
			return "", errors.Wrapf(err, "read input")
		}

		n, _ := strconv.Atoi(inp)

		if n-1 >= 0 && n-1 < len(ports) {
			selectedPort = ports[n-1]
		}
	}

	return selectedPort, nil
}

func initUrusPM(portName string) (source.PollableSource, error) {
	sport, err := serial.New(serial.Config{
		PortName:   portName,
		BaudRate:   serial.BaudRate115200,
		DataBits:   serial.DataBits8,
		StopBits:   serial.StopBits1,
		ParityMode: serial.ParityModeNone,
	})
	if err != nil {
		return nil, errors.Wrapf(err, "init serial port")
	}

	upm, err := uruspm.New(1, modbus.NewRTUClient(sport))
	if err != nil {
		return nil, errors.Wrapf(err, "init urusmp driver")
	}

	return upm, nil
}

func runServer(upm pollableSource) error {
	e := echo.New()

	// static assets
	e.StaticFS(
		"/",
		echo.MustSubFS(assetsFS, "assets"),
	)

	// API endpoints
	e.Group("/api").
		// polls the device and returns its data as JSON of the shape:
		// {
		//    "data": { "chan1": 123.0, "chan2": 3123.0, ... }
		// }
		GET("/poll", echo.HandlerFunc(func(c echo.Context) error {
			res, err := upm.Poll(context.Background())
			if err != nil {
				log.Errorf("poll error: %v", err)
				return errors.Wrapf(err, "poll")
			}

			log.Infof("polled data: %+v", res)

			return c.JSON(200, map[string]any{
				"data": res,
			})
		}))

	listener, err := net.Listen("tcp", ":0")
	if err != nil {
		return errors.Wrapf(err, "listen")
	}
	defer listener.Close()

	listenPort := listener.Addr().(*net.TCPAddr).Port
	url := fmt.Sprintf("http://localhost:%v", listenPort)

	log.Infof("Starting server at address: %v", url)

	// open the default browser with the address we're serving at
	go func() {
		time.Sleep(1 * time.Second)
		err := browser.OpenURL(url)
		if err != nil {
			log.Errorf("failed to open broeser: %v", err)
		}
	}()

	err = http.Serve(listener, e)
	if err != nil {
		return errors.Wrapf(err, "serve")
	}

	return nil
}
