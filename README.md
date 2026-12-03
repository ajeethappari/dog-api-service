# Dog API Service

A Go REST API for managing dogs and their sub-breeds. Dog records are stored in MongoDB.

## Requirements

- Docker Desktop with Docker Compose
- Go 1.26 or later (only needed to run or test the API directly)

## Start with Docker Compose

From the repository root, run:

```sh
docker compose up --build
```

Compose starts MongoDB, runs the migration scripts, then starts the API. The API is available at `http://localhost:8080` by default.

Check that it is running:

```sh
curl http://localhost:8080/health
```

Expected response:

```json
{"status":"ok"}
```

Stop the services with `Ctrl+C`, or run `docker compose down` in another terminal. MongoDB data is stored in the `mongodb_data` Docker volume and is preserved when the containers stop.

## Configuration

The Compose defaults are:

| Variable | Default | Description |
| --- | --- | --- |
| `DOG_BACKEND_PORT` | `8080` | Host port for the API |
| `MONGODB_URI` | `mongodb://mongodb:27017` | MongoDB connection URI used by the Compose services |
| `MONGODB_DATABASE` | `dog_api` | Database name |

For example, to expose the API on port `8081`:

```sh
DOG_BACKEND_PORT=8081 docker compose up --build
```

The API also supports `APP_ENV`, `HTTP_PORT`, `MONGODB_TIMEOUT`, `HTTP_READ_TIMEOUT`, `HTTP_WRITE_TIMEOUT`, `HTTP_SHUTDOWN_TIMEOUT`, `LOG_LEVEL`, and `CORS_ORIGINS`. When running the API directly on your machine, the default MongoDB URI is `mongodb://localhost:27017`.

## Run the API locally

Start MongoDB and apply migrations:

```sh
docker compose up -d mongodb
docker compose run --rm migrations
```

Then start the API from the repository root:

```sh
MONGODB_URI=mongodb://localhost:27017 MONGODB_DATABASE=dog_api go run ./cmd/api
```

## API examples

List dogs:

```sh
curl http://localhost:8080/api/v1/dogs
```

Get a page of dogs (page numbers start at 1; the default page size is 10 and the maximum is 100):

```sh
curl "http://localhost:8080/api/v1/dogs?page=1&limit=10"
```

Search dog names and sub-breeds:

```sh
curl "http://localhost:8080/api/v1/dogs?page=1&limit=10&q=terrier"
```

Create a dog:

```sh
curl -X POST http://localhost:8080/api/v1/dogs \
  -H "Content-Type: application/json" \
  -d '{"name":"example","subBreeds":["one","two"]}'
```

The API supports `GET`, `POST`, `PUT`, and `DELETE` on `/api/v1/dogs`. `PUT` and `DELETE` identify the dog with a `name` query parameter.

## Swagger / OpenAPI

The OpenAPI 3.0 specification is in [`docs/swagger.yaml`](docs/swagger.yaml). Open it with Swagger Editor or another OpenAPI-compatible viewer to explore the endpoints and request/response schemas. The spec uses `http://localhost:8080` as its default server URL.

## Tests

Run the Go test suite with:

```sh
go test ./...
```
