# Notes & Reminders App

A modern event-driven modular monolith for note-taking and reminders built with Go 1.25, featuring:

- **Badger v4.8.0** for embedded database storage
- **NATS v2.12.2** for event-driven architecture
- **HTMX v2.0.7** for dynamic frontend interactions
- **Tailwind CSS v4.1.17** standalone for styling
- **Go 1.25 net/http** for web server (no external frameworks)

## Features

### Notes Module
- Create, read, update, and delete notes
- Real-time UI updates with HTMX
- Event publishing for cross-module communication

### Reminders Module
- Create reminders with due dates
- Automatic reminder checking every minute
- Mark reminders as complete
- Integration with notes (triggered reminders create notes automatically)

### Event-Driven Architecture
- NATS embedded server for inter-module communication
- Automatic note creation when reminders are triggered
- Modular design for easy extension

## Project Structure

```
notes-reminder-app/
├── cmd/
│   └── main.go                 # Application entry point
├── internal/
│   ├── notes/                  # Notes module
│   │   ├── note.go            # Note domain model
│   │   ├── repository.go      # Data access layer
│   │   ├── service.go         # Business logic
│   │   ├── handlers.go        # HTTP handlers
│   │   ├── events.go          # Event handlers
│   │   └── module.go          # Module registration
│   ├── reminders/             # Reminders module
│   │   ├── reminder.go        # Reminder domain model
│   │   ├── repository.go      # Data access layer
│   │   ├── service.go         # Business logic
│   │   ├── handlers.go        # HTTP handlers
│   │   ├── events.go          # Event handlers
│   │   └── module.go          # Module registration
│   └── shared/                # Shared components
│       ├── database/          # Database abstraction
│       │   └── badger.go
│       ├── eventbus/          # Event bus implementation
│       │   └── nats.go
│       └── events/            # Event definitions
│           └── events.go
├── web/
│   ├── templates/
│   │   └── index.html         # Main UI template
│   └── static/                # Static assets (if needed)
├── go.mod                     # Go module definition
└── README.md                  # This file
```

## Installation & Setup

### Prerequisites
- Go 1.25 or higher

### Installation

1. Clone or download the project:
```bash
git clone <repository-url>
cd notes-reminder-app
```

2. Initialize Go modules and download dependencies:
```bash
go mod tidy
```

3. Build the application:
```bash
go build -o notes-app ./cmd
```

## Running the Application

### Development Mode
```bash
go run ./cmd/main.go
```

### Production Mode
```bash
# Build first
go build -o notes-app ./cmd

# Run the binary
./notes-app
```

The server will start on port 8080. Open your browser and navigate to:
```
http://localhost:8080
```

## Usage

### Notes
- Click on the "Notes" tab to manage your notes
- Fill in the title and content fields
- Click "Create Note" to add a new note
- Use "Edit" to modify existing notes
- Use "Delete" to remove notes

### Reminders
- Click on the "Reminders" tab to manage reminders
- Fill in title, content, and due date/time
- Click "Create Reminder" to add a new reminder
- Use "Complete" to mark reminders as done
- Use "Edit" to modify existing reminders
- Use "Delete" to remove reminders

### Automatic Features
- Reminders are checked every minute
- When a reminder becomes due, a note is automatically created
- Real-time UI updates without page refresh
- Notifications for successful/failed operations

## Architecture Details

### Event-Driven Design
The application uses NATS for event-driven communication between modules:

- **Notes Module** listens for `reminder.triggered` events
- **Reminders Module** publishes events for lifecycle changes
- Events enable loose coupling between modules

### Database
- Badger embedded database stores data locally
- JSON serialization for easy data handling
- Automatic key generation for entities

### Frontend
- HTMX provides dynamic interactions without JavaScript frameworks
- Tailwind CSS for responsive styling
- Tab-based navigation between Notes and Reminders

## API Endpoints

### Notes
- `GET /notes` - List all notes
- `POST /notes` - Create a new note
- `GET /notes/{id}` - Get a specific note
- `PUT /notes/{id}` - Update a note
- `DELETE /notes/{id}` - Delete a note
- `GET /notes/{id}/edit` - Get edit form for a note

### Reminders
- `GET /reminders` - List all reminders
- `POST /reminders` - Create a new reminder
- `GET /reminders/{id}` - Get a specific reminder
- `PUT /reminders/{id}` - Update a reminder
- `DELETE /reminders/{id}` - Delete a reminder
- `POST /reminders/{id}/complete` - Mark reminder as complete
- `GET /reminders/{id}/edit` - Get edit form for a reminder

## Data Storage

Data is stored in the `./data` directory using Badger database. The application will automatically create this directory on first run.

## Development

### Adding New Modules
1. Create a new directory under `internal/`
2. Implement domain model, repository, service, handlers, and module files
3. Register the module in `cmd/main.go`
4. Add event handlers for cross-module communication

### Testing
Run tests with:
```bash
go test ./...
```

### Building for Different Platforms
```bash
# Linux
GOOS=linux GOARCH=amd64 go build -o notes-app-linux ./cmd

# Windows
GOOS=windows GOARCH=amd64 go build -o notes-app.exe ./cmd

# macOS
GOOS=darwin GOARCH=amd64 go build -o notes-app-macos ./cmd
```

## License

This project is open source and available under the [MIT License](LICENSE).