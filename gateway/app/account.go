package app

import (
	"assessment.com/gateway/datastores"
	"assessment.com/gateway/entities"
	l "assessment.com/gateway/utils/logger"
)


func GetAccount(accountNo string)(data entities.Account,remark,status string,err error){
	
	data,err = datastores.CheckAccount(accountNo)
	if err != nil{
		remark = FAIL_GET_ACCOUNT
		status = STATUS_NOK
		l.Log.Error(l.Fields{
			"error":err.Error(),
		},accountNo,remark)
		return
	}

	remark = SUCCESS_GET_ACCOUNT
	status = STATUS_OK

	return
}