package rabbit

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type BidPlacedEvent struct {
	BidID     string    `json:"bid_id"`
	AuctionID string    `json:"auction_id"`
	AccountID string    `json:"account_id"`
	Amount    int64     `json:"amount"`
	CreateAt  time.Time `json:"create_at"`
}

type BidPublisher struct {
	conn      *amqp.Connection //rabbit connect tcp in broker
	ch        *amqp.Channel    //rabbit chan for pub event
	queueName string
}

func NewBidPublisher(amqpURL, queueName string) (*BidPublisher, error) {
	conn, err := amqp.Dial(amqpURL)
	if err != nil {
		return nil, fmt.Errorf("connect rabbitMQ: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("channel for rabbitMQ: %w", err)
	}

	_, err = ch.QueueDeclare(queueName, true, false, false, false, nil)
	if err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, fmt.Errorf("declare queue: %w", err)
	}
	return &BidPublisher{conn: conn, ch: ch, queueName: queueName}, nil
}

func (p *BidPublisher) Close() error {
	err := p.ch.Close()
	if err != nil {
		return fmt.Errorf("close broker chann: %w", err)
	}
	err = p.conn.Close()
	if err != nil {
		return fmt.Errorf("close broker connect: %w", err)
	}
	return nil
}

func (p *BidPublisher) PublishBidPlaced(ctx context.Context, event BidPlacedEvent) error {
	ev, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshaling event for rabbitMQ: %w", err)
	}

	err = p.ch.PublishWithContext(ctx, "", p.queueName, false, false, amqp.Publishing{
		DeliveryMode: amqp.Persistent,
		ContentType:  "application/json",
		Body:         ev,
	},
	)
	if err != nil {
		return fmt.Errorf("publish bid placed event: %w", err)
	}

	return nil

}
