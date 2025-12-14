package models

import "assessment.com/gateway/entities"

type RequestDaftar struct {
	Name      string `json:"nama" validate:"required"`
	NIK       string `json:"nik" validate:"required"`
	NoHp      string `json:"no_hp" validate:"required"`
	PIN       string `json:"pin" validate:"required,numeric,len=6"`
	UserID    string
	AccountNo string
}

type GeneralResponse struct {
	Status string `json:"status"`
	Remark string `json:"remark"`
}

type ResponseDaftar struct {
	GeneralResponse
	Data AccountNo `json:"data"`
}

type AccountNo struct {
	AccountNo string `json:"no_rekening"`
}

type ResponseMiddleware struct {
	Status string `json:"status"`
	Remark string `json:"remark"`
}

type RequestTopup struct {
	AccountNo string  `json:"no_rekening" validate:"required"`
	Amount    float64 `json:"nominal" validate:"required,gt=0"`
}

// type ResponseTopup struct {
// 	Status  string  `json:"status"`
// 	Remark  string  `json:"remark"`
// }

type RequestWithDraw struct {
	AccountNo string  `json:"no_rekening" validate:"required"`
	Amount    float64 `json:"nominal" validate:"required,gt=0"`
}

// type ResponseWithDraw struct {
// 	Status  string  `json:"status"`
// 	Remark  string  `json:"remark"`
// }

type RequestTransfer struct {
	AccountSource string  `json:"no_rekening_asal" validate:"required"`
	AccountDest   string  `json:"no_rekening_tujuan" validate:"required"`
	Amount        float64 `json:"nominal" validate:"required,gt=0"`
}

type ResponseTransfer struct {
	Status  string  `json:"status"`
	Remark  string  `json:"remark"`
	Balance float64 `json:"saldo"`
}

type RequestSaldo struct {
	AccountNo string
}

type ResponseSaldo struct {
	Status  string  `json:"status"`
	Remark  string  `json:"remark"`
	Balance float64 `json:"saldo"`
}

type RequestMutasi struct {
	AccountNo string
}

type ResponseMutasi struct {
	Status string   `json:"status"`
	Remark string   `json:"remark"`
	Data   []Mutasi `json:"data"`
}

type Mutasi struct {
	TrxDate         string  `json:"waktu"`
	TransactionType string  `json:"kode_transaksi"`
	Amount          float64 `json:"nominal"`
}

type RequestSum struct {
	StartDate string
	EndDate   string
}

type ResponseSum struct {
	AmountTransfer float64
	AmountTabung   float64
	AmountTarik    float64
}

type ResponseAccount struct {
	GeneralResponse
	Data entities.Account `json:"data"`
}
