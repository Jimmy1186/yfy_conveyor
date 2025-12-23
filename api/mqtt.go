package api

import (
	"encoding/json"
	"fmt"
	"time"

	"kenmec/jimmy/charge_core/config"
	eventbus "kenmec/jimmy/charge_core/infra"
	klog "kenmec/jimmy/charge_core/log"
	"kenmec/jimmy/charge_core/types"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

type MQTT_Client struct {
	client  mqtt.Client
	configs MQTT_Config
	eb      *eventbus.EventBus
	reqEb   *eventbus.RequestResponseBus
}

type MQTT_Config struct {
	broker   string
	clientID string

	user     string
	password string

	subscribeTopic []string
}

func NewMQTTClient(eb *eventbus.EventBus, reqEb *eventbus.RequestResponseBus, cfg *config.Config) *MQTT_Client {

	configs := MQTT_Config{
		broker:         "tcp://localhost:1883",
		clientID:       fmt.Sprintf("go_charger_%d", time.Now().UnixNano()),
		user:           "admin",
		password:       "admin",
		subscribeTopic: []string{},
	}
	m := &MQTT_Client{eb: eb, reqEb: reqEb, configs: configs}

	opts := mqtt.NewClientOptions()

	opts.AddBroker(configs.broker)
	opts.SetClientID(configs.clientID)
	opts.SetUsername(configs.user)
	opts.SetPassword(configs.password)

	opts.SetAutoReconnect(true)
	opts.SetConnectRetry(true)
	opts.SetConnectRetryInterval(3 * time.Second)

	opts.SetConnectionLostHandler(func(c mqtt.Client, err error) {
		klog.Logger.Warn(fmt.Sprintf("⚠️ MQTT 斷線: %v", err))
	})

	opts.SetOnConnectHandler(func(cli mqtt.Client) {
		klog.Logger.Info("🔌 MQTT 已連線 / 已重新連線成功")

		reqName := "tcp.status"

		// Check if handler exists before requesting
		if !reqEb.HasHandler(reqName) {
			klog.Logger.Warn(fmt.Sprintf("⚠️ Handler %s not ready yet, skipping status check", reqName))
			return
		}

		response, err := reqEb.Request(reqName, types.ReqTCPStatus{})
		if err != nil {
			klog.Logger.Error(fmt.Sprintf("❌ Failed to get TCP status: %v", err))
			return
		}
		data := response.Data.(bool)
		// m.pubTpc(data.IsConnect)
		m.pubTpc(data)
		// Subscribe to topics...
		if len(m.configs.subscribeTopic) != 0 {
			for _, v := range m.configs.subscribeTopic {
				m.Subscribe(v)
				klog.Logger.Info("🔄 已自動重新訂閱主題: " + v)
			}
		}
	})

	m.client = mqtt.NewClient(opts)

	token := m.client.Connect()
	token.Wait()

	if token.Error() != nil {
		klog.Logger.Error(fmt.Sprintf("❌ 連線失敗: %v", token.Error()))

	} else {
		klog.Logger.Info("✅ 成功連線到 MQTT Broker")

	}

	go m.subEb()
	go m.heartBeat()
	return m
}

func (m *MQTT_Client) Subscribe(topic string) {

}

func (m *MQTT_Client) subEb() {
	m.eb.Subscribe("conveyor.status", func(data interface{}) {
		d := data.(types.ConveyorStatus)

		payload, err := json.Marshal(d)

		if err != nil {
			klog.Logger.Error(fmt.Sprintf("❌ Failed to marshal JSON payload: %v", err))
			return
		}

		token := m.client.Publish("conveyor/status", 0, true, payload)

		token.Wait()
		if token.Error() != nil {
			klog.Logger.Error(fmt.Sprintf("❌ Publish to topic [%s] failed: %v", "conveyor/status", token.Error()))
		}

	})
}

func (m *MQTT_Client) pubTpc(isConnect bool) {

	pubData := types.ConnectionTcp{

		IsConnect: isConnect,
		Msg:       "",
	}

	payload, err := json.Marshal(pubData)

	if err != nil {
		klog.Logger.Error(fmt.Sprintf("❌ Failed to marshal JSON payload: %v", err))
		return
	}

	klog.Logger.Info(fmt.Sprintf(`MQTT Send to QAMS is connect: %v`, isConnect))

	prefixTopic := "conveyor/connection/tcp"

	token := m.client.Publish(prefixTopic, 0, true, payload)
	token.Wait()
	if token.Error() != nil {
		klog.Logger.Error(fmt.Sprintf("❌ Publish to topic [%s] failed: %v", "charge_station/connection/tcp", token.Error()))
	}

}

func (m *MQTT_Client) heartBeat() {
	i := 0
	for range time.Tick(time.Second * 6) {
		if i >= 1000 {
			i = 0
		}

		token := m.client.Publish("charge_station/heartbeat", 0, true, string(i))
		token.Wait()
		if token.Error() != nil {
			klog.Logger.Error(fmt.Sprintf("❌ Publish to topic [%s] failed: %v", "charge_station/heartbeat", token.Error()))
		}
		i++
	}
}
