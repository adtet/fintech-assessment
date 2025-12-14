package app

import (
	"fmt"
	"strconv"

	"assessment.com/gateway/datastores"
	"assessment.com/gateway/entities"
	"assessment.com/gateway/models"
	"assessment.com/gateway/utils"
	l "assessment.com/gateway/utils/logger"
)

func Daftar(request models.RequestDaftar) (account models.AccountNo, status string, err error) {

	var reqCreateUser entities.User
	var reqCreateAccount entities.Account

	userID, account_no := utils.GetAccountID()

	request.UserID = userID
	request.AccountNo = strconv.FormatInt(account_no, 10)

	tx := datastores.Begin()

	hashPin, err := utils.AESEncrypted(request.PIN)

	if err != nil {
		status = STATUS_NOK
		remark := FAIL_ENCRYPT_PIN
		l.Log.Error(l.Fields{"error": err.Error()}, request, remark)
		err = fmt.Errorf(remark)
		return
	}

	nikUser, err := datastores.CheckNIKUsers(request.NIK)

	if err == nil {
		status = STATUS_NOK
		remark := FAIL_NIK_EXISTED
		l.Log.Error(l.Fields{
			"error": remark,
			"no_hp": nikUser.NIK,
		}, request, remark)
		err = fmt.Errorf(remark)
		return
	}

	nohpUser, err := datastores.CheckNoHpUsers(request.NoHp)

	if err == nil {
		status = STATUS_NOK
		remark := FAIL_NOHP_EXISTED
		l.Log.Error(l.Fields{
			"error": remark,
			"no_hp": nohpUser.PhoneNumber,
		}, request, remark)
		err = fmt.Errorf(remark)
		return
	}

	reqCreateUser.UserID = request.UserID
	reqCreateUser.Name = request.Name
	reqCreateUser.NIK = request.NIK
	reqCreateUser.PhoneNumber = request.NoHp
	reqCreateUser.HashPIN = hashPin

	err = datastores.CreateUser(tx, reqCreateUser)

	if err != nil {
		status = STATUS_NOK
		remark := err.Error()
		l.Log.Error(l.Fields{
			"error": remark,
		}, request, remark)

		datastores.RollBack(tx)

		return
	}

	reqCreateAccount.AccountNo = request.AccountNo
	reqCreateAccount.UserID = request.UserID

	err = datastores.CreateAccount(tx, reqCreateAccount)

	if err != nil {
		status = STATUS_NOK
		remark := err.Error()
		l.Log.Error(l.Fields{
			"error": remark,
		}, request, remark)

		datastores.RollBack(tx)

		return
	}

	datastores.Commit(tx)

	accounts, err := datastores.GetAccountbyUserID(request.UserID)

	if err != nil {
		status = STATUS_NOK
		remark := err.Error()
		l.Log.Error(l.Fields{
			"error": remark,
		}, request, remark)

		return
	}

	// for _, acc := range accounts {
	// 	listAccountNo = append(listAccountNo, models.AccountNo{
	// 		AccountNo: acc.AccountNo,
	// 	})
	// }

	account.AccountNo = accounts.AccountNo

	l.Log.Info(l.Fields{"data_account":accounts}, nil, "info accounts")

	status = "OK"

	return
}


func ValidateAccount(accountNo ,pin string)(remark string,err error){

	hashPin,err := utils.AESEncrypted(pin)

	if err != nil{
		remark = err.Error()
		l.Log.Error(l.Fields{
			"error":err.Error(),
		},pin,remark)
		return
	}

	dataUser,err := datastores.CheckAccPINUsers(accountNo,hashPin)

	if err != nil{
		remark = err.Error()

		l.Log.Error(l.Fields{
			"error":err.Error(),
		},hashPin,remark)
		return
	}

	l.Log.Info(l.Fields{
		"users":dataUser,
	},nil,"info user acc pin")
	
	remark = STATUS_OK



	return
}