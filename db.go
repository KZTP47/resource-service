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
// och är den nil kör vi i minnet istället (t.ex. vid tester).
type MongoStore struct {
	coll *mongo.Collection
}

// här ser vi till att vi kopplar upp mot MongoDB om adressen MONGO_URI finns.
// Annars svarar den nil så appen kör i minnet.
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
	err = store.addOfficeRooms()

	if err != nil {
		log.Fatal("Kunde inte förbereda resurserna i MongoDB.")
	}
	return store
}

// Lägg till kontorets rum en gång per databas.
func (store *MongoStore) addOfficeRooms() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Kontrollera om vi redan har lagt till rummen.
	migrations := store.coll.Database().Collection("migrations")
	migration := bson.M{"_id": "office-rooms-v1"}

	completed, err := migrations.CountDocuments(ctx, migration)

	if err != nil {
		return err
	}

	migrationIsAlreadyComplete := completed > 0

	if migrationIsAlreadyComplete {
		return nil
	}

	// Kontrollera om det redan finns resurser i databasen.
	resourceCount, err := store.coll.CountDocuments(ctx, bson.M{})

	if err != nil {
		return err
	}

	// Kom ihåg om det fanns resurser före första försöket.
	startFilter := bson.M{"_id": "office-rooms-v1-start"}

	startValues := bson.M{
		"hadResources": resourceCount > 0,
	}

	// Spara bara informationen första gången.
	saveOnce := bson.M{
		"$setOnInsert": startValues,
	}

	settings := options.FindOneAndUpdate()
	settings.SetUpsert(true)
	settings.SetReturnDocument(options.After)

	// Hämta den sparade informationen från MongoDB.
	result := migrations.FindOneAndUpdate(
		ctx,
		startFilter,
		saveOnce,
		settings,
	)

	// Här förvarar vi informationen som MongoDB skickar tillbaka.
	var savedStart struct {
		HadResources bool `bson:"hadResources"`
	}

	databaseError := result.Decode(&savedStart)

	if databaseError != nil {
		return databaseError
	}

	insertIfMissing := options.UpdateOne().SetUpsert(true)

	// Vi går igenom vår gemensamma lista från main.go.
	for _, resource := range initialResources() {

		// I en befintlig samling lämnar vi det gamla rummet
		// och skrivaren i fred.
		isOriginalResource := resource.ID == "1" || resource.ID == "2"

		// Vi använder informationen från första försöket.
		if savedStart.HadResources && isOriginalResource {
			continue
		}

		// Vi söker efter resursens unika ID.
		filter := bson.M{"_id": resource.ID}

		// Vi lägger bara till resursen om den saknas.
		update := bson.M{"$setOnInsert": resource}

		_, err = store.coll.UpdateOne(ctx, filter, update, insertIfMissing)

		if err != nil {
			return err
		}
	}

	return markMigrationAsComplete(ctx, migrations, migration)
}

func markMigrationAsComplete(
	databaseContext context.Context,
	migrations *mongo.Collection,
	migration bson.M,
) error {

	completionTime := time.Now()

	completionDetails := bson.M{}
	completionDetails["completedAt"] = completionTime

	saveOnlyIfNew := bson.M{}
	saveOnlyIfNew["$setOnInsert"] = completionDetails

	createIfMissing := options.UpdateOne()
	createIfMissing.SetUpsert(true)

	_, saveError := migrations.UpdateOne(
		databaseContext,
		migration,
		saveOnlyIfNew,
		createIfMissing,
	)

	return saveError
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
// den svarar false om ID:t inte fanns.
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
