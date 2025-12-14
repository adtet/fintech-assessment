package entities

import "time"

type User struct {
	UserID      string    `gorm:"primaryKey;column:user_id;type:varchar(255);not null"`
	IDSeq       uint      `gorm:"unique;column:id_seq;type:int;autoIncrement"`
	Name        string    `gorm:"column:name;type:varchar(255);not null"`
	NIK         string    `gorm:"unique;column:nik;type:varchar(255);not null"`
	PhoneNumber string    `gorm:"unique;column:no_hp;type:varchar(255);not null"`
	HashPIN     string    `gorm:"column:hash_pin;type:varchar(255);not null"`
	PinAttempt  int       `gorm:"column:pin_attempt;default:0"`
	PinLocked   bool      `gorm:"column:pin_locked;default:false"`
	Accounts    []Account `gorm:"foreignKey:UserID;references:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}

type Account struct {
	AccountNo    string        `gorm:"primaryKey;column:account_no;type:varchar(255);not null" json:"account_no"`
	Balance      float64       `gorm:"column:balance;type:decimal;default:0" json:"balance"`
	UserID       string        `gorm:"index;column:user_id;type:varchar(255);not null" json:"-"`
	IDSeq        uint          `gorm:"unique;column:id_seq;type:int;autoIncrement" json:"-"`
	Transactions []Transaction `gorm:"foreignKey:AccountNo;references:AccountNo;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
}

type Transaction struct {
	TransactionID   string    `gorm:"primaryKey;column:transaction_id;type:varchar(255);not null"`
	TransactionNo   string    `gorm:"index;column:transaction_no;type:varchar(255);not null"`
	AccountNo       string    `gorm:"index;column:account_no;type:varchar(255);not null"`
	TrxDate         time.Time `gorm:"column:trx_date;not null;autoCreateTime;type:timestamp"`
	TransactionType string    `gorm:"index;column:transaction_type;type:varchar(255);not null"`
	AmountRec       float64   `gorm:"column:rec;type:decimal;default:0"`
	AmountPay       float64   `gorm:"column:pay;type:decimal;default:0"`
	IDSeq           uint      `gorm:"unique;column:id_seq;type:int;autoIncrement"`
}

type RedisProducer struct {
	TrxDate   string  `json:"tanggal_transaksi"`
	AccountNo string  `json:"no_rekening"`
	Amount    float64 `json:"nominal"`
	JenisTRX  string  `json:"jenis_transaksi"`
}