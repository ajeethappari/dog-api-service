# Dog API Service

A Go API for listing, searching, and managing dog breeds.

## Prerequisites

- Git
- Docker Desktop
- Postman

## Run locally

Make sure Docker is running, then run:

```sh
git clone https://github.com/ajeethappari/dog-api-service.git
cd dog-api-service
docker compose up --build
```

Compose starts MongoDB, loads the starter dog catalog, and serves the API at `http://localhost:8081`.

## Swagger

Import the [OpenAPI spec](docs/swagger.yaml) into Swagger Editor

## Try it in Postman

1. Import the [Postman collection](docs/postman_collection/Dog%20API%20Service.postman_collection.json) and the [local environment](docs/postman_collection/Dog%20API%20-%20Local.postman_environment.json).
2. Select **Dog API - Local** from the environment dropdown.
3. Send **Health check**, then **Get Dogs List** to see the starter data.

## Other links

- [Frontend repository](https://github.com/ajeethappari/dog-web-client)
- [Dog Directory Dashboard (UI)](https://dog-web-client.onrender.com)

> **Note** — [Dog Directory Dashboard](https://dog-web-client.onrender.com) may take about 10 seconds to load
> after a period of inactivity while the API starts up on Render's free tier.
