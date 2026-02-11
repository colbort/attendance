package modes

import (
	"encoding/json"
	"time"
)

type Workflows struct {
	Name      string
	Time      string
	EventId   int64
	IsLast    bool
	EventName string
	Count     int
}

type CompanyRecord struct {
	Id          *int64
	CompanyId   *int64
	CompanyName *string
	UserId      *int64
	Username    *string
	Events      *string
	Date        *string
	CreatedAt   *time.Time
	UpdatedAt   *time.Time
}

func (CompanyRecord) TableName() string {
	return "t_company_record"
}

func (c *CompanyRecord) SetEvents(events []*Workflows) {
	temp, err := json.Marshal(events)
	data := ""
	if err == nil {
		data = string(temp)
	}
	c.Events = &data
}

func (c *CompanyRecord) GetEvents() ([]*Workflows, error) {
	var es []*Workflows
	err := json.Unmarshal([]byte(*c.Events), &es)
	if err != nil {
		return nil, err
	}
	return es, nil
}
