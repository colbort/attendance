package modes

type CompanyEmployee struct {
	Id          *int64
	UserId      *int64
	UserName    *string
	CompanyId   *int64
	CompanyName *string
}

func (CompanyEmployee) TableName() string {
	return "t_company_employee"
}
