# MaaS Proxy

A lightweight, configurable reverse proxy server built with Go and Echo framework, designed for Mobility-as-a-Service (MaaS) applications with integrated OAuth2 authentication via Casdoor.

## Features

- **OAuth2 Authentication** - Integrated with Casdoor for secure user authentication
- **Reverse Proxy** - Route requests to multiple backend services with configurable path prefixes
- **Request Logging** - Comprehensive logging with Zap logger and file rotation
- **Map Configuration** - Built-in support for map-based UI settings
- **Static Asset Serving** - Serve static resources and custom branding assets
- **Flexible Configuration** - YAML-based configuration with environment-specific settings
- **Docker Support** - Containerized deployment ready
- **Health Checks** - Built-in health check endpoint for monitoring

## Architecture

The application follows a clean architecture pattern:

```
maas-proxy/
├── cmd/                    # Application entry point
│   ├── main.go
│   ├── assets/            # Static assets (logos, images)
│   ├── logs/              # Application logs
│   └── res/               # Configuration files
├── internal/              # Private application code
│   ├── config/            # Configuration management
│   ├── controllers/       # HTTP request handlers
│   ├── dtos/             # Data transfer objects
│   └── middleware/        # HTTP middleware (auth, logging, proxy)
├── pkg/                   # Public libraries
│   ├── casdoor/          # Casdoor OAuth2 integration
│   └── logger/           # Logging utilities
└── docker/               # Docker build files
```

## Prerequisites

- Go 1.24.2 or higher
- Casdoor instance (for authentication)
- Backend services to proxy (optional)

## Installation

### From Source

1. Clone the repository:
```bash
git clone <repository-url>
cd maas-proxy
```

2. Install dependencies:
```bash
go mod tidy
```

3. Build the application:
```bash
go build -o maas-proxy ./cmd
```

## Configuration

The application is configured via `cmd/res/configuration.yaml`. Here's a breakdown of the main configuration sections:

### Service Configuration

```yaml
service:
  production: false          # Production mode flag
  host: ""                   # Bind address (empty for all interfaces)
  port: 8080                # Server port
  openMsg: "Maas Proxy Server Started!"
  staticResourcesPath: "web" # Path to static resources
  enableTLS: ""             # Enable HTTPS
  certPath: ""              # TLS certificate path
  keyPath: ""               # TLS key path
  skipUrls:                 # URLs to skip authentication
    - "/api/config"
    - "/api/health"
  allowedOrigins:           # CORS allowed origins
    - "http://localhost:4200"
```

### Logging Configuration

```yaml
log:
  level: info               # Log level: debug, info, warn, error
  output: file             # Output: console or file
  file:
    path: "logs/maas-proxy.log"
    maxSize: 1             # Maximum file size in MB
    maxBackups: 3          # Number of backup files
    maxAge: 7              # Maximum age in days
    compress: false
  skipPaths:               # Paths to exclude from logging
    - "/api/health"
```

### Authentication Configuration

```yaml
authentication:
  oauth2:
    enable: true
    issuer: "https://identity.example.com"
    loginUrl: "https://identity.example.com/login/oauth/authorize"
    jwksUrl: "https://identity.example.com/.well-known/jwks"
    clientId: "your-client-id"
    clientSecret: "your-client-secret"
    redirectUri: "http://localhost:4200"
    organization: "your-org"
    applicationName: "your-app"
```

### Client Proxy Configuration

Configure backend services to proxy:

```yaml
clients:
  trip-manager:
    url: "http://localhost:9096"
    pathPrefix: "/trip"
    authentication: true     # Require authentication for this service
    skipPaths:              # Paths to skip authentication
      - "/trip/swagger"
      - "/trip/api/v1/health"
```

### Map Configuration

```yaml
map:
  initialState:
    longitude: 12.4964
    latitude: 41.9028
    zoom: 12
  baseLayer:
    name: "OpenStreetMap"
    styleUrl: "https://tile.openstreetmap.org/{z}/{x}/{y}.png"
```

### UI Settings

```yaml
uiSettings:
  url: "/assets/Federico_II_University_Logo.svg"
  favicon: "/assets/University_Federico_II_Logo.svg"
```

## Running the Application

### Local Development

```bash
./maas-proxy
```

The server will start on the configured port (default: 8080).

### Docker

```bash
docker run -p 8080:8080 -v $(pwd)/cmd/res:/app/res maas-proxy
```

## API Endpoints

### Health Check
```
GET /api/health
```
Returns server health status and version.

### Configuration
```
GET /api/config
```
Returns public configuration for the frontend application.

### Assets
```
GET /api/assets/:filename
```
Serves static assets (SVG, PNG).

### User Management
```
GET /api/user/info
```
Get current user information (requires authentication).

```
POST /api/user/update
```
Update user profile (requires authentication).

```
POST /api/user/change-password
```
Change user password (requires authentication).

### Proxied Endpoints

All configured client endpoints are automatically proxied based on the `pathPrefix` configuration. For example, if you configure:

```yaml
clients:
  trip-manager:
    url: "http://localhost:9096"
    pathPrefix: "/trip"
```

Requests to `/trip/*` will be proxied to `http://localhost:9096/*`.

## Development

### Building for Release

The project uses GoReleaser for building releases:

```bash
make release    # Build snapshot release
make publish    # Publish release
```

### Running Tests

```bash
go test ./...
```

## Middleware

The application includes several middleware components:

1. **Authentication Middleware** - JWT token validation via Casdoor
2. **Logger Middleware** - Request/response logging with configurable skip paths
3. **Reverse Proxy Middleware** - Dynamic routing to backend services
4. **Static Middleware** - Serving static files
5. **CORS Middleware** - Cross-origin resource sharing support

## Security

- OAuth2/OIDC authentication via Casdoor
- JWT token validation with JWKS
- Configurable path-based authentication skipping
- CORS protection
- TLS support for production deployments

## Logging

The application uses Zap logger with:
- Configurable log levels (debug, info, warn, error)
- File rotation (configurable size, backup count, and age)
- Structured logging in JSON format
- Request/response logging with skip paths

## Dependencies

Main dependencies:
- **Echo v4** - High performance, minimalist web framework
- **Casdoor Go SDK** - OAuth2/OIDC authentication
- **Zap** - Fast, structured, leveled logging
- **Viper** - Configuration management
- **JWT** - JSON Web Token handling
- **Lumberjack** - Log rotation