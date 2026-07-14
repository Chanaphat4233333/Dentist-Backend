package schemas

import (
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type TransactionThirdPartyApi struct {
	ID           primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	AccountID    string             `bson:"account_id" json:"account_id"`
	Method       string             `bson:"method" json:"method"`
	Url          string             `bson:"url" json:"url"`
	Path         string             `bson:"path" json:"path"`
	Header       string             `bson:"header" json:"header"`
	Response     string             `bson:"response" json:"response"`
	Request      string             `bson:"request" json:"request"`
	StatusHttp   string             `bson:"status_http" json:"status_http"`
	Status       string             `bson:"status" json:"status"` //
	ClientID     string             `bson:"client_id" json:"client_id"`
	ClientSecret string             `bson:"client_secret" json:"client_secret"`
	ServiceID    string             `bson:"service_id" json:"service_id"`
	CreatedAt    time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt    time.Time          `bson:"updated_at" json:"updated_at"`
}

func (TransactionThirdPartyApi) CollectionName() string {
	return "transaction_third_party_api"
}

func (TransactionThirdPartyApi) Indexes() []mongo.IndexModel {
	return []mongo.IndexModel{
		{
			Keys: bson.D{{Key: "account_id", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "created_at", Value: -1}},
		},
	}
}
