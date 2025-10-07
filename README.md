# EventBooking API

A REST API for event management and booking built with Go and Gin framework.

## Description

EventBooking is a web API that allows users to create, manage, and register for events. The application provides user authentication, event CRUD operations, and event registration functionality.

### Features

- User registration and authentication (JWT-based)
- Create, read, update, and delete events
- Event registration and cancellation
- SQLite database for data persistence
- RESTful API endpoints

### Tech Stack

- **Language**: Go
- **Framework**: Gin Web Framework
- **Database**: SQLite3
- **Authentication**: JWT tokens
- **Password Hashing**: bcrypt

## API Endpoints

### Public Endpoints
- `POST /signup` - User registration
- `POST /login` - User authentication
- `GET /events` - Get all events
- `GET /events/:id` - Get specific event

### Protected Endpoints (require authentication)
- `POST /events` - Create new event
- `PUT /events/:id` - Update event
- `DELETE /events/:id` - Delete event
- `POST /events/:id/register` - Register for event
- `DELETE /events/:id/register` - Cancel event registration

## Installation and Setup

### Prerequisites

- Go 1.25.1 or higher
- Git

### Running the Application

1. Clone the repository:
```bash
git clone https://github.com/SamuelRocca85/EventBooking.git
cd EventBooking
```

2. Copy the env example
```bash
cp .env.example .env
```

3. Run the application:
```bash
go run .
```

The server will start on port 4000. You can access the API at `http://localhost:4000`.

### Database

The application uses SQLite and will automatically create the database file (`api.db`) and required tables on first run.

## Project Structure

```
EventBooking/
├── main.go              # Application entry point
├── db/                  # Database configuration and setup
├── models/              # Data models (User, Event)
├── routes/              # API route handlers
├── middlewares/         # Authentication middleware
├── utils/               # Utility functions (JWT, password hashing)
└── go.mod               # Go module dependencies
```
