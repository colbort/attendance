package modes

import "time"

type CompanyInfo struct {
	Id            *int64
	Name          *string
	GroupId       *int64
	AdminUsername *string
	AdminPassword *string
	Enable        *bool
	EnableEvent   *bool
	ExpiredAt     *time.Time
	CreatedAt     *time.Time
	UpdatedAt     *time.Time
}

func (CompanyInfo) TableName() string {
	return "t_company_info"
}
