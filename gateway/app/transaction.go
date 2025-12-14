package app

import (
	"fmt"

	"assessment.com/gateway/datastores"
	"assessment.com/gateway/entities"
	"assessment.com/gateway/models"
	"assessment.com/gateway/utils"
	l "assessment.com/gateway/utils/logger"
)

func Topup(request models.RequestTopup)(remark ,status string,err error){

	var redisProd entities.RedisProducer

	_, err = datastores.CheckAccount(request.AccountNo)

	if err != nil {
		remark = FAIL_FORBIDDEN_ACCOUNT
		l.Log.Error(l.Fields{
			"error": err.Error(),
		}, request, remark)
		return
	}

	redisProd.AccountNo = request.AccountNo
	redisProd.Amount = request.Amount
	redisProd.JenisTRX = "C"
	redisProd.TrxDate = utils.DateTimeNow()

	err = datastores.RedisProducer(redisProd)

	if err != nil {
		remark = FAIL_TRX_TOPUP
		status = STATUS_NOK
		l.Log.Error(l.Fields{
			"error": err.Error(),
		}, redisProd, remark)

		return
	}

	remark = SUCCESS_TRX_TOPUP
	status = STATUS_OK

	return
}

func WithDraw(request models.RequestWithDraw) ( remark,status string, err error) {

	var redisProd entities.RedisProducer

	dataAccount, err := datastores.CheckAccount(request.AccountNo)

	if err != nil {
		remark = FAIL_FORBIDDEN_ACCOUNT
		status = STATUS_NOK
		l.Log.Error(l.Fields{
			"error": err.Error(),
		}, request, remark)
		return
	}

	if dataAccount.Balance < request.Amount {
		remark = FAIL_BALANCE
		status = STATUS_NOK
		l.Log.Error(l.Fields{
			"error": remark,
		}, request, remark)
		err = fmt.Errorf(remark)
		return
	}

	redisProd.AccountNo = request.AccountNo
	redisProd.Amount = request.Amount
	redisProd.JenisTRX = "D"
	redisProd.TrxDate = utils.DateTimeNow()

	err = datastores.RedisProducer(redisProd)

	if err != nil {
		remark = FAIL_TRX_WITHDRAW
		status = STATUS_NOK
		l.Log.Error(l.Fields{
			"error": err.Error(),
		}, redisProd, remark)

		return
	}

	remark = SUCCESS_TRX_WITHDRAW
	status = STATUS_OK

	return
}