package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/RaksololoWAIFU/Chirpy/internal/auth"
	"github.com/RaksololoWAIFU/Chirpy/internal/database"
	"github.com/google/uuid"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"io"
	"log"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync/atomic"
	"time"
	"unicode/utf8"
)

type apiConfig struct {
	fileserverHits  atomic.Int32
	db              *database.Queries
	platform_holder string
	secret          string
	api_key         string
}

type User struct {
	ID          uuid.UUID `json:"id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Email       string    `json:"email"`
	IsChirpyRed bool      `json:"is_chirpy_red"`
}

type LoginTokenUser struct {
	ID           uuid.UUID `json:"id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Email        string    `json:"email"`
	Token        string    `json:"token"`
	RefreshToken string    `json:"refresh_token"`
	IsChirpyRed  bool      `json:"is_chirpy_red"`
}

type Chirp struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserID    uuid.UUID `json:"user_id"`
}

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		cfg.fileserverHits.Add(1)
		next.ServeHTTP(w, r)

	})
}

func (cfg *apiConfig) getHits(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	message := fmt.Sprintf("Hits: %d", cfg.fileserverHits.Load())
	data := []byte(message)
	w.Write(data)

}

func (cfg *apiConfig) reset(w http.ResponseWriter, r *http.Request) {

	if cfg.platform_holder != "dev" {
		respondWithError(w, 403, "Forbidden")
		return
	}
	err := cfg.db.DeleteUsersWatchOut(r.Context())
	if err != nil {
		respondWithError(w, 500, "Couldnt delete all users in database")
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	cfg.fileserverHits.Store(0)
	w.WriteHeader(http.StatusOK)
	message := "OK"
	data := []byte(message)
	w.Write(data)

}

func main() {
	godotenv.Load()
	dbURL := os.Getenv("DB_URL")
	secret := os.Getenv("SECRET")
	if secret == "" {
		log.Fatal("JWT signing secret”")
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Couldnt open database sorry! %v", err)
	}
	const port = "8080"

	cfg := &apiConfig{}
	dbQueries := database.New(db)
	cfg.db = dbQueries
	cfg.secret = secret
	platformPermission := os.Getenv("PLATFORM")
	cfg.platform_holder = platformPermission
	api_key := os.Getenv("POLKA_KEY")
	cfg.api_key = api_key

	mux := http.NewServeMux()
	srv := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}
	message := "OK"

	mux.Handle("/app/", cfg.middlewareMetricsInc(http.StripPrefix("/app", http.FileServer(http.Dir(".")))))
	mux.HandleFunc("GET /api/healthz", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		data := []byte(message)
		w.Write(data)
	})
	mux.HandleFunc("GET /admin/metrics", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		message_admin := fmt.Sprintf(`<html>
  <body>
    <h1>Welcome, Chirpy Admin</h1>
    <p>Chirpy has been visited %d times!</p>
  </body>
</html>`, cfg.fileserverHits.Load())

		w.Write([]byte(message_admin))
	})
	mux.HandleFunc("POST /admin/reset", cfg.reset)
	mux.HandleFunc("POST /api/users", func(w http.ResponseWriter, req *http.Request) {
		defer req.Body.Close()
		type requestBody struct {
			Password string `json:"password"`
			Email    string `json:"email"`
		}

		dat, err := io.ReadAll(req.Body)
		if err != nil {
			respondWithError(w, 500, "Something went wrong")
			return
		}
		onomatopeja := requestBody{}
		err = json.Unmarshal(dat, &onomatopeja)
		if err != nil {
			respondWithError(w, 400, "Bad Request")
			return
		}
		hashed_password, err := auth.HashPassword(onomatopeja.Password)
		if err != nil {
			respondWithError(w, 500, "couldnt hash password")
			return
		}
		user_data, err := dbQueries.CreateUser(req.Context(), database.CreateUserParams{Email: onomatopeja.Email, HashedPassword: hashed_password})
		if err != nil {
			log.Printf("delete users error: %v", err)
			respondWithError(w, 500, "Couldnt create a user")
			return
		}

		user_struct := &User{
			ID:          user_data.ID,
			CreatedAt:   user_data.CreatedAt,
			UpdatedAt:   user_data.UpdatedAt,
			Email:       user_data.Email,
			IsChirpyRed: user_data.IsChirpyRed,
		}
		respondWithJSON(w, 201, user_struct)

	})

	mux.HandleFunc("POST /api/chirps", func(w http.ResponseWriter, req *http.Request) {
		defer req.Body.Close()
		type requestBody struct {
			Body string `json:"body"`
		}
		valid, err := auth.GetBearerToken(req.Header)
		if err != nil {
			respondWithError(w, 401, "couldnt get a token")
			return
		}
		user_auth_id, err := auth.ValidateJWT(valid, cfg.secret)
		if err != nil {
			respondWithError(w, 401, "couldnt validate a token")
			return
		}

		dat, err := io.ReadAll(req.Body)
		if err != nil {
			respondWithError(w, 500, "Something went wrong")
			return
		}
		params := requestBody{}
		err = json.Unmarshal(dat, &params)
		if err != nil {
			respondWithError(w, 400, "Bad Request")
			return
		}
		if utf8.RuneCountInString(params.Body) > 140 {
			respondWithError(w, 400, "Chirp is too long")
			return
		}
		split := strings.Split(params.Body, " ")

		for index, word := range split {
			lowerword := strings.ToLower(word)
			if lowerword == "kerfuffle" || lowerword == "sharbert" || lowerword == "fornax" {
				split[index] = "****"

			}
		}
		cleanedBody := strings.Join(split, " ")
		chirp := database.CreateChirpParams{
			Body:   cleanedBody,
			UserID: user_auth_id,
		}
		chirp_data, err := dbQueries.CreateChirp(req.Context(), chirp)
		if err != nil {
			respondWithError(w, 500, "Couldnt create chirp")
			return
		}
		chirp_struct := &Chirp{
			ID:        chirp_data.ID,
			CreatedAt: chirp_data.CreatedAt,
			UpdatedAt: chirp_data.UpdatedAt,
			Body:      chirp_data.Body,
			UserID:    chirp_data.UserID,
		}
		respondWithJSON(w, 201, chirp_struct)

	})

	mux.HandleFunc("GET /api/chirps", func(w http.ResponseWriter, req *http.Request) {
		defer req.Body.Close()
		s := req.URL.Query().Get("author_id")
		order := req.URL.Query().Get("sort")

		if s != "" {
			parsedID, err := uuid.Parse(s)
			if err != nil {
				respondWithError(w, 400, "Invalid chirp ID")
				return
			}
			chirp_data_author, err := dbQueries.GetChirpsByAuthor(req.Context(), parsedID)
			if err != nil {
				respondWithError(w, 500, "Couldnt retrieve chirps by author")
				return
			}
			final_slice := []Chirp{}
			for _, singleChirp := range chirp_data_author {
				chirp_struct := Chirp{
					ID:        singleChirp.ID,
					CreatedAt: singleChirp.CreatedAt,
					UpdatedAt: singleChirp.UpdatedAt,
					Body:      singleChirp.Body,
					UserID:    singleChirp.UserID,
				}
				final_slice = append(final_slice, chirp_struct)
			}
			sort.Slice(final_slice, func(i, j int) bool {
				if order == "desc" {
					return final_slice[i].CreatedAt.After(final_slice[j].CreatedAt)
				}
				return final_slice[i].CreatedAt.Before(final_slice[j].CreatedAt)
			})
			respondWithJSON(w, 200, final_slice)
			return
		}
		chirp_data, err := dbQueries.RetrieveChirps(req.Context())
		if err != nil {
			respondWithError(w, 500, "Couldnt retrieve chirps")
			return
		}

		final_slice := []Chirp{}
		for _, singleChirp := range chirp_data {
			chirp_struct := Chirp{
				ID:        singleChirp.ID,
				CreatedAt: singleChirp.CreatedAt,
				UpdatedAt: singleChirp.UpdatedAt,
				Body:      singleChirp.Body,
				UserID:    singleChirp.UserID,
			}
			final_slice = append(final_slice, chirp_struct)
		}
		sort.Slice(final_slice, func(i, j int) bool {
			if order == "desc" {
				return final_slice[i].CreatedAt.After(final_slice[j].CreatedAt)
			}
			return final_slice[i].CreatedAt.Before(final_slice[j].CreatedAt)
		})
		respondWithJSON(w, 200, final_slice)

	})

	mux.HandleFunc("GET /api/chirps/{chirpID}", func(w http.ResponseWriter, req *http.Request) {
		chirpID := req.PathValue("chirpID")
		parsedID, err := uuid.Parse(chirpID)
		if err != nil {
			respondWithError(w, 400, "Invalid chirp ID")
			return
		}
		ourChirp, err := dbQueries.GetChirp(req.Context(), parsedID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				respondWithError(w, http.StatusNotFound, "Couldn't find chirp")
				return
			}
			respondWithError(w, http.StatusInternalServerError, "Couldn't retrieve chirp")
			return
		}

		chirp_struct := Chirp{
			ID:        ourChirp.ID,
			CreatedAt: ourChirp.CreatedAt,
			UpdatedAt: ourChirp.UpdatedAt,
			Body:      ourChirp.Body,
			UserID:    ourChirp.UserID,
		}
		respondWithJSON(w, 200, chirp_struct)

	})

	mux.HandleFunc("POST /api/login", func(w http.ResponseWriter, req *http.Request) {
		defer req.Body.Close()
		type requestBody struct {
			Password string `json:"password"`
			Email    string `json:"email"`
		}
		dat, err := io.ReadAll(req.Body)
		if err != nil {
			respondWithError(w, 500, "Something went wrong")
			return
		}
		onomatopeja := requestBody{}
		err = json.Unmarshal(dat, &onomatopeja)
		if err != nil {
			respondWithError(w, 400, "Bad Request")
			return
		}
		userResp, err := dbQueries.GetUserByEmail(req.Context(), onomatopeja.Email)
		if err != nil {
			respondWithError(w, 401, "Unauthorized")
			return
		}
		hashed_true_false, err := auth.CheckPasswordHash(onomatopeja.Password, userResp.HashedPassword)
		if err != nil {
			respondWithError(w, 401, "Unauthorized")
			return
		}
		if hashed_true_false == false {
			respondWithError(w, 401, "Unauthorized")
			return
		}

		check_jwt, err := auth.MakeJWT(userResp.ID, cfg.secret, time.Duration(1)*time.Hour)
		if err != nil {
			respondWithError(w, 500, "Couldnt make jwt")
			return
		}
		refresh_token := auth.MakeRefreshToken()
		arg_refresh_token := database.CreateRefreshTokenParams{
			Token:     refresh_token,
			UserID:    userResp.ID,
			ExpiresAt: time.Now().UTC().Add(time.Hour * 24 * 60),
		}
		refresh, err := dbQueries.CreateRefreshToken(req.Context(), arg_refresh_token)
		if err != nil {
			respondWithError(w, 500, "Couldnt create refresh token")
			return
		}

		respondWithJSON(w, 200, LoginTokenUser{
			ID:           userResp.ID,
			CreatedAt:    userResp.CreatedAt,
			UpdatedAt:    userResp.UpdatedAt,
			Email:        userResp.Email,
			Token:        check_jwt,
			RefreshToken: refresh.Token,
			IsChirpyRed:  userResp.IsChirpyRed,
		})

	})

	mux.HandleFunc("POST /api/refresh", func(w http.ResponseWriter, req *http.Request) {

		valid, err := auth.GetBearerToken(req.Header)
		if err != nil {
			respondWithError(w, 401, "couldnt get a token")
			return
		}
		get_user_id, err := dbQueries.GetUserFromRefreshToken(req.Context(), valid)
		if err != nil {
			respondWithError(w, 401, "Couldnt get a user")
			return
		}
		check_jwt, err := auth.MakeJWT(get_user_id, cfg.secret, time.Duration(1)*time.Hour)
		if err != nil {
			respondWithError(w, 500, "Couldnt make jwt")
			return
		}
		type token_refresh struct {
			Token string `json:"token"`
		}
		respondWithJSON(w, 200, token_refresh{
			Token: check_jwt,
		})
	})

	mux.HandleFunc("POST /api/revoke", func(w http.ResponseWriter, req *http.Request) {
		refreshToken, err := auth.GetBearerToken(req.Header)
		if err != nil {
			respondWithError(w, 401, "couldnt get a token")
			return
		}
		err = dbQueries.RevokeRefreshToken(req.Context(), refreshToken)
		if err != nil {
			respondWithError(w, 500, "Couldnt revoke refresh token")
			return
		}

		w.WriteHeader(http.StatusNoContent)

	})

	mux.HandleFunc("PUT /api/users", func(w http.ResponseWriter, req *http.Request) {
		defer req.Body.Close()
		type requestBody struct {
			Password string `json:"password"`
			Email    string `json:"email"`
		}
		valid, err := auth.GetBearerToken(req.Header)
		if err != nil {
			respondWithError(w, 401, "couldnt get a token")
			return
		}
		dat, err := io.ReadAll(req.Body)
		if err != nil {
			respondWithError(w, 500, "Something went wrong")
			return
		}
		onomatopeja := requestBody{}
		err = json.Unmarshal(dat, &onomatopeja)
		if err != nil {
			respondWithError(w, 400, "Bad Request")
			return
		}
		user_auth_id, err := auth.ValidateJWT(valid, cfg.secret)
		if err != nil {
			respondWithError(w, 401, "couldnt validate a token")
			return
		}
		hashed_password, err := auth.HashPassword(onomatopeja.Password)
		if err != nil {
			respondWithError(w, 500, "couldnt hash password")
			return
		}
		potulnyPiesek := database.UpdateUserPasswordAndEmailParams{
			Email:          onomatopeja.Email,
			HashedPassword: hashed_password,
			ID:             user_auth_id,
		}

		user_updated, err := dbQueries.UpdateUserPasswordAndEmail(req.Context(), potulnyPiesek)
		if err != nil {
			respondWithError(w, 500, "couldnt update your info")
			return
		}
		user_struct := &User{
			ID:          user_updated.ID,
			CreatedAt:   user_updated.CreatedAt,
			UpdatedAt:   user_updated.UpdatedAt,
			Email:       user_updated.Email,
			IsChirpyRed: user_updated.IsChirpyRed,
		}
		respondWithJSON(w, 200, user_struct)

	})

	mux.HandleFunc("DELETE /api/chirps/{chirpID}", func(w http.ResponseWriter, req *http.Request) {
		defer req.Body.Close()
		chirpID := req.PathValue("chirpID")
		parsedID, err := uuid.Parse(chirpID)
		if err != nil {
			respondWithError(w, 400, "Invalid chirp ID")
			return
		}
		valid, err := auth.GetBearerToken(req.Header)
		if err != nil {
			respondWithError(w, 401, "couldnt get a token")
			return
		}
		user_auth_id, err := auth.ValidateJWT(valid, cfg.secret)
		if err != nil {
			respondWithError(w, 401, "we don't know who you are")
			return
		}
		chirp, err := dbQueries.GetChirp(req.Context(), parsedID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				respondWithError(w, http.StatusNotFound, "Couldn't find chirp")
				return
			}
			respondWithError(w, http.StatusInternalServerError, "Couldn't retrieve chirp")
			return
		}
		if chirp.UserID != user_auth_id {
			respondWithError(w, 403, "You are not allowed to delete this chirp")
			return
		}
		err = dbQueries.DeleteChirp(req.Context(), chirp.ID)
		if err != nil {
			respondWithError(w, 500, "database failure")
			return
		}

		w.WriteHeader(204)

	})

	mux.HandleFunc("POST /api/polka/webhooks", func(w http.ResponseWriter, req *http.Request) {
		defer req.Body.Close()
		type requestBody struct {
			Event string `json:"event"`
			Data  struct {
				UserID string `json:"user_id"`
			} `json:"data"`
		}
		key, err := auth.GetAPIKey(req.Header)
		if err != nil {
			respondWithError(w, http.StatusUnauthorized, "Couldnt get your key")
			return
		}
		if key != cfg.api_key {
			respondWithError(w, http.StatusUnauthorized, "Wrong key")
			return
		}
		dat, err := io.ReadAll(req.Body)
		if err != nil {
			respondWithError(w, 500, "Something went wrong")
			return
		}
		onomatopeja := requestBody{}
		err = json.Unmarshal(dat, &onomatopeja)
		if err != nil {
			respondWithError(w, 400, "Bad Request")
			return
		}
		if onomatopeja.Event != "user.upgraded" {
			w.WriteHeader(204)
			return
		}
		parsedID, err := uuid.Parse(onomatopeja.Data.UserID)
		if err != nil {
			respondWithError(w, 400, "Invalid chirp ID")
			return
		}
		_, err = dbQueries.UpdateUserChirpyRed(req.Context(), parsedID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				respondWithError(w, http.StatusNotFound, "Couldn't find user")
				return
			}
			respondWithError(w, http.StatusInternalServerError, "Couldn't update user")
			return
		}

		w.WriteHeader(204)

	})

	log.Printf("Serving on port: %s\n", port)
	log.Fatal(srv.ListenAndServe())
}
