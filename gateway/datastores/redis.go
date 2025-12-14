package datastores

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/go-redis/redis/v8"
	
	"assessment.com/gateway/entities"
	l "assessment.com/gateway/utils/logger"
)

var (
	STREAM string
	HOST string
	PORT int
	RDB *redis.Client
	FAIL_CONVERT_REDIS       = "convert failed"

)


func InitRedis(host,stream string,port int){
	HOST = host
	STREAM = stream
	PORT = port
	createConnection()
}

func createConnection(){
	RDB = redis.NewClient(&redis.Options{
		Addr : fmt.Sprintf(`%[1]v:%[2]v`,HOST,PORT),
		Password: "",               
		DB:       0,                
	})
}


func RedisProducer(message entities.RedisProducer )(err error){
	ctx := context.Background()
	
	

	msgJson,err:= json.Marshal(message)

	if err != nil {
		remark := "error marshall message"
		l.Log.Error(l.Fields{
			"error": err.Error(),
		}, message, remark)
	}

	
	_, err = RDB.Ping(ctx).Result()
	if err != nil {
		remark := fmt.Sprintf(`Could not connect to Redis: %[1]v`,err)
		l.Log.Error(l.Fields{
			"error": err.Error(),
		}, message, remark)
	}


	err = RDB.XAdd(ctx,&redis.XAddArgs{
		Stream: STREAM,
		Values: map[string]interface{}{"message": string(msgJson)},
	}).Err()

	if err != nil{
		remark := "error send redis stream"
		l.Log.Error(l.Fields{
			"error": err.Error(),
		}, message, remark)
	}


	return
}