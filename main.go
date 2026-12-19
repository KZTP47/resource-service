package main //vi säger till ruby att detta är ett program som vi kan köra (dvs inte bara ett bibliotek)

import (
	"encoding/json"
	"log"
	"net/http"
)

func main() {
	//Vi skapar en ny variabel som heter resources (med :=) och fyller den med en lista ([]Resource) av två påhittade Resource-objekt inom {...}, 
	//så att vi har tillfällig testdata i minnet innan vi kopplar in MongoDB.
	resources := []Resource{
		{ID: "1", Name: "Mötesrum Norr", Type: "room", Description: "Plats för 6 pers, whiteboard", Active: true},
		{ID: "2", Name: "3D-skrivare 1", Type: "equipment", Description: "Prusa MK4 i verkstaden", Active: true},
	}
	mux := http.NewServeMux() //vi skapar en router här. vi styr inkommande adresser, likt en växeltelefonist, till rätt adresser

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) { //vi regsitrerar en regel i routern; dvs om någon gör en GET till /health, kör koden som vi har här inne
		w.Header().Set("Content-Type", "application/json") //vi berättar för webbläsaren att svaret är JSON (inte en vanlig HTML-sida).
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})
	
	
	//Vi säger till vår växel mux (med HandleFunc) att varje gång någon besöker /resources (med GET) ska den köra koden här inne, 
	//som sätter en "JSON"-etikett på svaret w och skickar tillbaka vår lista resources i JSON-format
	mux.HandleFunc("GET /resources", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resources)
	})

	log.Println("resource-service lyssnar på :8081") //skriver i terminalen att servern är igång
	log.Fatal(http.ListenAndServe(":8081", mux))     //startar server på port 8081, med min router mux (och om något krashar så loggar log.Fatal feket o stoppar programmet)
}
