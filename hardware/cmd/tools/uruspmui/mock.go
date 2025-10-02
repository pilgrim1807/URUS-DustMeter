package main

import (
	"context"

	"urus.city/projects/hardware/engine/data"
)

var mockData = data.Values{
	"bin0":                      52,
	"bin1":                      12,
	"bin10":                     0,
	"bin11":                     0,
	"bin12":                     0,
	"bin13":                     0,
	"bin14":                     0,
	"bin15":                     0,
	"bin16":                     0,
	"bin17":                     0,
	"bin18":                     0,
	"bin19":                     0,
	"bin2":                      2,
	"bin20":                     0,
	"bin21":                     0,
	"bin22":                     0,
	"bin23":                     0,
	"bin3":                      2,
	"bin4":                      3,
	"bin5":                      1,
	"bin6":                      4,
	"bin7":                      0,
	"bin8":                      0,
	"bin9":                      0,
	"bin_1m_tof":                23,
	"bin_3m_tof":                25,
	"bin_5m_tof":                30,
	"bin_7m_tof":                0,
	"fan_rev_count":             0,
	"humidity":                  43.181506065461203,
	"laser_status":              630,
	"pma":                       0.4912816286087036,
	"pmb":                       2.796454906463623,
	"pmc":                       4.956258296966553,
	"reject_count_glitch":       5,
	"reject_count_log_tof":      0,
	"reject_count_out_of_range": 4,
	"reject_count_ratio":        90,
	"sample_flow_rate":          644,
	"sampling_period":           259,
	"temperature":               30.538261997405968,
}

type upmMock struct{}

func (m *upmMock) Poll(context.Context) (data.Values, error) {
	return mockData, nil
}

func newUPMMock() *upmMock {
	return &upmMock{}
}
