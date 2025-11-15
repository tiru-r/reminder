# Shell Scripts Documentation

This document provides comprehensive documentation for the shell scripts included with the Notes & Reminders application.

## 📋 Table of Contents

- [Overview](#overview)
- [run.sh - Main Build & Development Script](#runsh---main-build--development-script)
- [Usage Examples](#usage-examples)
- [Development Workflow](#development-workflow)
- [Troubleshooting](#troubleshooting)
- [Contributing](#contributing)

## Overview

The Notes & Reminders app includes a comprehensive shell script that provides all the tools needed for development, building, testing, and deployment. This script is inspired by modern task runners but implemented as a pure shell script for maximum compatibility.

## run.sh - Main Build & Development Script

### Prerequisites

- **Go 1.25+** - Required for building and running the application
- **curl** - For downloading development tools
- **bash** - The script requires bash shell
- **git** (optional) - For version control operations

### Installation & Setup

1. **Make the script executable:**
   ```bash
   chmod +x run.sh
   ```

2. **Run initial setup:**
   ```bash
   ./run.sh setup
   ```

This will:
- Download Go dependencies
- Install development tools (Air, golangci-lint, Tailwind CSS)
- Verify the project structure
- Run initial health checks

### Available Commands

#### 🏗️ **Build & Run Commands**

| Command | Description | Use Case |
|---------|-------------|----------|
| `./run.sh build` | Build the application binary | Creating production-ready executable |
| `./run.sh build-prod` | Build for Linux AMD64 | Cross-compilation for deployment |
| `./run.sh run` | Run the application | Testing without hot reloading |
| `./run.sh dev` | Development mode with hot reloading | Active development |

#### 🔍 **Code Quality Commands**

| Command | Description | Output |
|---------|-------------|---------|
| `./run.sh typecheck` | Fast compilation check | Validates code compiles |
| `./run.sh fmt` | Format Go code | Standardized code formatting |
| `./run.sh vet` | Run go vet analysis | Static analysis warnings |
| `./run.sh lint` | Run golangci-lint | Comprehensive linting |
| `./run.sh test` | Run tests with race detection | Test results with race conditions |
| `./run.sh test-coverage` | Tests with HTML coverage | `coverage.html` file |

#### 📦 **Dependency Management**

| Command | Description | When to Use |
|---------|-------------|-------------|
| `./run.sh deps` | Download and verify Go modules | After changing dependencies |
| `./run.sh install-tools` | Install development tools | Setting up new environment |

#### 🗄️ **Database Commands**

| Command | Description | Effect |
|---------|-------------|---------|
| `./run.sh db-info` | Show database information | Check data directory status |
| `./run.sh db-reset` | Reset database (delete all data) | ⚠️ **Destructive** - removes all notes/reminders |

#### 🛠️ **Utility Commands**

| Command | Description | Purpose |
|---------|-------------|---------|
| `./run.sh setup` | One-time project setup | Initial project configuration |
| `./run.sh clean` | Remove build artifacts | Clean workspace |
| `./run.sh health` | Run comprehensive health check | Verify project status |
| `./run.sh help` | Show usage help | Command reference |

### Command Details

#### Development Mode (`./run.sh dev`)

**Features:**
- **Hot Reloading**: Automatically rebuilds on file changes
- **File Watching**: Monitors `.go`, `.html`, `.templ` files
- **Automatic Restart**: Restarts server on successful compilation
- **Build Error Logging**: Errors saved to `build-errors.log`

**Configuration:**
The script automatically creates `.air.toml` configuration:

```toml
[build]
cmd = "go build -o ./tmp/main ./cmd"
bin = "./tmp/main"
include_ext = ["go", "tpl", "tmpl", "html"]
exclude_dir = ["tmp", "vendor", "testdata", "data", "bin"]
```

#### Build Commands

**Standard Build** (`./run.sh build`):
```bash
CGO_ENABLED=0 go build -ldflags="-w -s" -o ./bin/notes-app ./cmd
```

**Production Build** (`./run.sh build-prod`):
```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o ./bin/notes-app-linux ./cmd
```

**Build Flags:**
- `-ldflags="-w -s"`: Strip debug info and symbol table
- `CGO_ENABLED=0`: Pure Go binary (no C dependencies)

#### Testing Commands

**Basic Testing** (`./run.sh test`):
```bash
go test -v -race ./...
```

**Coverage Testing** (`./run.sh test-coverage`):
```bash
go test -race -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html
```

### Development Tools Integration

#### Air (Hot Reloading)
- **Version**: v1.61.5
- **Purpose**: Development server with automatic reloading
- **Installation**: Automatic via `go install`

#### golangci-lint (Code Linting)
- **Version**: v1.62.2
- **Purpose**: Comprehensive Go linting
- **Configuration**: Uses project defaults or `.golangci.yml`

#### Tailwind CSS (Optional)
- **Version**: 4.1.17
- **Purpose**: Standalone CSS processing
- **Note**: App uses CDN version, binary is optional

### Directory Structure

```
notes-reminder-app/
├── run.sh                 # Main script
├── bin/                   # Compiled binaries
├── tmp/                   # Temporary files (development)
├── data/                  # Badger database files
├── coverage.html          # Test coverage report
├── coverage.out           # Coverage data
├── build-errors.log       # Air build errors
└── .air.toml             # Air configuration (auto-generated)
```

## Usage Examples

### 🚀 **Quick Start Workflow**

```bash
# 1. Initial setup
./run.sh setup

# 2. Start development
./run.sh dev

# 3. In another terminal, run tests
./run.sh test

# 4. Format and lint code
./run.sh fmt
./run.sh lint

# 5. Build for production
./run.sh build-prod
```

### 🔄 **Daily Development Workflow**

```bash
# Morning routine
./run.sh health          # Check project status
./run.sh deps           # Update dependencies if needed
./run.sh dev            # Start development server

# During development
./run.sh test           # Run tests frequently
./run.sh fmt            # Format before committing
./run.sh lint           # Check for issues

# Before committing
./run.sh typecheck      # Ensure compilation
./run.sh test-coverage  # Check test coverage
```

### 🚢 **Deployment Workflow**

```bash
# Pre-deployment checks
./run.sh health
./run.sh test
./run.sh lint

# Build for production
./run.sh build-prod

# Verify binary
./bin/notes-app-linux --help  # If implemented
```

### 🧹 **Maintenance Tasks**

```bash
# Clean up development artifacts
./run.sh clean

# Reset database (development only)
./run.sh db-reset

# Check database status
./run.sh db-info
```

## Development Workflow

### 🎯 **Recommended Development Process**

1. **Project Setup** (One-time):
   ```bash
   ./run.sh setup
   ```

2. **Feature Development**:
   ```bash
   # Start development server
   ./run.sh dev
   
   # In separate terminal
   ./run.sh test           # Run tests continuously
   ```

3. **Code Quality Checks**:
   ```bash
   ./run.sh fmt           # Format code
   ./run.sh vet           # Static analysis
   ./run.sh lint          # Comprehensive linting
   ./run.sh typecheck     # Compilation check
   ```

4. **Testing**:
   ```bash
   ./run.sh test          # Basic tests
   ./run.sh test-coverage # Coverage analysis
   ```

5. **Pre-commit**:
   ```bash
   ./run.sh fmt && ./run.sh vet && ./run.sh lint && ./run.sh test
   ```

### 🔧 **Environment Variables**

The script supports several environment variables for customization:

```bash
# Override binary name
BINARY_NAME="my-notes-app" ./run.sh build

# Custom data directory
DATA_DIR="/custom/path" ./run.sh run

# Development port (if implemented in main.go)
PORT=3000 ./run.sh dev
```

### 📁 **File Watching (Development Mode)**

Air watches these file patterns:
- `**/*.go` - Go source files
- `**/*.html` - HTML templates
- `**/*.templ` - Template files
- `**/*.tpl` - Template files

Excluded directories:
- `tmp/` - Temporary build files
- `vendor/` - Go vendor directory
- `testdata/` - Test data
- `data/` - Database files
- `bin/` - Compiled binaries

## Troubleshooting

### 🚨 **Common Issues**

#### **"Permission denied" when running script**
```bash
# Solution: Make script executable
chmod +x run.sh
```

#### **"Air not found" in development mode**
```bash
# Solution: Install development tools
./run.sh install-tools
```

#### **Build fails with "module not found"**
```bash
# Solution: Update dependencies
./run.sh deps
```

#### **Port already in use (8080)**
```bash
# Solution: Find and kill process using port
lsof -ti:8080 | xargs kill -9

# Or change port in main.go and rebuild
```

### 🔍 **Debugging Development Issues**

1. **Check build errors**:
   ```bash
   cat build-errors.log
   ```

2. **Verify dependencies**:
   ```bash
   ./run.sh health
   ```

3. **Clean and rebuild**:
   ```bash
   ./run.sh clean
   ./run.sh build
   ```

4. **Check database status**:
   ```bash
   ./run.sh db-info
   ```

### 📝 **Log Files**

- `build-errors.log` - Air compilation errors
- `coverage.out` - Test coverage data
- `coverage.html` - Coverage report (viewable in browser)

### 🔧 **Script Customization**

#### **Adding New Commands**

To add a new command to the script:

1. **Add function**:
   ```bash
   my_new_command() {
       log_section "My New Command"
       log_info "Doing something..."
       # Your implementation here
       log_success "Command completed"
   }
   ```

2. **Add to case statement**:
   ```bash
   case "$cmd" in
       # ... existing commands ...
       my-command)  my_new_command ;;
       # ... rest of cases ...
   esac
   ```

3. **Update help function**:
   ```bash
   echo "  my-command    - Description of my command"
   ```

#### **Modifying Build Flags**

Edit the build functions to customize compilation:

```bash
build() {
    # Add your custom build flags here
    CGO_ENABLED=0 go build \
        -ldflags="-w -s -X main.version=$(git describe --tags)" \
        -o "$BIN_DIR/$BINARY_NAME" \
        "$MAIN_PATH"
}
```

## Contributing

### 📝 **Script Improvements**

When contributing to the shell script:

1. **Follow existing patterns**:
   - Use `log_*` functions for output
   - Add sections with `log_section`
   - Handle errors appropriately

2. **Test thoroughly**:
   ```bash
   # Test new functionality
   ./run.sh your-new-command
   
   # Verify existing commands still work
   ./run.sh health
   ```

3. **Update documentation**:
   - Add command to this document
   - Update help function
   - Include usage examples

### 🧪 **Testing Script Changes**

```bash
# Test script syntax
bash -n run.sh

# Test with dry-run (if implemented)
./run.sh --dry-run build

# Test in clean environment
docker run --rm -v $(pwd):/app golang:1.25 bash -c "cd /app && ./run.sh setup && ./run.sh build"
```

---

## 📚 **Additional Resources**

- [Go Documentation](https://golang.org/doc/)
- [Air Documentation](https://github.com/air-verse/air)
- [golangci-lint Documentation](https://golangci-lint.run/)
- [Badger Documentation](https://dgraph.io/docs/badger/)
- [NATS Documentation](https://docs.nats.io/)
- [HTMX Documentation](https://htmx.org/docs/)

---

**Last Updated**: November 2024  
**Script Version**: 1.0.0  
**Compatibility**: Go 1.25+, Linux/macOS/Windows