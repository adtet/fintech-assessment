package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"assessment.com/gateway/api"
	"assessment.com/gateway/datastores"
	"assessment.com/gateway/entities"
	"assessment.com/gateway/utils"
	l "assessment.com/gateway/utils/logger"
	"github.com/spf13/viper"
)

var (
	DATABASE_HOST        string
	DATABASE_PORT        int
	DATABASE_USER        string
	DATABASE_PASSWORD    string
	DATABASE_NAME        string
	DATABASE_MIGRATE     bool
	DATABASE_MIGRATE_NEW bool
	API_HOST             string
	API_PORT             int
	API_ADDRESS          string
	KEY_PIN              string
	REDIS_HOST           string
	REDIS_PORT           int
	REDIS_STREAM         string
)

func main(){
	l.NewLogger("gateway")
	file, err := os.OpenFile("gateway.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err == nil {
		l.Log.SetFileOutput(file)
	} else {
		l.Log.Panic(l.Fields{
			"filename": "gateway.log",
			"error":    err.Error(),
		}, nil, "Failed to open file for log")
	}
	defer file.Close()

	viper.SetConfigName("conf")
	viper.SetConfigType("env")
	viper.AddConfigPath(".")
	viper.AutomaticEnv()
	err = viper.ReadInConfig()
	if err != nil {
		panic(err)
	}

	DATABASE_HOST = viper.GetString("DB_HOST")
	DATABASE_PORT = viper.GetInt("DB_PORT")
	DATABASE_USER = viper.GetString("DB_USER")
	DATABASE_PASSWORD = viper.GetString("DB_PASSWORD")
	DATABASE_NAME = viper.GetString("DB_NAME")
	DATABASE_MIGRATE = viper.GetBool("DB_MIGRATE")
	DATABASE_MIGRATE_NEW = viper.GetBool("DATABASE_MIGRATE_NEW")
	datastores.InitDB(DATABASE_HOST, DATABASE_USER, DATABASE_PASSWORD, DATABASE_NAME, DATABASE_PORT)

	if DATABASE_MIGRATE {
		err = datastores.Migration(DATABASE_MIGRATE_NEW, &entities.User{}, &entities.Account{}, &entities.Transaction{})
		if err != nil {
			panic(err)
		}
	}
	KEY_PIN = viper.GetString("KEY_PIN")

	if len(KEY_PIN) != 32 {
		panic("error key encryption")
	}
	utils.InitKey(KEY_PIN)

	REDIS_HOST = viper.GetString("REDIS_HOST")
	REDIS_PORT = viper.GetInt("REDIS_PORT")
	REDIS_STREAM = viper.GetString("REDIS_STREAM")
	datastores.InitRedis(REDIS_HOST,REDIS_STREAM,REDIS_PORT)

	API_HOST = viper.GetString("API_HOST")
	API_PORT = viper.GetInt("API_PORT")
	API_ADDRESS = fmt.Sprintf("%s:%d", API_HOST, API_PORT)

	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup

	wg.Add(1)

	restAPI := api.Start(API_ADDRESS)

	go func() {
		defer wg.Done()
		<-ctx.Done()
		if err := restAPI.Shutdown(); err != nil {
			l.Log.Error(l.Fields{
				"error": err.Error(),
			}, nil, "Error shutting down Fiber")
		}
	}()

	// Setting up signal handling to gracefully shut down the consumer
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

	<-sigs
	cancel()
	wg.Wait()


}


