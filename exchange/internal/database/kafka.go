package database

import commonkafka "mscoin-common/mq/kafka"

type KafkaConfig = commonkafka.Config
type KafkaData = commonkafka.Data
type KafkaClient = commonkafka.Client

func NewKafkaClient(c KafkaConfig) *KafkaClient {
	return commonkafka.New(c)
}
