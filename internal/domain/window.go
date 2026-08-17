package domain

import "time"

type Window struct {
	Assay   string
	Channel string
	From    time.Time
	To      time.Time
}

func (w Window) Valid() bool {
	return w.Assay != "" && w.Channel != "" && !w.From.IsZero() && !w.To.IsZero() && !w.To.Before(w.From)
}

type Summary struct {
	Assay   string  `json:"assay"`
	Channel string  `json:"channel"`
	Count   int     `json:"count"`
	Minimum float64 `json:"minimum"`
	Maximum float64 `json:"maximum"`
	Average float64 `json:"average"`
}
