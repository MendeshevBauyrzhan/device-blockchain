FROM ghcr.io/foundry-rs/foundry:latest

WORKDIR /app
COPY contracts ./contracts
COPY deploy/deploy.sh .

RUN chmod +x deploy.sh

ENTRYPOINT ["./deploy.sh"]