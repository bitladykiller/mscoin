package kafka

import (
	"context"
	"errors"
	"github.com/segmentio/kafka-go"
	"github.com/zeromicro/go-zero/core/logx"
	"log"
	"sync"
	"time"
)

type Config struct {
	Addr          string `json:"addr,optional"`
	WriteCap      int    `json:"writeCap,optional"`
	ReadCap       int    `json:"readCap,optional"`
	ConsumerGroup string `json:"ConsumerGroup,optional"`
}

type Data struct {
	Topic string
	Key   []byte
	Data  []byte
}

type Client struct {
	writer    *kafka.Writer
	reader    *kafka.Reader
	readChan  chan Data
	writeChan chan Data
	config    Config
	closed    bool
	mutex     sync.Mutex
}

func New(config Config) *Client {
	return &Client{config: config}
}

func (c *Client) StartWrite() {
	c.writer = &kafka.Writer{
		Addr:                   kafka.TCP(c.config.Addr),
		Balancer:               &kafka.LeastBytes{},
		AllowAutoTopicCreation: true,
	}
	c.writeChan = make(chan Data, c.config.WriteCap)
	go c.sendKafka()
}

func (c *Client) Send(data Data) {
	defer func() {
		if recover() != nil {
			c.closed = true
		}
	}()
	c.writeChan <- data
	c.closed = false
}

func (c *Client) SendSync(data Data) error {
	writer := &kafka.Writer{
		Addr:                   kafka.TCP(c.config.Addr),
		Balancer:               &kafka.LeastBytes{},
		AllowAutoTopicCreation: true,
	}
	defer writer.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return writer.WriteMessages(ctx, kafka.Message{
		Topic: data.Topic,
		Key:   data.Key,
		Value: data.Data,
	})
}

func (c *Client) StartRead(topic string) *Client {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  []string{c.config.Addr},
		Topic:    topic,
		GroupID:  c.config.ConsumerGroup,
		MinBytes: 10e3,
		MaxBytes: 10e6,
	})
	client := New(c.config)
	client.reader = reader
	client.readChan = make(chan Data, c.config.ReadCap)
	go client.readMessages()
	c.reader = reader
	c.readChan = client.readChan
	return client
}

func (c *Client) StartReadNew(topic string) *Client {
	return c.StartRead(topic)
}

func (c *Client) Read() Data {
	return <-c.readChan
}

func (c *Client) Rput(data Data) {
	c.readChan <- data
}

func (c *Client) RPut(data Data) {
	c.Rput(data)
}

func (c *Client) Close() {
	if c.writer != nil {
		_ = c.writer.Close()
		c.mutex.Lock()
		if !c.closed && c.writeChan != nil {
			close(c.writeChan)
			c.closed = true
		}
		c.mutex.Unlock()
	}
	if c.reader != nil {
		_ = c.reader.Close()
	}
}

func (c *Client) sendKafka() {
	for data := range c.writeChan {
		message := kafka.Message{
			Topic: data.Topic,
			Key:   data.Key,
			Value: data.Data,
		}
		const retries = 3
		success := false
		for i := 0; i < retries; i++ {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			err := c.writer.WriteMessages(ctx, message)
			cancel()
			if err == nil {
				success = true
				break
			}
			if errors.Is(err, kafka.LeaderNotAvailable) || errors.Is(err, context.DeadlineExceeded) {
				time.Sleep(250 * time.Millisecond)
				continue
			}
			log.Printf("kafka send writemessage err %s \n", err.Error())
		}
		if !success {
			c.Send(data)
		}
	}
}

func (c *Client) readMessages() {
	for {
		message, err := c.reader.ReadMessage(context.Background())
		if err != nil {
			logx.Error(err)
			continue
		}
		c.readChan <- Data{
			Topic: message.Topic,
			Key:   message.Key,
			Data:  message.Value,
		}
	}
}
