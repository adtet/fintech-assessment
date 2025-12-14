package datastores

import (
	"fmt"

	"assessment.com/gateway/entities"
	l "assessment.com/gateway/utils/logger"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var(
	DB *gorm.DB
)

func InitDB(host, user, password, name string, port int) {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=disable TimeZone=Asia/Shanghai", host, user, password, name, port)

	var err error

	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		l.Log.Error(l.Fields{
			"host":     host,
			"user":     user,
			"password": password,
			"dbName":   name,
			"port":     port,
		}, nil, "error connected to database")
	}

}

func Migration(flag_new bool, dst ...interface{}) (err error) {

	if flag_new {
		err = DB.Migrator().DropTable(dst...)

		if err != nil {
			remark := "error drop"
			l.Log.Error(l.Fields{
				"error": remark,
			}, nil, remark)
			err = fmt.Errorf(remark)
			return
		}
	}

	err = DB.AutoMigrate(dst...)

	if err != nil {
		remark := "error migrate"
		l.Log.Error(l.Fields{
			"error": remark,
		}, nil, remark)
		err = fmt.Errorf(remark)
		return
	}

	return
}

func Begin() (tx *gorm.DB) {
	tx = DB.Begin()
	return
}

func RollBack(tx *gorm.DB) (err error) {

	err = tx.Rollback().Error

	if err != nil {
		l.Log.Error(l.Fields{
			"error": err.Error(),
		}, nil, "failed to to rollback database transaction")
	}
	return
}

func Commit(tx *gorm.DB) (err error) {

	err = tx.Commit().Error

	if err != nil {
		l.Log.Error(l.Fields{
			"error": err.Error(),
		}, nil, "failed to to commit database transaction")
	}

	return
}

func CreateUser(tx *gorm.DB, request entities.User) (err error) {

	err = tx.Select("user_id", "name", "nik", "no_hp", "hash_pin").Create(&request).Error

	if err != nil {
		l.Log.Error(l.Fields{
			"error": err.Error(),
			"name":  request.Name,
			"nik":   request.NIK,
		}, nil, "failed to lock user")
	}

	return
}

func CreateAccount(tx *gorm.DB, request entities.Account) (err error) {

	err = tx.Select("account_no", "user_id").Create(&request).Error

	if err != nil {
		l.Log.Error(l.Fields{
			"error":      err.Error(),
			"user_id":    request.UserID,
			"account_no": request.AccountNo,
		}, nil, "failed to create user")
	}

	return
}

func GetAccountbyUserID(user_id string) (account entities.Account, err error) {

	// sql := `SELECT account_no from accounts where user_id = $1`

	// err = DB.Raw(sql, user_id).Scan(&account).Error

	err = DB.Where("user_id = ?", user_id).First(&account).Error

	if err != nil {
		l.Log.Error(l.Fields{
			"error":   err.Error(),
			"user_id": user_id,
		}, nil, "failed to query Account user")
	}

	return
}

func CheckNoHpUsers(no_hp string) (users entities.User, err error) {

	err = DB.Where("no_hp = ?", no_hp).First(&users).Error

	if err != nil {
		l.Log.Error(l.Fields{
			"error": err.Error(),
			"no_hp": no_hp,
		}, nil, "failed to query no_hp user")
		return
	}

	return
}

func CheckNIKUsers(nik string) (users entities.User, err error) {

	err = DB.Where("nik = ?", nik).First(&users).Error

	if err != nil {
		l.Log.Error(l.Fields{
			"error": err.Error(),
			"nik":   nik,
		}, nil, "failed to query nik user")
		return
	}

	return
}

func CheckPINUsers(hashPin string) (users entities.User, err error) {

	err = DB.Where("hash_pin = ?", hashPin).First(&users).Error

	if err != nil {
		l.Log.Error(l.Fields{
			"error":    err.Error(),
			"hash_pin": hashPin,
		}, nil, "failed to query pin user")
		return
	}

	return
}

func CheckAccPINUsers(accountNo,hashPin string)(users entities.User,err error){

	sql := `SELECT 
			users.user_id
			,users.id_seq
			,users.name
			,users.nik
			,users.no_hp
			,users.hash_pin
			,users.pin_attempt
			,users.pin_locked 
			FROM users
			JOIN accounts ON accounts.user_id = users.user_id
			WHERE users.hash_pin = ? 
			AND accounts.account_no = ? `
	
	err = DB.Raw(sql,hashPin,accountNo).First(&users).Error
	
	if err != nil {
		l.Log.Error(l.Fields{
			"error": err.Error(),
		}, nil, "failed to check pin users")
	}	

	return
}

func CheckAccount(accountNo string) (account entities.Account, err error) {

	err = DB.Where("account_no = ?", accountNo).First(&account).Error

	if err != nil {
		l.Log.Error(l.Fields{
			"error":      err.Error(),
			"account_no": accountNo,
		}, nil, "failed to query account")
		return
	}

	return
}

func GetTrxByAccountNo(accountNo string) (transaction []entities.Transaction, err error) {

	err = DB.Where("account_no = ?", accountNo).Find(&transaction).Error

	if err != nil {
		l.Log.Error(l.Fields{
			"error":      err.Error(),
			"account_no": accountNo,
		}, nil, "failed to query transaction")
		return
	}

	return
}

func GetTrxByPeriode(startDate, endDate string) (transaction []entities.Transaction, err error) {

	err = DB.Where("trx_date::date between to_date(?,'yyyy-MM-dd') AND to_date(?,'yyyy-MM-dd')", startDate, endDate).Find(&transaction).Error

	if err != nil {
		l.Log.Error(l.Fields{
			"error":      err.Error(),
			"start_date": startDate,
			"end_date":   endDate,
		}, nil, "failed to query transaction")
		return
	}

	return
}