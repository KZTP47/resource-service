package main//vi kopplar ihop detta med filen main.go
//vi skapar detta för att den ska höra ihop med main.go (exempelvis: om main.go är vår kassa i en pizzeria, där vi tar emot förfrågningar, så är resource.go vår receptkort/meny som visar hur saker ska se ut (dvs vilka resurser ett fält har))

type Resource struct {
	ID          string `json:"id" bson:"_id"`          // Unikt ID
	Name        string `json:"name" bson:"name"`        // Namn, t.ex. "Mötesrum Norr"
	Type        string `json:"type" bson:"type"`        // vad det är för typ, exempelvis; "room" eller "equipment"
	Description string `json:"description" bson:"description"` // Kort beskrivning
	Active      bool   `json:"active" bson:"active"`      // true = går att boka
}