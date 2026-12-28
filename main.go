package main //vi säger till Go att detta är ett program som vi kan köra (dvs inte bara ett bibliotek)

import (
	"encoding/json"
	"fmt" //(Paketet fmt används för att formatera text. här använder jag den för att göra om en siffra till text-ID.)
	"log"
	"net/http"
)

// Här samlar vi våra startresurser så att vi kan använda
// samma lista både i minnet och i MongoDB.
func initialResources() []Resource {
	return []Resource{
		{ID: "1", Name: "Mötesrum Norr", Type: "room", Description: "Plats för 6 pers, whiteboard", Active: true},
		{ID: "2", Name: "3D-skrivare 1", Type: "equipment", Description: "Prusa MK4 i verkstaden", Active: true},
		{ID: "room-2", Name: "Mötesrum Söder", Type: "room", Description: "Överst till höger på kartan", Active: true},
		{ID: "room-3", Name: "Mötesrum Öster", Type: "room", Description: "Vid korridorens högra ände", Active: true},
		{ID: "room-4", Name: "Mötesrum Väster", Type: "room", Description: "Nederst till höger på kartan", Active: true},
	}
}

//ersätter: func newRouter() *http.ServeMux {
func newRouter(verify TokenVerifier) *http.ServeMux {
	store := connectMongo()

	// Vi hämtar våra startresurser från hjälpfunktionen.
	resources := initialResources()

	mux := http.NewServeMux() //vi skapar en router här. vi styr inkommande adresser, likt en växeltelefonist, till rätt adresser

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) { //vi regsitrerar en regel i routern; dvs om någon gör en GET till /health, kör koden som vi har här inne
		w.Header().Set("Content-Type", "application/json") //vi berättar för webbläsaren att svaret är JSON (inte en vanlig HTML-sida).
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	//Vi säger till vår växel mux (med HandleFunc) att varje gång någon besöker /resources (med GET) ska den köra koden här inne,
	//som sätter en "JSON"-etikett på svaret w och skickar tillbaka vår lista resources i JSON-format
	mux.HandleFunc("GET /resources", func(w http.ResponseWriter, r *http.Request) {
		if !checkAccess(w, r, verify, "") {
			return
		}
		if store != nil {
			list, err := store.List(r.Context())
			if err != nil {
				http.Error(w, "databasfel", http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(list)
			return
		}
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
		if !checkAccess(w, r, verify, "admin") {
			return
		}
		var newRes Resource
		if err := json.NewDecoder(r.Body).Decode(&newRes); err != nil {
			http.Error(w, "ogiltig JSON", http.StatusBadRequest)
			return
		}
		if newRes.Name == "" {
			http.Error(w, "name krävs", http.StatusBadRequest)
			return
		}
		if store != nil {
			saved, err := store.Create(r.Context(), newRes)
			if err != nil {
				http.Error(w, "databasfel", http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(saved)
			return
		}

		newRes.ID = fmt.Sprintf("%d", len(resources)+1)
		newRes.Active = true
		resources = append(resources, newRes)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(newRes)
	})

	/*

		Vi säger till vår växel mux (med HandleFunc) att

		1)När någon besöker /resources/{id} plockar vi ut ID:t ur adressen och letar igenom listan resources.

		2) Hittar vi rätt sak skickar vi tillbaka bara den som JSON och slutar leta (return).

	    3)Hittar vi den inte alls svarar vi 404 (resurs hittades inte).

	*/
	mux.HandleFunc("GET /resources/{id}", func(w http.ResponseWriter, r *http.Request) {
		if !checkAccess(w, r, verify, "") {
			return
		}
		id := r.PathValue("id")
		if store != nil {
			res, found, err := store.Get(r.Context(), id)
			if err != nil {
				http.Error(w, "databasfel", http.StatusInternalServerError)
				return
			}
			if !found {
				http.Error(w, "resurs hittades inte", http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(res)
			return
		}
		for _, res := range resources {
			if res.ID == id {
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(res)
				return
			}
		}
		http.Error(w, "resurs hittades inte", http.StatusNotFound)
	})

	/*
		När någon skickar en ändring (PUT) till /resources/{id} plockar vi ut ID:t och packar upp den nya JSON-datan i updated (=3e delen/kod-snutten).

		a)Är JSON:en trasig eller name tomt svarar vi 400 och avbryter.

		b)Annars letar vi upp rätt sak i listan resources, byter ut den gamla mot den nya och skickar tillbaka resultatet (eller 404 om ID:t inte finns).

	*/
	mux.HandleFunc("PUT /resources/{id}", func(w http.ResponseWriter, r *http.Request) {
		if !checkAccess(w, r, verify, "admin") {
			return
		}
		id := r.PathValue("id")
		var updated Resource
		//det som sker när man har en error
		if err := json.NewDecoder(r.Body).Decode(&updated); err != nil {
			http.Error(w, "ogiltig JSON", http.StatusBadRequest)
			return
		}
		//det som sker när man lämnar name tomt, då svarar den 400 o avrbyter
		if updated.Name == "" {
			http.Error(w, "name krävs", http.StatusBadRequest)
			return
		}
		if store != nil {
			saved, found, err := store.Update(r.Context(), id, updated)
			if err != nil {
				http.Error(w, "databasfel", http.StatusInternalServerError)
				return
			}
			if !found {
				http.Error(w, "resurs hittades inte", http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(saved)
			return
		}

		for i, res := range resources {
			//det som sker när allt allt är korrekt: då uppdateras resursen så som den ska. Den hittar rätt resurs i listan, byter ut den gamla på plats i, skickar tillbaka den nya och avbryter
			if res.ID == id {
				updated.ID = id
				resources[i] = updated
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(updated)
				return
			}
		}
		http.Error(w, "resurs hittades inte", http.StatusNotFound)
	})

	/*
		om det vi trycker in, finns under resources inom range i, då raderas den från listan

		annars, så får vi att "resurs hittades inte"


		notera:
		resources = append(resources[:i], resources[i+1:]...) ===> den betyder bara "klistra ihop allt före plats i med allt efter plats i", så försvinner sak i.
			Sen svarar den 204 ("borttagen, inget mer att skicka tillbaka").

	*/
	mux.HandleFunc("DELETE /resources/{id}", func(w http.ResponseWriter, r *http.Request) {
		if !checkAccess(w, r, verify, "admin") {
			return
		}
		id := r.PathValue("id")
		if store != nil {
			deleted, err := store.Delete(r.Context(), id)
			if err != nil {
				http.Error(w, "databasfel", http.StatusInternalServerError)
				return
			}
			if !deleted {
				http.Error(w, "resurs hittades inte", http.StatusNotFound)
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		for i, res := range resources {
			if res.ID == id {
				resources = append(resources[:i], resources[i+1:]...)
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		http.Error(w, "resurs hittades inte", http.StatusNotFound)
	})

	return mux
}

func main() {
	mux := newRouter(newAuth0Verifier())
	//mux := newRouter(devTokenVerifier)
	//ersätter := newRouter()

	//printar i loggen

	log.Println("resource-service lyssnar på :8081")       //skriver i terminalen att servern är igång
	log.Fatal(http.ListenAndServe(":8081", withCORS(mux))) //startar server på port 8081, med min router mux (och om något krashar så loggar log.Fatal feket o stoppar programmet)
}
