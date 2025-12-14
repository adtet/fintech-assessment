package models

type RedisConsumer struct {
	TrxDate   string  `json:"tanggal_transaksi"`
	AccountNo string  `json:"no_rekening"`
	Amount    float64 `json:"nominal"`
	JenisTRX  string  `json:"jenis_transaksi"`
}