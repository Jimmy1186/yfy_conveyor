package main

import (
	"kenmec/jimmy/charge_core/api"
	"kenmec/jimmy/charge_core/config"
	eventbus "kenmec/jimmy/charge_core/infra"
	"kenmec/jimmy/charge_core/log"
	// 導入 Modbus 函式庫
)

func main() {
	log.InitLog()
	config, err := config.LoadConfig()

	if err != nil {
		panic("Could not load config")
	}

	eb := eventbus.New()
	reqbus := eventbus.NewReqBus()

	api.NewModbusClient(eb,reqbus)

	api.NewMQTTClient(eb, reqbus, config)

	select {}
}
