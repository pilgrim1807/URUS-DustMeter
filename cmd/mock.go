package main

import (
	"fmt"
	"math"
	"time"
)

// Мок-источник данных: шлёт тестовые данные раз в секунду.
func startMock() {
	go func() {
		t0 := time.Now()
		for {
			el := time.Since(t0).Seconds()
			// синусоидальная влажность и слабый дрейф температуры
			h := 45 + 20*(0.5*(1+math.Sin(el/8.0)))
			t := 23.5 + 0.3*math.Sin(el/20.0)
			updateData(Values{
				"temperature": t,
				"humidity":    h,
			})
			time.Sleep(1 * time.Second)
		}
	}()
	fmt.Println("Mock mode: streaming synthetic data")
}
