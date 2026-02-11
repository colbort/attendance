package dao

import (
	"tg-bot/internal/modes"
	"tg-bot/internal/mysql"
	"time"

	"gorm.io/gorm"
)

type Dao struct {
}

func NewDao() *Dao {
	return &Dao{}
}

func (d *Dao) InsertCompanyInfo(name string, groupId int64, username string, password string) error {
	m := new(modes.CompanyInfo)
	m.Name = &name
	m.GroupId = &groupId
	m.AdminUsername = &username
	m.AdminPassword = &password
	expired := time.Now()
	m.ExpiredAt = &expired
	enable := false
	m.Enable = &enable
	enableEvent := false
	m.EnableEvent = &enableEvent
	return mysql.DB.Create(m).Error
}

func (d *Dao) UpdateCompanyInfo(companyId int64, enable bool) error {
	m := new(modes.CompanyInfo)
	m.EnableEvent = &enable
	return mysql.DB.Model(&modes.CompanyInfo{}).Where("group_id=?", companyId).Updates(m).Error
}

func (d *Dao) UpdateCompanyInfoExpired(companyId int64) error {
	m := new(modes.CompanyInfo)
	err := mysql.DB.Model(&modes.CompanyInfo{}).Where("company_id=?", companyId).First(m).Error
	if err != nil {
		return err
	}
	enable := true
	m.EnableEvent = &enable
	expired := m.ExpiredAt.AddDate(0, 1, 0)
	m.ExpiredAt = &expired
	return mysql.DB.Model(&modes.CompanyInfo{}).Where("company_id=?", companyId).Updates(m).Error
}

func (d *Dao) SelectCompanyInfo() ([]*modes.CompanyInfo, error) {
	var ms []*modes.CompanyInfo
	err := mysql.DB.Model(&modes.CompanyInfo{}).Where("enable=1").Find(&ms).Error
	if err != nil {
		return nil, err
	}
	return ms, nil
}

func (d *Dao) SelectCompanyInfoById(groupId int64, enable *bool) (*modes.CompanyInfo, error) {
	var m *modes.CompanyInfo
	condition := mysql.DB.Model(&modes.CompanyInfo{}).Where("group_id=?", groupId)
	if enable != nil {
		condition = condition.Where("enable=?", *enable)
	}
	err := condition.First(&m).Error
	if err != nil {
		return nil, err
	}
	return m, nil
}

func (d *Dao) SelectCompanyEvent(companyId int64) ([]*modes.CompanyEvent, error) {
	var ms []*modes.CompanyEvent
	err := mysql.DB.Model(&modes.CompanyEvent{}).Where("company_id=? and enable=1", companyId).Find(&ms).Error
	if err != nil {
		return nil, err
	}
	return ms, nil
}

func (d *Dao) SelectCompanyEventByName(companyId int64, name string) (*modes.CompanyEvent, error) {
	var m *modes.CompanyEvent
	err := mysql.DB.Model(&modes.CompanyEvent{}).Where("company_id=? and event_name=? and enable=1", companyId, name).First(&m).Error
	if err != nil {
		return nil, err
	}
	return m, nil
}

func (d *Dao) SelectCompanyRecordById(companyId int64, userId int64, onlyCurrentDay bool) (*modes.CompanyRecord, bool, error) {
	var m modes.CompanyRecord
	currentDay := true
	date := time.Now()
	err := mysql.DB.Model(&modes.CompanyRecord{}).Where("company_id=? and user_id=? and date=?", companyId, userId, date.Format("2006-01-02")).First(&m).Error
	if err == gorm.ErrRecordNotFound && !onlyCurrentDay {
		last := date.AddDate(0, 0, -1)
		currentDay = false
		update := time.Date(date.Year(), date.Month(), date.Day(), 6, 0, 0, 0, date.Location())
		err = mysql.DB.Model(&modes.CompanyRecord{}).Where("company_id=? and user_id=? and date=? and updated_at<?", companyId, userId, last.Format("2006-01-02"), update).First(&m).Error
	}
	if err != nil {
		return nil, currentDay, err
	}
	return &m, currentDay, nil
}

func (d *Dao) InsertCompanyRecord(
	companyId int64,
	companyName string,
	userId int64,
	username string,
	events []*modes.Workflows,
) error {
	date := time.Now().Format("2006-01-02")
	m := new(modes.CompanyRecord)
	m.CompanyId = &companyId
	m.CompanyName = &companyName
	m.UserId = &userId
	m.Username = &username
	m.SetEvents(events)
	m.Date = &date
	return mysql.DB.Create(m).Error
}

func (d *Dao) UpdateCompanyRecord(
	companyId int64,
	userId int64,
	events []*modes.Workflows,
	currentDay bool,
) error {
	date := time.Now()
	if !currentDay {
		date = date.AddDate(0, 0, -1)
	}
	m := new(modes.CompanyRecord)
	m.SetEvents(events)
	return mysql.DB.Model(&modes.CompanyRecord{}).Where("company_id=? and user_id=? and date=?", companyId, userId, date.Format("2006-01-02")).Updates(m).Error
}

func (d *Dao) InsertCompanyEmployee(
	userId int64,
	userName string,
	companyId int64,
	companyName string,
) error {
	m := new(modes.CompanyEmployee)
	m.CompanyId = &companyId
	m.UserId = &userId
	m.UserName = &userName
	m.CompanyName = &companyName
	return mysql.DB.Create(m).Error
}

func (d *Dao) DeleteCompanyEmployee(userId int64) error {
	return mysql.DB.Where("user_id=?", userId).Delete(&modes.CompanyEmployee{}).Error
}

func (d *Dao) SelectCompanyEmployee(userId int64) (*modes.CompanyEmployee, error) {
	var m modes.CompanyEmployee
	return &m, mysql.DB.Where("user_id=?", userId).First(&m).Error
}
