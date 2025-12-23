package types

type ConnectionTcp struct {
	StationId string `json:"stationId"`
	IsConnect bool   `json:"isConnect"`
	Msg       string `json:"msg"`
}

type ConveyorStatus struct {
	DI0 bool `json:"di0"`
	DI1 bool `json:"di1"`
	DI2 bool `json:"di2"`
	DI3 bool `json:"di3"`
	DI4 bool `json:"di4"`
	DI5 bool `json:"di5"`
	DI6 bool `json:"di6"`
	DI7 bool `json:"di7"`
}
