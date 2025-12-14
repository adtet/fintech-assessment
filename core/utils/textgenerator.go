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