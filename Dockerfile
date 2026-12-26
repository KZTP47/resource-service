# Steg 1; (vår bygglåda): starta en tillfällig Go-miljö och kompilera koden till ett enda färdigt Linux-program ("server").
FROM golang:1.27-alpine AS builder
WORKDIR /app
COPY go.mod go.sum* ./
RUN go mod download
COPY *.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -o server .

# Steg 2 (vår slutliga containern): börja på en pytteliten, säker bas utan skal och som inte kör som root.
# Vi Kopierar bara över det färdiga programmet från steg 1 och starta det på port 8081.
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=builder /app/server .
EXPOSE 8081
CMD ["./server"]