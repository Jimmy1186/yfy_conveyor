package api

import (
	"context"
	"fmt"
	eventbus "kenmec/jimmy/charge_core/infra"
	klog "kenmec/jimmy/charge_core/log"
	"kenmec/jimmy/charge_core/types"
	"time"

	"github.com/simonvetter/modbus"
)

type ModbusClient struct {
	client      *modbus.ModbusClient
	isConnect   bool          //當有確實聯上線
	connectChan chan struct{} // 當連線上時的channel訊號
	readErrChan chan struct{} //readLoop 通知 run() 讀取失敗
	ctx         context.Context
	cancel      context.CancelFunc

	eb *eventbus.EventBus
	reqEb   *eventbus.RequestResponseBus
}

const modbusURL = "tcp://192.168.1.1:502"
const slaveID = 1
const startAddress = 0
const quantity = 8 // WISE-4051 有 8 個 DI 通道

func NewModbusClient(eb *eventbus.EventBus, reqEb *eventbus.RequestResponseBus) *ModbusClient {
	//用來當有人呼叫下面的cancel 配合select ctx.Done()就可以出發
	ctx, cancel := context.WithCancel(context.Background())

	connectChan := make(chan struct{})
	readErrChan := make(chan struct{})

	client := &ModbusClient{
		client:      nil,
		isConnect:   false,
		ctx:         ctx,
		cancel:      cancel,
		connectChan: connectChan,
		readErrChan: readErrChan,

		eb: eb,
		reqEb: reqEb,
	}

	go client.run()
	go client.readLoop()
	go client.reqRes()

	return client
}

// 會一直執行到成功連線
// 如果中途斷線會是有人用context來傳送結束訊號
// 就會結束這邊的goroutine
func (mc *ModbusClient) run() {

	for {
		err := mc.connect()

		if err != nil {
			mc.isConnect = false

			select {
			case <-mc.ctx.Done():
				return
			default:

				time.Sleep(3 * time.Second)
				continue
			}
		}

		mc.isConnect = true
		close(mc.connectChan)

		select {
		case <-mc.readErrChan:
			mc.isConnect = false
			mc.client.Close()
			mc.connectChan = make(chan struct{})

		case <-mc.ctx.Done():
			mc.isConnect = false
			if mc.client != nil {
				mc.client.Close()
			}

			return
		}

	}
}

func (mc *ModbusClient) connect() error {
	client, err := modbus.NewClient(&modbus.ClientConfiguration{
		URL:     modbusURL,
		Timeout: 5 * time.Second,
	})

	if err != nil {
		fmt.Errorf("modbus connect error:%v", err)
		return err
	}

	client.SetUnitId(slaveID)
	mc.client = client

	if openErr := client.Open(); openErr != nil {
		fmt.Errorf("無法連接到 Modbus 伺服器 (%s): %v", modbusURL, openErr)
		klog.Logger.Error(fmt.Sprintf("無法連接到 Modbus 伺服器 (%s): %v", modbusURL, openErr))
		return openErr
	}

	// 已經連線到就用channel來通知說已經連線到
	// close(mc.connectChan)

	return nil
}

func (mc *ModbusClient) Close() {
	mc.cancel()
}

func (mc *ModbusClient) WaitForConnection() {
	<-mc.connectChan
	klog.Logger.Info("Im connect!!")
}

func (mc *ModbusClient) readLoop() {

	for {
		<-mc.connectChan //在此等待連線好了之後在往下

		results, err := mc.client.ReadDiscreteInputs(startAddress, quantity)

		if err != nil {

			klog.Logger.Error(fmt.Sprintf("error when read: %v", err))
			//讀取有問題 通知連線func重新新連線
			mc.cancel()
			continue
		}

		deviceInput := []bool{}

		for _, status := range results {
			// status == true 表示輸入為 '1' (閉合或濕接點高電壓)
			// status == false 表示輸入為 '0' (開啟或濕接點低電壓)
		

			deviceInput = append(deviceInput, status)

			//fmt.Printf("DI Channel %d (Address %d): %s\n", i, startAddress+i, state)
		}

		mc.eb.Publish("conveyor.status", types.ConveyorStatus{
			DI0: deviceInput[0],
			DI1: deviceInput[1],
			DI2: deviceInput[2],
			DI3: deviceInput[3],
			DI4: deviceInput[4],
			DI5: deviceInput[5],
			DI6: deviceInput[6],
			DI7: deviceInput[7],
		})

	}

}


func (mc *ModbusClient) reqRes(){

	mc.reqEb.RegisterHandler("tcp.status", func(ctx context.Context, req eventbus.Request) (interface{}, error) {

		return mc.isConnect , nil
	})


}