FROM tdlib:latest AS builder

RUN apt-get update && apt-get install -y wget git 

ENV GO_VERSION=1.25.3
ENV GO_ARCH=linux-amd64

RUN wget https://golang.org/dl/go${GO_VERSION}.${GO_ARCH}.tar.gz \
  && tar -C /usr/local -xzf go${GO_VERSION}.${GO_ARCH}.tar.gz \
  && rm go${GO_VERSION}.${GO_ARCH}.tar.gz

ENV GOPATH=/go
ENV PATH=$PATH:/usr/local/go/bin:$GOPATH/bin

WORKDIR /tg-mailer

COPY . .

RUN go build -mod=vendor -o tg-mailer cmd/tg_mailer/main.go

FROM tdlib:latest

WORKDIR /tg-mailer

COPY --from=builder /tg-mailer/tg-mailer /tg-mailer/tg-mailer

CMD [ "/tg-mailer/tg-mailer" ]