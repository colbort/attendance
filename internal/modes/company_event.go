package modes

import (
	"encoding/json"
)

type CompanyEvent struct {
	Id               *int64  //
	CompanyId        *int64  //
	CompanyName      *string //
	EventName        *string //
	EventTime        *string // 需要在固定时间点完成的事件
	ErrorMsg         *string // 未完成的错误提示
	ErrorTipOptions  *string // 错误提示选项
	IsFixedTime      *bool   // 是否固定时间点的事件
	IsFixedTimeEvent *bool   // 事件流程是否固定时间
	EventDuration    *string // 没有固定时间的事件流程
	Command          *string //
	Enable           *bool   //
}

type Command struct {
	Title           string
	Data            string
	ErrorMsg        string
	Time            string
	ErrorTipOptions string
}

func (CompanyEvent) TableName() string {
	return "t_company_event"
}

func (c *CompanyEvent) GetCommand() ([]*Command, error) {
	var cs []*Command
	err := json.Unmarshal([]byte(*c.Command), &cs)
	return cs, err
}
