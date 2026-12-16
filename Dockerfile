FROM golang:alpine
RUN apk add --no-cache make && adduser -D optibalsa && mkdir /cache && chmod 777 /cache
USER optibalsa
ENV GOCACHE=/cache
WORKDIR /app/test
CMD ["make", "test"]