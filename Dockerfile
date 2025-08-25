FROM golang:1.24.4-alpine

RUN apk add --no-cache make

WORKDIR /event-getaway

COPY . .

# RUN if [ ! -f "go.mod" ]; then \
#         make init; \
#     fi

# RUN make build

RUN chmod +x /event-getaway/app/*

CMD ["sh", "-c", "/event-getaway/app/event-getaway"]
