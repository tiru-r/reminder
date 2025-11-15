#!/bin/bash

# Notes & Reminders App - Build and Run Script
# Similar to Taskfile.yml but as a shell script

set -e

# Variables
BINARY_NAME="notes-app"
MAIN_PATH="./cmd"
DATA_DIR="./data"
WEB_DIR="./web"
STATIC_DIR="$WEB_DIR/static"
TAILWIND_VERSION="4.1.17"
AIR_VERSION="v1.61.5"
GOLANGCI_LINT_V="v1.62.2"
TMP_DIR="./tmp"
BIN_DIR="./bin"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Helper functions
log_info() {
    echo -e "${BLUE}ℹ️  $1${NC}"
}

log_success() {
    echo -e "${GREEN}✅ $1${NC}"
}

log_warning() {
    echo -e "${YELLOW}⚠️  $1${NC}"
}

log_error() {
    echo -e "${RED}❌ $1${NC}"
}

log_section() {
    echo -e "\n${BLUE}========== $1 ==========${NC}"
}

# Check if command exists
command_exists() {
    command -v "$1" >/dev/null 2>&1
}

# Get platform for binary downloads
get_platform() {
    local goos goarch
    goos=$(go env GOOS)
    goarch=$(go env GOARCH)
    
    case "$goos-$goarch" in
        linux-amd64)   echo "linux-x64" ;;
        linux-arm64)   echo "linux-arm64" ;;
        darwin-amd64)  echo "macos-x64" ;;
        darwin-arm64)  echo "macos-arm64" ;;
        windows-amd64) echo "windows-x64" ;;
        *) echo "unsupported"; return 1 ;;
    esac
}

# Install development tools
install_tools() {
    log_section "Installing Development Tools"
    
    mkdir -p "$BIN_DIR"
    
    # Install Air for hot reloading
    if ! command_exists air; then
        log_info "Installing Air for hot reloading..."
        go install github.com/air-verse/air@"$AIR_VERSION"
        log_success "Air installed"
    else
        log_success "Air already installed"
    fi
    
    # Install golangci-lint for linting
    if ! command_exists golangci-lint; then
        log_info "Installing golangci-lint..."
        go install github.com/golangci/golangci-lint/cmd/golangci-lint@"$GOLANGCI_LINT_V"
        log_success "golangci-lint installed"
    else
        log_success "golangci-lint already installed"
    fi
    
    # Download Tailwind CSS binary (optional - app uses CDN)
    local tailwind_exe="$BIN_DIR/tailwindcss"
    if [[ "$OSTYPE" == "msys" || "$OSTYPE" == "win32" ]]; then
        tailwind_exe="$BIN_DIR/tailwindcss.exe"
    fi
    
    if [[ ! -f "$tailwind_exe" ]]; then
        log_info "Downloading Tailwind CSS standalone binary..."
        local platform
        platform=$(get_platform)
        if [[ "$platform" == "unsupported" ]]; then
            log_warning "Unsupported platform for Tailwind binary download, using CDN version"
        else
            local url="https://github.com/tailwindlabs/tailwindcss/releases/download/v${TAILWIND_VERSION}/tailwindcss-${platform}"
            if [[ "$OSTYPE" == "msys" || "$OSTYPE" == "win32" ]]; then
                url="${url}.exe"
            fi
            
            if curl -fsSL "$url" -o "$tailwind_exe"; then
                chmod +x "$tailwind_exe" 2>/dev/null || true
                log_success "Tailwind CSS binary downloaded"
            else
                log_warning "Failed to download Tailwind binary, using CDN version"
            fi
        fi
    else
        log_success "Tailwind CSS binary already exists"
    fi
}

# Download Go dependencies
deps() {
    log_section "Managing Go Dependencies"
    log_info "Downloading Go modules..."
    go mod download
    go mod tidy
    go mod verify
    log_success "Dependencies updated"
}

# Type check without building
typecheck() {
    log_section "Type Checking"
    log_info "Running type check..."
    go build -o /dev/null ./...
    log_success "Type check passed"
}

# Format code
fmt() {
    log_section "Formatting Code"
    log_info "Formatting Go code..."
    go fmt ./...
    log_success "Code formatted"
}

# Vet code
vet() {
    log_section "Vetting Code"
    log_info "Running go vet..."
    go vet ./...
    log_success "Vet passed"
}

# Lint code
lint() {
    log_section "Linting Code"
    if command_exists golangci-lint; then
        log_info "Running golangci-lint..."
        golangci-lint run
        log_success "Linting passed"
    else
        log_warning "golangci-lint not installed, skipping lint check"
    fi
}

# Run tests
test() {
    log_section "Running Tests"
    log_info "Running tests with race detection..."
    go test -v -race ./...
    log_success "Tests passed"
}

# Run tests with coverage
test_coverage() {
    log_section "Running Tests with Coverage"
    log_info "Running tests with coverage..."
    go test -race -coverprofile=coverage.out ./...
    go tool cover -html=coverage.out -o coverage.html
    log_success "Coverage report generated: coverage.html"
}

# Build the application
build() {
    log_section "Building Application"
    
    deps
    typecheck
    
    log_info "Building binary..."
    mkdir -p "$BIN_DIR"
    
    CGO_ENABLED=0 go build -ldflags="-w -s" -o "$BIN_DIR/$BINARY_NAME" "$MAIN_PATH"
    
    log_success "Binary built: $BIN_DIR/$BINARY_NAME"
}

# Build for production (Linux AMD64)
build_prod() {
    log_section "Building for Production"
    
    deps
    typecheck
    
    log_info "Building Linux AMD64 binary..."
    mkdir -p "$BIN_DIR"
    
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o "$BIN_DIR/$BINARY_NAME-linux" "$MAIN_PATH"
    
    log_success "Production binary built: $BIN_DIR/$BINARY_NAME-linux"
}

# Run the application
run() {
    log_section "Running Application"
    
    # Ensure data directory exists
    mkdir -p "$DATA_DIR"
    
    log_info "Starting Notes & Reminders App..."
    log_info "The app will be available at: http://localhost:8080"
    log_info "Press Ctrl+C to stop"
    
    go run "$MAIN_PATH"
}

# Development mode with hot reloading
dev() {
    log_section "Development Mode"
    
    if ! command_exists air; then
        log_warning "Air not installed, installing..."
        install_tools
    fi
    
    # Ensure data directory exists
    mkdir -p "$DATA_DIR"
    mkdir -p "$TMP_DIR"
    
    log_info "Starting development server with hot reloading..."
    log_info "The app will be available at: http://localhost:8080"
    log_info "Files are watched for changes. Press Ctrl+C to stop"
    
    # Create .air.toml config if it doesn't exist
    if [[ ! -f .air.toml ]]; then
        create_air_config
    fi
    
    air
}

# Create Air configuration
create_air_config() {
    log_info "Creating Air configuration..."
    cat > .air.toml << 'EOF'
root = "."
testdata_dir = "testdata"
tmp_dir = "tmp"

[build]
args_bin = []
bin = "./tmp/main"
cmd = "go build -o ./tmp/main ./cmd"
delay = 1000
exclude_dir = ["tmp", "vendor", "testdata", "data", "bin", "web/static"]
exclude_file = []
exclude_regex = ["_test.go"]
exclude_unchanged = false
follow_symlink = false
full_bin = ""
include_dir = []
include_ext = ["go", "tpl", "tmpl", "html"]
include_file = []
kill_delay = "0s"
log = "build-errors.log"
poll = false
poll_interval = 0
post_cmd = []
pre_cmd = []
rerun = false
rerun_delay = 500
send_interrupt = false
stop_on_root = false

[color]
app = ""
build = "yellow"
main = "magenta"
runner = "green"
watcher = "cyan"

[log]
main_only = false
time = false

[misc]
clean_on_exit = false

[screen]
clear_on_rebuild = false
keep_scroll = true
EOF
    log_success "Air configuration created"
}

# Clean build artifacts
clean() {
    log_section "Cleaning Build Artifacts"
    log_info "Removing build artifacts..."
    
    rm -rf "$BIN_DIR"
    rm -rf "$TMP_DIR"
    rm -f coverage.out coverage.html
    rm -f .air.toml
    
    log_success "Clean completed"
}

# Setup project (one-time setup)
setup() {
    log_section "Project Setup"
    
    deps
    install_tools
    typecheck
    
    log_success "Setup complete!"
    echo ""
    log_info "Available commands:"
    echo "  ./run.sh dev      - Development mode with hot reloading"
    echo "  ./run.sh run      - Run without hot reloading"
    echo "  ./run.sh build    - Build binary"
    echo "  ./run.sh test     - Run tests"
    echo "  ./run.sh lint     - Run linting"
    echo "  ./run.sh clean    - Clean artifacts"
    echo ""
    log_info "To start development: ./run.sh dev"
}

# Database operations (for Badger - mostly informational)
db_info() {
    log_section "Database Information"
    log_info "This app uses Badger embedded database"
    log_info "Data directory: $DATA_DIR"
    
    if [[ -d "$DATA_DIR" ]]; then
        log_success "Data directory exists"
        local size
        size=$(du -sh "$DATA_DIR" 2>/dev/null | cut -f1 || echo "unknown")
        log_info "Data size: $size"
    else
        log_warning "Data directory not found (will be created on first run)"
    fi
}

# Database reset
db_reset() {
    log_section "Database Reset"
    log_warning "This will delete all notes and reminders!"
    read -p "Are you sure? (y/N): " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        rm -rf "$DATA_DIR"
        log_success "Database reset completed"
    else
        log_info "Database reset cancelled"
    fi
}

# Health check
health() {
    log_section "Health Check"
    
    # Check Go version
    if command_exists go; then
        local go_version
        go_version=$(go version | cut -d' ' -f3)
        log_success "Go: $go_version"
    else
        log_error "Go not installed"
        return 1
    fi
    
    # Check if in Go module
    if [[ -f go.mod ]]; then
        log_success "Go module: $(grep '^module' go.mod | cut -d' ' -f2)"
    else
        log_error "Not in a Go module directory"
        return 1
    fi
    
    # Check dependencies
    if go mod verify >/dev/null 2>&1; then
        log_success "Dependencies verified"
    else
        log_warning "Dependencies need verification"
    fi
    
    # Check if can build
    if go build -o /dev/null ./...; then
        log_success "Code compiles successfully"
    else
        log_error "Code compilation failed"
        return 1
    fi
    
    log_success "Health check passed"
}

# Show help
help() {
    echo "Notes & Reminders App - Build and Run Script"
    echo ""
    echo "Usage: $0 <command>"
    echo ""
    echo "Commands:"
    echo "  setup         - One-time project setup"
    echo "  deps          - Download Go dependencies"
    echo "  install-tools - Install development tools"
    echo ""
    echo "Build & Run:"
    echo "  build         - Build the application"
    echo "  build-prod    - Build for production (Linux AMD64)"
    echo "  run           - Run the application"
    echo "  dev           - Development mode with hot reloading"
    echo ""
    echo "Quality:"
    echo "  typecheck     - Type check without building"
    echo "  fmt           - Format Go code"
    echo "  vet           - Run go vet"
    echo "  lint          - Run golangci-lint"
    echo "  test          - Run tests"
    echo "  test-coverage - Run tests with coverage"
    echo ""
    echo "Database:"
    echo "  db-info       - Show database information"
    echo "  db-reset      - Reset database (delete all data)"
    echo ""
    echo "Utilities:"
    echo "  clean         - Remove build artifacts"
    echo "  health        - Run health check"
    echo "  help          - Show this help"
    echo ""
    echo "Examples:"
    echo "  $0 setup      # First time setup"
    echo "  $0 dev        # Start development server"
    echo "  $0 run        # Run production mode"
    echo "  $0 build      # Build binary"
}

# Main command dispatcher
main() {
    local cmd="${1:-help}"
    
    case "$cmd" in
        setup)          setup ;;
        deps)           deps ;;
        install-tools)  install_tools ;;
        typecheck)      typecheck ;;
        fmt)            fmt ;;
        vet)            vet ;;
        lint)           lint ;;
        test)           test ;;
        test-coverage)  test_coverage ;;
        build)          build ;;
        build-prod)     build_prod ;;
        run)            run ;;
        dev)            dev ;;
        clean)          clean ;;
        db-info)        db_info ;;
        db-reset)       db_reset ;;
        health)         health ;;
        help|--help|-h) help ;;
        *)
            log_error "Unknown command: $cmd"
            echo ""
            help
            exit 1
            ;;
    esac
}

# Run main function with all arguments
main "$@"