# 🌐 Network Monitor

Um sistema de monitoramento de rede em tempo real que verifica a conectividade local e de internet, com interface web moderna e API REST.

## 📋 Sobre o Projeto

O Network Monitor é uma aplicação full-stack que monitora continuamente o status da rede local e da conectividade com a internet. O sistema coleta dados de monitoramento e os armazena em um banco de dados SQLite, fornecendo uma interface web para visualização em tempo real através de WebSockets.

### ✨ Funcionalidades

- 🔍 **Monitoramento de Rede Local**: Verifica interfaces de rede ativas
- 🌍 **Monitoramento de Internet**: Testa conectividade com servidores externos (Google DNS)
- 📊 **Armazenamento de Dados**: Persiste histórico de status em SQLite
- ⚡ **Tempo Real**: Atualizações via WebSocket
- 🎨 **Interface Moderna**: Frontend React com Tailwind CSS
- 🐳 **Containerização**: Docker e Docker Compose para deploy
- 🔄 **Live Reload**: Desenvolvimento com hot reload

## 🏗️ Arquitetura

```
network-monitor/
├── cmd/api/           # Ponto de entrada da aplicação
├── internal/
│   ├── database/      # Configuração e conexão com banco
│   ├── monitor/       # Lógica de monitoramento de rede
│   └── server/        # Servidor HTTP e rotas
├── frontend/          # Interface React + TypeScript
├── db/               # Código gerado do Prisma
└── schema.prisma     # Schema do banco de dados
```

## 🛠️ Tecnologias

### Backend

- **Go 1.21.5** - Linguagem principal
- **Gin** - Framework web
- **Prisma** - ORM para SQLite
- **WebSocket** - Comunicação em tempo real
- **CORS** - Cross-origin resource sharing

### Frontend

- **React 18** - Interface de usuário
- **TypeScript** - Tipagem estática
- **Vite** - Build tool e dev server
- **Tailwind CSS** - Framework CSS
- **ESLint** - Linting

### DevOps

- **Docker** - Containerização
- **Docker Compose** - Orquestração
- **Make** - Automação de tarefas
- **Air** - Live reload para Go

## 🚀 Instalação e Configuração

### Pré-requisitos

- Go 1.21.5 ou superior
- Node.js 18+ e npm
- Docker e Docker Compose (opcional)
- Make (opcional, mas recomendado)

### 1. Clone o repositório

```bash
git clone <url-do-repositorio>
cd network-monitor
```

### 2. Configuração do Backend

```bash
# Instalar dependências
go mod download

# Gerar código do Prisma
npx prisma generate

# Executar migrações (se necessário)
npx prisma db push
```

### 3. Configuração do Frontend

```bash
cd frontend
npm install
```

## 🎯 Como Executar

### Desenvolvimento Local

#### Usando Make (Recomendado)

```bash
# Executar tudo (build + test)
make all

# Apenas build
make build

# Executar aplicação
make run

# Live reload (desenvolvimento)
make watch

# Executar testes
make test

# Limpar binários
make clean
```

#### Manual

```bash
# Backend
go run cmd/api/main.go

# Frontend (em outro terminal)
cd frontend
npm run dev
```

### Docker

```bash
# Subir containers
make docker-run
# ou
docker compose up --build

# Parar containers
make docker-down
# ou
docker compose down
```

## 📡 API Endpoints

| Método | Endpoint     | Descrição                                  |
| ------ | ------------ | ------------------------------------------ |
| GET    | `/`          | Mensagem de boas-vindas                    |
| GET    | `/health`    | Health check da aplicação                  |
| GET    | `/websocket` | Conexão WebSocket para dados em tempo real |

## 🗄️ Banco de Dados

O projeto utiliza SQLite com Prisma ORM. O schema define uma tabela `NetworkStatus`:

```prisma
model NetworkStatus {
  id               Int      @id @default(autoincrement())
  timestamp        DateTime @default(now())
  isLocalActive    Boolean
  isInternetActive Boolean
}
```

## 🔧 Comandos Úteis

### Desenvolvimento

```bash
# Live reload do backend
make watch

# Executar testes com verbose
make test

# Build para produção
make build
```

### Docker

```bash
# Rebuild e restart
docker compose up --build

# Ver logs
docker compose logs -f

# Executar em background
docker compose up -d
```

### Banco de Dados

```bash
# Visualizar dados
npx prisma studio

# Reset do banco
rm dev.db && npx prisma db push
```

## 🧪 Testes

```bash
# Executar todos os testes
make test

# Testes específicos
go test ./internal/monitor/...
go test ./internal/server/...
```

## 📦 Deploy

### Docker Compose (Produção)

1. Configure as variáveis de ambiente:

```bash
export PORT=8080
export APP_ENV=production
export BLUEPRINT_DB_URL=file:prod.db
```

2. Execute o deploy:

```bash
docker compose up -d
```

### Build Manual

```bash
# Build do backend
CGO_ENABLED=1 GOOS=linux go build -o main cmd/api/main.go

# Build do frontend
cd frontend
npm run build
```

## 🤝 Contribuição

1. Fork o projeto
2. Crie uma branch para sua feature (`git checkout -b feature/AmazingFeature`)
3. Commit suas mudanças (`git commit -m 'Add some AmazingFeature'`)
4. Push para a branch (`git push origin feature/AmazingFeature`)
5. Abra um Pull Request

## 📝 Licença

Este projeto está sob a licença MIT. Veja o arquivo `LICENSE` para mais detalhes.

## 🐛 Problemas Conhecidos

- O monitoramento de rede pode não funcionar corretamente em alguns ambientes containerizados
- WebSocket pode desconectar em redes instáveis

## 🔮 Roadmap

- [ ] Dashboard com gráficos de histórico
- [ ] Alertas por email/SMS
- [ ] Suporte a múltiplos hosts
- [ ] Métricas de performance de rede
- [ ] API REST completa para histórico
- [ ] Autenticação e autorização
- [ ] Configuração via interface web

## 📞 Suporte

Para suporte, abra uma issue no repositório ou entre em contato através de [email].

---

**Desenvolvido com ❤️ usando Go, React e muito café ☕**
