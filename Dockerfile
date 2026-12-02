From golang:1.27-apline As builder

WORKDIR /app

Copy go.mod ./
RUN go mod download

Copy ..

Run 