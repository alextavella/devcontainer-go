# Use a imagem oficial do Go com a versão mais recente
FROM golang:latest

# Instale pacotes adicionais necessários para desenvolvimento
RUN apt-get update && export DEBIAN_FRONTEND=noninteractive \
    && apt-get -y install --no-install-recommends \
    postgresql-client \
    git \
    curl \
    ca-certificates \
    && apt-get clean \
    && rm -rf /var/lib/apt/lists/*

# Configure o ambiente Go
ENV GOPATH=/workspace
ENV PATH=$PATH:/usr/local/go/bin:$GOPATH/bin

# Defina o diretório de trabalho
WORKDIR /workspace

