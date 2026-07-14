package schemas

import (
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type TransactionFrontWebApi struct {
	ID primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	// Module     string             `bson:"module" json:"module"` //
	AccountID  string    `bson:"accountID" json:"accountID"`
	Method     string    `bson:"method" json:"method"`
	Url        string    `bson:"url" json:"url"`
	Path       string    `bson:"path" json:"path"`
	Header     string    `bson:"header" json:"header"`
	Response   string    `bson:"response" json:"response"`
	Request    string    `bson:"request" json:"request"`
	StatusHttp string    `bson:"status_http" json:"status_http"`
	ServiceID  string    `bson:"service_id" json:"service_id"`
	CreatedAt  time.Time `bson:"created_at" json:"created_at"`
	UpdatedAt  time.Time `bson:"updated_at" json:"updated_at"`
}

func (TransactionFrontWebApi) CollectionName() string {
	return "transaction_front_web_api"
}

func (TransactionFrontWebApi) Indexes() []mongo.IndexModel {
	return []mongo.IndexModel{
		{
			Keys: bson.D{{Key: "account_id", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "created_at", Value: -1}},
		},
	}
}
