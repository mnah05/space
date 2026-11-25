// Package models holds the data types shared by producers and consumers so
// both sides always agree on the wire format.
package models

// CommentTopic is the Kafka topic that comments are published to.
const CommentTopic = "comments"

// Comment is the message payload exchanged through Kafka. Field tags are part
// of the contract with other services: change them only in lockstep with every
// producer and consumer.
type Comment struct {
	Text string `json:"text"`
}
