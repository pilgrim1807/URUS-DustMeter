package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/pkg/browser"
)

// Values — общая структура для данных
type Values map[string]any

var (
	mockFlag   = flag.Bool("mock", false, "use mocked data")
	deviceFlag = flag.String("device", "", "serial device")
	baudFlag   = flag.Int("baud", 115200, "baud rate")
	portFlag   = flag.Int("port", 52345, "http port")

	dataCh = make(chan Values, 1)
)

// --- Канал данных ---
func updateData(v Values) {
	select {
	case dataCh <- v:
	default:
		<-dataCh
		dataCh <- v
	}
}

func getLatestData() Values {
	select {
	case v := <-dataCh:
		dataCh <- v
		return v
	default:
		return nil
	}
}

// EMA сглаживание влажности
var lastHumidity *float64

func smoothHumidity(newVal float64) float64 {
	if lastHumidity == nil {
		lastHumidity = new(float64)
		*lastHumidity = newVal
		return newVal
	}
	const alphaUp = 0.7
	const alphaDown = 0.3
	if newVal >= *lastHumidity {
		*lastHumidity = alphaUp*newVal + (1-alphaUp)*(*lastHumidity)
	} else {
		*lastHumidity = alphaDown*newVal + (1-alphaDown)*(*lastHumidity)
	}
	return *lastHumidity
}

func main() {
	flag.Parse()

	// Если порт не передан флагом — берём из ENV
	if *portFlag == 52345 {
		if envPort := os.Getenv("PORT"); envPort != "" {
			if p, err := strconv.Atoi(envPort); err == nil {
				*portFlag = p
			}
		}
	}

	e := echo.New()
	e.HideBanner = true
	e.Use(middleware.Recover(), middleware.Logger())

	// API
	e.GET("/healthz", func(c echo.Context) error { return c.String(http.StatusOK, "ok") })
	e.GET("/api/poll", func(c echo.Context) error {
		v := getLatestData()
		if v == nil {
			v = Values{}
		}
		return c.JSON(http.StatusOK, map[string]any{"data": v})
	})

	// Новый эндпоинт для мягкой остановки (без os.Exit)
	e.GET("/shutdown", func(c echo.Context) error {
		go func() {
			time.Sleep(1 * time.Second)
			fmt.Println("Shutdown requested, but app keeps running (no os.Exit).")
		}()
		return c.String(http.StatusOK, "Shutdown signal received")
	})

	// Встроенный UI (функция mountSPA в webui.go)
mountSPA(e, uiFS(), "/")
e.GET("/", func(c echo.Context) error {
    return c.Redirect(http.StatusFound, "/splash.html")
})


	// Источник данных
	if *mockFlag {
		startMock()
		fmt.Println("Mock mode enabled")
	} else {
		startSerial()
	}

	addr := fmt.Sprintf(":%d", *portFlag)
	go func() {
		url := fmt.Sprintf("http://127.0.0.1:%d/", *portFlag)
		_ = browser.OpenURL(url)
	}()
	fmt.Printf("Server running at http://127.0.0.1:%d\n", *portFlag)

	if err := e.Start(addr); err != nil && err != http.ErrServerClosed {
		fmt.Println("server error:", err)
	}
}

/* -------------------- Parsing & Normalization -------------------- */

func parseLine(b []byte) Values {
	s := strings.TrimSpace(string(b))
	if s == "" {
		return nil
	}
	if strings.HasPrefix(s, "{") && strings.HasSuffix(s, "}") {
		var m map[string]any
		if err := json.Unmarshal([]byte(s), &m); err == nil {
			return m
		}
	}
	tokens := strings.FieldsFunc(s, func(r rune) bool {
		return r == ' ' || r == ',' || r == ';' || r == '\t'
	})
	if len(tokens) == 0 {
		return nil
	}
	out := Values{}
	for _, tok := range tokens {
		sep := strings.IndexAny(tok, "=:")
		if sep <= 0 {
			continue
		}
		key := strings.TrimSpace(tok[:sep])
		val := strings.TrimSpace(tok[sep+1:])
		if key == "" || val == "" {
			continue
		}
		if n, err := strconv.ParseFloat(val, 64); err == nil {
			out[key] = n
		} else {
			out[key] = val
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func packForUI(in Values) Values {
	norm := make(map[string]any, len(in))
	for k, v := range in {
		norm[strings.ToLower(k)] = v
	}
	out := Values{}

	// Температура
	if f, ok := asFloat(norm["temperature"]); ok {
		var celsius float64
		switch {
		case f > 10000 && f < 40000:
			celsius = f/100.0 - 273.15
		case f > 150 && f < 450:
			celsius = f - 273.15
		case f >= -5000 && f <= 8000:
			celsius = f / 100.0
		default:
			celsius = f
		}
		out["temperature"] = celsius
	}

	// Влажность
	rh := 0.0
	if f, ok := asFloat(norm["humidity"]); ok {
		switch {
		case f > 10000:
			rh = f / 1000.0
		case f > 100:
			rh = f / 100.0
		default:
			rh = f
		}
		rh = smoothHumidity(rh)
		if rh < 0 {
			rh = 0
		}
		if rh > 100 {
			rh = 100
		}
		out["humidity"] = rh
	}

	// PM поля
	if f, ok := asFloat(norm["pma"]); ok {
		out["pm1"] = f / 1000.0
	}
	if f, ok := asFloat(norm["pmb"]); ok {
		out["pm25raw"] = f / 1000.0
	}
	if f, ok := asFloat(norm["pmc"]); ok {
		out["pm10raw"] = f / 1000.0
	}

	// PM расчёты
	bins := make([]int, 24)
	allZero := true
	for i := 0; i < 24; i++ {
		if v, ok := asFloat(norm[fmt.Sprintf("bin%d", i)]); ok {
			bins[i] = int(v)
			if bins[i] != 0 {
				allZero = false
			}
		}
	}
	sfrRaw, _ := asFloat(norm["sample_flow_rate"])
	tRaw, _ := asFloat(norm["sampling_period"])
	kappa := 0.38
	if rh > 60 {
		kappa = 0.61
	}
	pm25raw, pm10raw := calcPM(bins, int(sfrRaw), int(tRaw), 0, kappa)
	out["pm25"] = pm25raw
	out["pm10"] = pm10raw

	var pm25corr, pm10corr float64
	if !allZero && sfrRaw > 0 && tRaw > 0 && rh >= 35 {
		pm25corr, pm10corr = calcPM(bins, int(sfrRaw), int(tRaw), rh, kappa)
	} else {
		if f, ok := asFloat(norm["pmb"]); ok {
			pm25corr = f / 1000.0
		}
		if f, ok := asFloat(norm["pmc"]); ok {
			pm10corr = f / 1000.0
		}
	}
	out["pm25corr"] = pm25corr
	out["pm10corr"] = pm10corr

	for k, v := range norm {
		if _, ok := out[k]; ok {
			continue
		}
		out[k] = v
	}
	return out
}

func asFloat(v any) (float64, bool) {
	switch t := v.(type) {
	case float64:
		return t, true
	case float32:
		return float64(t), true
	case int:
		return float64(t), true
	case int64:
		return float64(t), true
	case json.Number:
		f, err := t.Float64()
		return f, err == nil
	case string:
		if f, err := strconv.ParseFloat(strings.TrimSpace(t), 64); err == nil {
			return f, true
		}
	}
	return 0, false
}

// Средние диаметры частиц
var binDiameters = []float64{
	0.405, 0.56, 0.83, 1.15, 1.5, 2.0, 2.65, 3.5,
	4.6, 5.85, 7.25, 9.0, 11.0, 13.0, 15.0, 17.0,
	19.0, 21.0, 23.5, 26.5, 29.5, 32.5, 35.5, 38.5,
}

func calcPM(bins []int, sfrRaw, tRaw int, rh float64, kappa float64) (pm25, pm10 float64) {
	rho := 1.65
	sfr := float64(sfrRaw) / 100.0
	t := float64(tRaw) / 100.0
	if sfr <= 0 || t <= 0 {
		return 0, 0
	}
	for i, Ni := range bins {
		if i >= len(binDiameters) {
			break
		}
		D := binDiameters[i]
		if rh >= 35 {
			D = D * math.Pow(1+kappa*rh/(100-rh), 1.0/3.0)
		}
		Vi := (4.0 / 3.0) * math.Pi * math.Pow(D/2, 3)
		mi := float64(Ni) * rho * Vi * 1e-12 / (sfr * t)
		if i <= 5 {
			pm25 += mi
		}
		if i <= 11 {
			pm10 += mi
		}
	}
	return
}
