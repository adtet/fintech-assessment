package api

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"assessment.com/core/app"
	"assessment.com/core/models"
	l "assessment.com/core/utils/logger"
	"github.com/go-redis/redis/v8"
)

func RedisConsumer(ctx context.Context, redisHost string, redisStream, redisGroup, redisConsumer string, redisPort int) {

	var reqRedis models.RedisConsumer

	groupName := redisGroup

	rdb := redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf("%s:%d", redisHost, redisPort),
	})

	groups, err := rdb.XInfoGroups(ctx, redisStream).Result()
	if err != nil && err != redis.Nil {
		l.Log.Error(l.Fields{
			"error": err.Error(),
		}, nil, "Error fetching group info")
		// return
	}

	groupExists := false
	for _, group := range groups {
		if group.Name == groupName {
			groupExists = true
			break
		}
	}

	if !groupExists {
		_, err = rdb.XGroupCreateMkStream(ctx, redisStream, groupName, "0").Result()
		if err != nil && err != redis.Nil {
			if err.Error() != "BUSYGROUP Consumer Group name already exists" {
				l.Log.Error(l.Fields{
					"error": err.Error(),
				}, nil, "Error creating consumer group")
				return
			}
			l.Log.Error(l.Fields{}, err.Error(), "Error Make group stream")
		}

	}

	l.Log.Info(l.Fields{}, "Ara-ara listening", "Redis")
	fmt.Println("Ara-ara listening")

	streams := []string{redisStream, ">"}

	for {
		select {
		case <-ctx.Done():
			fmt.Println("Shutting down Redis consumer...")
			return
		default:
			xs, err := rdb.XReadGroup(ctx, &redis.XReadGroupArgs{
				Group:    groupName,
				Consumer: redisConsumer,
				Streams:  streams,
				Count:    1,
				Block:    0,
			}).Result()

			if err != nil {
				if err == context.Canceled {
					return
				}
				// fmt.Printf("Error reading from stream: %v\n", err)

				l.Log.Error(l.Fields{
					"error": err.Error(),
				}, nil, "Error reading from stream")
				time.Sleep(1 * time.Second)
				continue
			}

			for _, stream := range xs {
				for _, message := range stream.Messages {
					fmt.Printf("Received message: %v\n", message.Values["message"])
					l.Log.Info(l.Fields{
						"value": message.Values["message"],
					}, message, "Info message")


					messageValue, ok := message.Values["message"].(string)

					if !ok {
						l.Log.Error(l.Fields{
							"error": "Error string convert",
						}, nil, "error parsing message redis to byte")
					}

					err := json.Unmarshal([]byte(messageValue), &reqRedis)

					if err != nil {
						l.Log.Error(l.Fields{
							"error": err.Error(),
						}, nil, "error parsing message redis struc")
					}

					err = app.TrxTabungTarik(reqRedis)

					if err != nil {
						l.Log.Error(l.Fields{
							"err": err.Error(),
						}, reqRedis, "error transaction")
					}

					l.Log.Info(l.Fields{
						"data": reqRedis,
					}, "OK", "info data")

					rdb.XAck(ctx,redisStream,redisGroup,message.ID)
				}
			}

		}
	}

}
