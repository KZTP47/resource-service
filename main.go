package main //vi säger till ruby att detta är ett program som vi kan köra (dvs inte bara ett bibliotek)

import (
	"encoding/json"
	"fmt"//(Paketet fmt används för att formatera text. här använder jag den för att göra om en siffra till text-ID.)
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
	
	
	
	/*
		Vi säger till vår växel mux (med HandleFunc) att varje gång någon skickar in ny datta till /resources (med POST)
		ska den packa upp JSON-texten i en ny lådda newRes.
		och också säga ifrån med 400 om JSON:en är trasig eller name saknas.
		Sedan ge den ett nytt ID, sätta Active till true och lägga till den sist i listan resources,
		och till sist sätta en JSON-etikett på svaret w och skicka tillbaka den nya resursen i JSON-format med statuskoden 201 (skapad).
	*/
	mux.HandleFunc("POST /resources", func(w http.ResponseWriter, r *http.Request) {
		var newRes Resource
		if err := json.NewDecoder(r.Body).Decode(&newRes); err != nil {
			http.Error(w, "ogiltig JSON", http.StatusBadRequest)
			return
		}
		if newRes.Name == "" {
			http.Error(w, "name krävs", http.StatusBadRequest)
			return
		}

		newRes.ID = fmt.Sprintf("%d", len(resources)+1)
		newRes.Active = true
		resources = append(resources, newRes)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(newRes)
	})
	
	
	//printar i loggen

	log.Println("resource-service lyssnar på :8081") //skriver i terminalen att servern är igång
	log.Fatal(http.ListenAndServe(":8081", mux))     //startar server på port 8081, med min router mux (och om något krashar så loggar log.Fatal feket o stoppar programmet)
}
