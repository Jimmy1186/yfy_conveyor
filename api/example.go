package api

import (
	"fmt"
	"log"
	"time"

	// 導入 Modbus 函式庫
	"github.com/simonvetter/modbus"
)

func exp() {
	// --- Modbus 配置參數 (請根據您的設備修改) ---
	// 建議使用您 WISE-4051 的實際 IP 地址
	const modbusURL = "tcp://192.168.1.1:502"
	const slaveID = 1 // WISE-4000 預設的 Unit ID 是 1

	// 離散輸入 (Discrete Input) 的起始 Modbus 地址。
	// 在 Modbus 0x/1x 類型中，第一個 DI 通常是地址 1，但在許多程式庫中，這對應到索引 0。
	const startAddress = 0
	const quantity = 8 // WISE-4051 有 8 個 DI 通道

	// 1. 創建 Modbus 客戶端
	client, err := modbus.NewClient(&modbus.ClientConfiguration{
		URL:     modbusURL,
		Timeout: 5 * time.Second, // 連線超時時間
	})
	if err != nil {
		log.Fatalf("無法建立 Modbus 客戶端: %v", err)
	}

	// 設置 Unit ID (Slave ID)
	client.SetUnitId(slaveID)

	// 2. 連接到 WISE-4051
	if err := client.Open(); err != nil {
		log.Fatalf("無法連接到 Modbus 伺服器 (%s): %v", modbusURL, err)
	}
	defer client.Close() // 確保在 main 函數結束時關閉連線

	fmt.Printf("成功連接到 WISE-4051 (%s)...\n", modbusURL)

	// 3. 讀取離散輸入 (Function Code 02)
	// ReadDiscreteInputs 函式會讀取一組布林值 (bool)
	results, err := client.ReadDiscreteInputs(startAddress, quantity)
	if err != nil {
		log.Fatalf("讀取 Modbus 離散輸入失敗: %v", err)
	}

	// 4. 顯示結果
	fmt.Println("\n--- 數位輸入 (DI) 狀態 ---")

	for i, status := range results {
		// status == true 表示輸入為 '1' (閉合或濕接點高電壓)
		// status == false 表示輸入為 '0' (開啟或濕接點低電壓)
		var state string
		if status {
			state = "ON (高電位/閉合)"
		} else {
			state = "OFF (低電位/開啟)"
		}
		fmt.Printf("DI Channel %d (Address %d): %s\n", i, startAddress+i, state)
	}

}
