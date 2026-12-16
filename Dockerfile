FROM golang:latest
RUN useradd -m optibalsa && mkdir /cache && chmod 777 /cache
USER optibalsa
ENV GOCACHE=/cache
WORKDIR /app/test
CMD ["make", "test"]