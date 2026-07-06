FROM ghcr.io/foundry-rs/foundry:latest

WORKDIR /app
COPY contracts ./contracts
COPY lib ./lib
COPY foundry.toml .
COPY deploy/deploy.sh .

ENTRYPOINT ["sh", "deploy.sh"]