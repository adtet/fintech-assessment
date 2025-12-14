package utils

import (

	"github.com/google/uuid"
)

func GetTrxNo()(trxNo int64,trxId string){
	uniqueID := uuid.New().ID()
	trxNo = int64(uniqueID)
	trxId = uuid.NewString()
	
	return
}

func GetAccountID()(user_id string,account_no int64){
	uniqueID := uuid.New().ID()
	account_no = int64(uniqueID)
	user_id = uuid.New().String()
	
	return
}