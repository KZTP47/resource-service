package main//vi kopplar ihop detta med filen main.go
//vi skapar detta för att den ska höra ihop med main.go (exempelvis: om main.go är vår kassa i en pizzeria, där vi tar emot förfrågningar, så är resource.go vår receptkort/meny som visar hur saker ska se ut (dvs vilka resurser ett fält har))

type Resource struct {//vi skapar en ny datatyp
	ID          string `json:"id"`          // Unikt ID
	Name        string `json:"name"`        // Namn, t.ex. "Mötesrum Norr"
	Type        string `json:"type"`        // vad det är för typ, exempelvis; "room" eller "equipment"
	Description string `json:"description"` // Kort beskrivning
	Active      bool   `json:"active"`      // true = går att boka
}