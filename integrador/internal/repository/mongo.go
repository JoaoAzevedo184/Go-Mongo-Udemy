package repository

import (
	"context"
	"time"

	"github.com/JoaoAzevedo184/notesapp/internal/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Mongo struct {
	client *mongo.Client
	notes  *mongo.Collection
	users  *mongo.Collection
}

func NewMongo(ctx context.Context, uri, dbName string) (*Mongo, error) {
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return nil, err
	}
	if err := client.Ping(ctx, nil); err != nil {
		return nil, err
	}
	db := client.Database(dbName)
	m := &Mongo{
		client: client,
		notes:  db.Collection("notes"),
		users:  db.Collection("users"),
	}
	return m, m.ensureIndexes(ctx)
}

func (m *Mongo) ensureIndexes(ctx context.Context) error {
	if _, err := m.users.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "email", Value: 1}},
		Options: options.Index().SetUnique(true),
	}); err != nil {
		return err
	}
	_, err := m.notes.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "user_id", Value: 1}, {Key: "labels", Value: 1}},
	})
	return err
}

func (m *Mongo) CreateNote(ctx context.Context, n *models.Note) error {
	now := time.Now()
	n.CreatedAt, n.UpdatedAt = now, now
	res, err := m.notes.InsertOne(ctx, n)
	if err != nil {
		return err
	}
	if oid, ok := res.InsertedID.(primitive.ObjectID); ok {
		n.ID = oid
	}
	return nil
}

func (m *Mongo) ListNotes(ctx context.Context, userID primitive.ObjectID) ([]models.Note, error) {
	cur, err := m.notes.Find(ctx, bson.M{"user_id": userID, "archived": false})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var out []models.Note
	if err := cur.All(ctx, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// LabelStats usa o Aggregation framework (conceito do curso 03) para contar notas por label.
func (m *Mongo) LabelStats(ctx context.Context, userID primitive.ObjectID) ([]bson.M, error) {
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"user_id": userID}}},
		{{Key: "$unwind", Value: "$labels"}},
		{{Key: "$group", Value: bson.M{"_id": "$labels", "total": bson.M{"$sum": 1}}}},
		{{Key: "$sort", Value: bson.M{"total": -1, "_id": 1}}},
		{{Key: "$project", Value: bson.M{"_id": 0, "label": "$_id", "total": 1}}},
	}
	cur, err := m.notes.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var out []bson.M
	if err := cur.All(ctx, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (m *Mongo) Close(ctx context.Context) error {
	return m.client.Disconnect(ctx)
}
