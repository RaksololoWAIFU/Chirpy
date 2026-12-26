# Chirpy

**Chirpy** to REST API do mikroblogowania napisane w języku **Go**, wykorzystujące bazę danych **PostgreSQL** oraz generator zapytań **sqlc**. Projekt udostępnia system rejestracji i logowania użytkowników (z wykorzystaniem JWT oraz tokenów odświeżania), zarządzanie krótkimi wpisami (*chirps*) z filtrowaniem i sortowaniem, a także obsługę webhooków płatności (Polka).

## Główne funkcjonalności

- **Uwierzytelnianie i autoryzacja:**
  - Haszowanie haseł za pomocą **Argon2id**.
  - Generowanie i walidacja krótkotrwałych tokenów dostępu **JWT** (ważnych 1 godzinę).
  - System **Refresh Tokens** (ważnych 60 dni) z możliwością odświeżenia sesji oraz ich unieważniania (*revoke*).
- **Zarządzanie wpisami (Chirps):**
  - Tworzenie wpisów z limitem **140 znaków** (UTF-8) i automatyczną cenzurą niedozwolonych słów (`kerfuffle`, `sharbert`, `fornax` → `****`).
  - Pobieranie wszystkich wpisów, filtrowanie po `author_id` oraz sortowanie chronologiczne (`sort=asc` / `sort=desc`).
  - Pobieranie pojedynczego wpisu oraz usuwanie własnych wpisów (autoryzacja właściciela).
- **Integracja z Polka (Webhooks):**
  - Odbieranie zdarzeń `user.upgraded` zabezpieczonych kluczem API (`POLKA_KEY`) w celu nadania użytkownikowi statusu **Chirpy Red**.
- **Metryki i administracja:**
  - Zliczanie odwiedzin serwera plików statycznych (`/app/`).
  - Podgląd liczby odwiedzin oraz endpoint resetujący bazę danych (dostępny wyłącznie w trybie `PLATFORM=dev`).

## Wymagania i technologie

- **Go** `1.27.1`
- **PostgreSQL**
- **sqlc** (konfiguracja w `sqlc.yaml`)
- Główne zależności:
  - `github.com/alexedwards/argon2id`
  - `github.com/golang-jwt/jwt/v5`
  - `github.com/google/uuid`
  - `github.com/joho/godotenv`
  - `github.com/lib/pq`

## Konfiguracja środowiska

Utwórz plik `.env` w głównym katalogu projektu i uzupełnij wymagane zmienne środowiskowe:

```env
DB_URL="postgres://uzytkownik:haslo@localhost:5432/chirpy?sslmode=disable"
SECRET="twoj_tajny_klucz_do_podpisywania_jwt"
PLATFORM="dev"
POLKA_KEY="twoj_klucz_api_polka"
```

## Uruchomienie projektu

1. Sklonuj repozytorium:
   ```bash
   git clone https://github.com/RaksololoWAIFU/Chirpy.git
   cd Chirpy
   ```

2. Pobierz zależności:
   ```bash
   go mod download
   ```

3. Uruchom serwer (domyślnie nasłuchuje na porcie `8080`):
   ```bash
   go run .
   ```

*(W razie modyfikacji plików `.sql` w `sql/queries` lub `sql/schema`, wygeneruj ponownie kod Go komendą `sqlc generate`).*

## Dokumentacja API

### System i administracja
| Metoda | Endpoint | Opis |
| :--- | :--- | :--- |
| `GET` | `/app/` | Serwuje statyczne pliki (zlicza odwiedziny) |
| `GET` | `/api/healthz` | Sprawdza status serwera (zwraca `200 OK`) |
| `GET` | `/admin/metrics` | Wyświetla stronę HTML z liczbą odwiedzin `/app/` |
| `POST` | `/admin/reset` | Usuwa użytkowników i resetuje licznik (wymaga `PLATFORM=dev`) |

### Użytkownicy i autoryzacja
| Metoda | Endpoint | Autoryzacja | Opis |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/users` | Brak | Rejestracja nowego użytkownika (`email`, `password`) |
| `PUT` | `/api/users` | Bearer JWT | Aktualizacja adresu e-mail i hasła zalogowanego użytkownika |
| `POST` | `/api/login` | Brak | Logowanie; zwraca dane użytkownika, `token` (JWT) i `refresh_token` |
| `POST` | `/api/refresh` | Bearer Refresh Token | Zwraca nowy token JWT |
| `POST` | `/api/revoke` | Bearer Refresh Token | Unieważnia token odświeżania (`204 No Content`) |

### Chirpy (Wpisy)
| Metoda | Endpoint | Autoryzacja | Opis |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/chirps` | Brak | Pobiera listę wpisów (opcjonalnie: `?author_id=<uuid>&sort=asc\|desc`) |
| `GET` | `/api/chirps/{chirpID}` | Brak | Pobiera pojedynczy wpis po ID |
| `POST` | `/api/chirps` | Bearer JWT | Tworzy nowy wpis (`body`, maks. 140 znaków) |
| `DELETE` | `/api/chirps/{chirpID}` | Bearer JWT | Usuwa wpis (tylko dla jego autora) |

### Webhooks
| Metoda | Endpoint | Autoryzacja | Opis |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/polka/webhooks` | ApiKey (`POLKA_KEY`) | Obsługuje zdarzenie `user.upgraded` i ustawia `is_chirpy_red = true` |
