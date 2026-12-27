package main

import (
	"context"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// Här ser vi till att vi håller kopplingen till vår MongoDB-lista ("resources"). 
//och är den nil kör vi i minnet istället (t.ex. vid tester).
type MongoStore struct {
	coll *mongo.Collection
}

// här ser vi till att vi kopplar upp mot MongoDB om adressen MONGO_URI finns. 
//Annars svarar den nil så appen kör i minnet.
func connectMongo() *MongoStore {
	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		return nil
	}
	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		log.Fatalf("kunde inte koppla till MongoDB: %v", err)
	}
	store := &MongoStore{coll: client.Database("bokningsportalen").Collection("resources")}
	store.seedIfEmpty()
	return store
}

// här i denna kodsnutt lägger vi in två startresurser första gången databasen är helt tom.
func (s *MongoStore) seedIfEmpty() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	count, err := s.coll.CountDocuments(ctx, bson.M{})
	if err != nil || count > 0 {
		return
	}
	_, _ = s.coll.InsertMany(ctx, []any{
		Resource{ID: "1", Name: "Mötesrum Norr", Type: "room", Description: "Plats för 6 pers, whiteboard", Active: true},
		Resource{ID: "2", Name: "3D-skrivare 1", Type: "equipment", Description: "Prusa MK4 i verkstaden", Active: true},
	})
}

// Här hämtar vi alla resurser ur MongoDB.
func (s *MongoStore) List(ctx context.Context) ([]Resource, error) {
	cur, err := s.coll.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	list := []Resource{}
	if err := cur.All(ctx, &list); err != nil {
		return nil, err
	}
	return list, nil
}

// Det vi gör här är att vi hämtar en resurs med rätt ID. Svarar false om den inte hittas.
func (s *MongoStore) Get(ctx context.Context, id string) (Resource, bool, error) {
	var res Resource
	err := s.coll.FindOne(ctx, bson.M{"_id": id}).Decode(&res)
	if err == mongo.ErrNoDocuments {
		return Resource{}, false, nil
	}
	return res, err == nil, err
}

// Här sparar vi en ny resurs i MongoDB med ett nytt unikt ID.
func (s *MongoStore) Create(ctx context.Context, res Resource) (Resource, error) {
	res.ID = bson.NewObjectID().Hex()
	res.Active = true
	_, err := s.coll.InsertOne(ctx, res)
	return res, err
}

// Denna kod-snutt ändrar en redan existerande/befintlig resurs i MongoDB. 
//den svarar false om ID:t inte fanns.
func (s *MongoStore) Update(ctx context.Context, id string, res Resource) (Resource, bool, error) {
	res.ID = id
	result, err := s.coll.ReplaceOne(ctx, bson.M{"_id": id}, res)
	if err != nil {
		return Resource{}, false, err
	}
	return res, result.MatchedCount > 0, nil
}

// Här tar vi bort en resurs ur MongoDB. Svarar false om ID:t inte fanns.
func (s *MongoStore) Delete(ctx context.Context, id string) (bool, error) {
	result, err := s.coll.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return false, err
	}
	return result.DeletedCount > 0, nil
}