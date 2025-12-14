package datastores

import (
	"fmt"

	"assessment.com/core/entities"
	l "assessment.com/core/utils/logger"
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

func CreateSingleTrx(tx *gorm.DB, request entities.Transaction) (err error) {

	err = tx.Select("transaction_id", "transaction_no", "account_no", "trx_date", "transaction_type", "rec", "pay").Create(&request).Error

	if err != nil {
		l.Log.Error(l.Fields{
			"error":      err.Error(),
			"account_no": request.AccountNo,
		}, nil, "failed to create transaction")
	}

	return
}

func CreateMultipleTrx(tx *gorm.DB, request []*entities.Transaction) (err error) {

	err = tx.Select("transaction_id", "transaction_no", "account_no", "trx_date", "transaction_type", "rec", "pay").Create(request).Error

	if err != nil {
		l.Log.Error(l.Fields{
			"error":        err.Error(),
			"account_deb":  request[0].AccountNo,
			"account_cred": request[1].AccountNo,
		}, nil, "failed to create transaction")
	}
	return
}

func UpdateBalanceAccount(tx *gorm.DB, request entities.Account) (err error) {

	var accountModel entities.Account

	err = tx.Model(&accountModel).Where("account_no = ?", request.AccountNo).Update("balance", gorm.Expr("balance + ?",request.Balance)).Error

	if err != nil {
		l.Log.Error(l.Fields{
			"error":      err.Error(),
			"account_no": request.AccountNo,
		}, nil, "failed to Update Balance")
	}

	return
}

