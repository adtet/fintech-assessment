package app

import (
	"strconv"
	"time"

	"assessment.com/core/datastores"
	"assessment.com/core/entities"
	"assessment.com/core/models"
	"assessment.com/core/utils"
	l "assessment.com/core/utils/logger"
)

func TrxTabungTarik(request models.RedisConsumer) (err error) {
	var reqTrx entities.Transaction
	var reqAccount entities.Account
	var amount = 0.0

	trxNo, trxID := utils.GetTrxNo()

	trxDate, err := time.Parse(TIME_LAYOUT, request.TrxDate)

	if err != nil {
		remark := FAIL_TIME_PARSE
		l.Log.Error(l.Fields{
			"error": err.Error(),
		}, request, remark)
		return
	}

	reqTrx.TransactionID = trxID
	reqTrx.TransactionNo = strconv.FormatInt(trxNo, 10)
	reqTrx.AccountNo = request.AccountNo
	reqTrx.TrxDate = trxDate
	reqTrx.TransactionType = request.JenisTRX

	if request.JenisTRX == "C" {
		reqTrx.AmountRec = request.Amount
		amount = request.Amount
	} else if request.JenisTRX == "D" {
		reqTrx.AmountPay = request.Amount
		amount = request.Amount * -1
	}

	tx := datastores.Begin()

	err = datastores.CreateSingleTrx(tx, reqTrx)

	if err != nil {
		remark := FAIL_TRANSACTION
		l.Log.Error(l.Fields{
			"error": err.Error(),
		}, reqTrx, remark)

		datastores.RollBack(tx)
		return
	}

	reqAccount.AccountNo = request.AccountNo
	reqAccount.Balance = amount

	err = datastores.UpdateBalanceAccount(tx, reqAccount)

	if err != nil {
		remark := FAIL_TRANSACTION
		l.Log.Error(l.Fields{
			"error": err.Error(),
		}, reqTrx, remark)

		datastores.RollBack(tx)
		return
	}

	datastores.Commit(tx)

	return
}