//go:build integration

package main

import "testing"

func TestMongoDBHasAllFourRooms(test *testing.T) {
	database := connectMongo()

	if database == nil {
		test.Fatal("MONGO_URI saknas. Vi behöver MongoDB för det här testet.")
	}

	// Här kollar vi varje rum för sig. (så att vi ser vilket rum som saknas)
	checkRoom(test, database, "1", "Mötesrum Norr")
	checkRoom(test, database, "room-2", "Mötesrum Söder")
	checkRoom(test, database, "room-3", "Mötesrum Öster")
	checkRoom(test, database, "room-4", "Mötesrum Väster")
}

func checkRoom(test *testing.T, database *MongoStore, roomID string, expectedName string) {
	test.Helper()

	room, roomExists, databaseError := database.Get(test.Context(), roomID)

	if databaseError != nil {
		test.Fatal(databaseError)
	}

	if !roomExists {
		test.Errorf("%s saknas i MongoDB", expectedName)
		return
	}

	if room.Name != expectedName {
		test.Errorf("Förväntade %s men hittade %s", expectedName, room.Name)
	}

	if room.Type != "room" {
		test.Errorf("%s är inte registrerat som ett rum", expectedName)
	}

	if !room.Active {
		test.Errorf("%s är inte aktivt", expectedName)
	}
}
