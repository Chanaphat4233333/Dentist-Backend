package mongodb

import (
	"Destist-Backend/schemas"
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Migratable interface {
	CollectionName() string
	Indexes() []mongo.IndexModel
}

func (c *Client) Connect() error {
	var dsn string
	if c.cfg.Connection != nil && *c.cfg.Connection != "" {
		dsn = *c.cfg.Connection
	} else {
		dsn = fmt.Sprintf("mongodb://%s:%s@%s:%s/%s?authSource=admin", c.cfg.Username, c.cfg.Password, c.cfg.Host, c.cfg.Port, c.cfg.DbName)
	}
	client, err := mongo.Connect(
		context.TODO(),
		options.Client().ApplyURI(dsn),
		options.Client().SetConnectTimeout(time.Second*5),
		options.Client().SetTimeout(time.Second*60),
	)
	if err != nil {
		return err
	}
	c.db = client
	return c.Ping()
}

func (c *Client) Ping() error {
	return c.db.Ping(context.TODO(), nil)
}

func (c *Client) Ctx() *mongo.Client {
	return c.db
}

func (c *Client) Close() error {
	if c.db != nil {
		return c.db.Disconnect(context.TODO())
	}
	return nil
}

func (c *Client) MigrateSchemas(schemas []Migratable) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	db := c.db.Database(c.cfg.DbName)

	for _, s := range schemas {
		coll := db.Collection(s.CollectionName())

		if indexes := s.Indexes(); len(indexes) > 0 {
			_, err := coll.Indexes().CreateMany(ctx, indexes)
			if err != nil {
				return fmt.Errorf("failed to create indexes for %s: %w", s.CollectionName(), err)
			}
		}
	}

	return nil
}

func (c *Client) PushLogThirdParty(ctx context.Context, data schemas.TransactionThirdPartyApi) error {
	_, err := c.db.Database(c.cfg.DbName).Collection("transaction_third_party_api").InsertOne(ctx, data)
	if err != nil {
		return err
	}
	return nil
}
