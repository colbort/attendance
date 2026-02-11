package internal

import (
	"fmt"
	"time"
)

type TgBotConfig struct {
	Token  string
	ChatID int64
}

type UsdtResp struct {
	Code  int    `json:"code"`
	Msg   string `json:"msg"`
	EnMsg string `json:"enMsg"`
	Data  struct {
		Type    string `json:"type"`
		Network string `json:"network"`
		Hash    string `json:"hash"`
		TxCount int    `json:"txCount"`
		Txs     []struct {
			Type          string `json:"type"`
			Network       string `json:"network"`
			BlockNo       int    `json:"block_no"`
			Height        int    `json:"height"`
			Index         int    `json:"index"`
			Time          int64  `json:"time"`
			Txid          string `json:"txid"`
			Confirmations int    `json:"confirmations"`
			From          string `json:"from"`
			FromAlias     string `json:"fromAlias,omitempty"`
			To            string `json:"to"`
			Value         string `json:"value"`
			Token         string `json:"token"`
		} `json:"txs"`
	} `json:"data"`
}

type Trc20Resp struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data []struct {
		ID          int     `json:"id"`
		TxID        string  `json:"txID"`
		BlockNumber int     `json:"blockNumber"`
		From        string  `json:"from"`
		To          string  `json:"to"`
		Type        string  `json:"type"`
		Amount      float64 `json:"amount"`
		BlockTs     int64   `json:"block_ts"`
		Confirmed   int     `json:"confirmed"`
		ContractRet string  `json:"contractRet"`
		FinalResult string  `json:"finalResult"`
		QueryAddr   string  `json:"query_addr"`
		Rt          string  `json:"rt"`
		TxIDShort   string  `json:"txID_short"`
		AmountInt   int     `json:"amount_int"`
		AmountPoint int     `json:"amount_point"`
	} `json:"data"`
	Count int `json:"count"`
}

type PaymentResult struct {
	TxID   string
	From   string
	Amount float64
	Time   int64
}

func formatDuration(duration time.Duration) string {
	// 计算总分钟数
	totalMinutes := int(duration.Minutes())

	// 计算天数、小时数和分钟数
	days := totalMinutes / (24 * 60)
	hours := (totalMinutes % (24 * 60)) / 60
	minutes := totalMinutes % 60

	// 格式化结果
	var result string
	if days > 0 {
		result = fmt.Sprintf("%d天", days)
	}
	if hours > 0 || days > 0 {
		result += fmt.Sprintf("%d小时", hours)
	}
	if minutes > 0 || len(result) == 0 {
		result += fmt.Sprintf("%d分钟", minutes)
	}

	return result
}
